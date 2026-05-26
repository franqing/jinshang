# 数据库设计文档（db.md）

> 数据库类型：**MySQL 8.0+**
> 字符集：`utf8mb4`，排序规则：`utf8mb4_general_ci`
> 所有表均使用 `gorm` 自动迁移，启动 `logic-grpc-service` 即创建。

## 1. ER 关系总览

```
users (1) ──┬── (1) candidate_profiles      // 求职者 1:1 档案
            └── (n) applications            // 求职者 1:n 投递
            └── (n) jobs                    // HR 1:n 岗位
            └── (n) chat_messages           // HR 1:n AI 对话历史

jobs (1) ── (n) applications                // 岗位 1:n 投递
```

---

## 2. 表结构

### 2.1 users — 平台账号

| 字段 | 类型 | 说明 |
|---|---|---|
| id | BIGINT, PK, AUTO_INCREMENT | 用户主键 |
| username | VARCHAR(64), UNIQUE, NOT NULL | 用户名，3-32 位字母/数字/下划线 |
| password | VARCHAR(128), NOT NULL | bcrypt 加盐哈希，不可逆 |
| role | VARCHAR(16), NOT NULL, INDEX | `hr` 或 `candidate`，一人一角色 |
| created_at | DATETIME | 创建时间，GORM 自动维护 |
| updated_at | DATETIME | 更新时间，GORM 自动维护 |

索引：`uniq_users_username (username)`，`idx_users_role (role)`

### 2.2 candidate_profiles — 求职者结构化档案

| 字段 | 类型 | 说明 |
|---|---|---|
| user_id | BIGINT, PK | 关联 `users.id`，1:1 |
| name | VARCHAR(64) | 姓名（投递必填） |
| phone | VARCHAR(32), INDEX | 联系电话（投递必填） |
| education | VARCHAR(32) | 高中/大专/本科/硕士/博士 |
| school | VARCHAR(128) | 毕业院校 |
| experience | TEXT | 工作/项目经历 |
| skills | VARCHAR(512) | 技能标签，逗号分隔 |
| resume_object_key | VARCHAR(255) | OSS 对象 Key，仅后端使用 |
| resume_filename | VARCHAR(255) | 上传时的原始文件名 |
| resume_uploaded_at | DATETIME | 简历最新上传时间 |
| updated_at | DATETIME | 资料更新时间 |

### 2.3 jobs — 招聘岗位

| 字段 | 类型 | 说明 |
|---|---|---|
| id | BIGINT, PK, AUTO_INCREMENT | 岗位主键 |
| hr_id | BIGINT, NOT NULL, INDEX | 关联 `users.id`，仅创建人可管理 |
| title | VARCHAR(128), NOT NULL, INDEX | 岗位标题 |
| description | TEXT | 岗位描述 |
| requirements | TEXT | 岗位要求 |
| salary | VARCHAR(64) | 薪资范围（"15-25k·14薪"） |
| location | VARCHAR(64) | 工作城市 |
| status | VARCHAR(16), NOT NULL, INDEX | `active` 在招 / `offline` 已下架 |
| created_at | DATETIME | |
| updated_at | DATETIME | |

索引：`idx_jobs_hrid (hr_id)`，`idx_jobs_title (title)`，`idx_jobs_status (status)`

### 2.4 applications — 投递记录

| 字段 | 类型 | 说明 |
|---|---|---|
| id | BIGINT, PK, AUTO_INCREMENT | 投递主键 |
| job_id | BIGINT, NOT NULL | 关联 `jobs.id` |
| candidate_id | BIGINT, NOT NULL | 关联 `users.id`（求职者） |
| status | VARCHAR(16), NOT NULL, DEFAULT 'submitted' | 投递状态 |
| applied_at | DATETIME | 投递时间 |

**唯一索引**：`uniq_job_cand (job_id, candidate_id)` 防止同岗位重复投递。

### 2.5 chat_messages — AI 对话历史

| 字段 | 类型 | 说明 |
|---|---|---|
| id | BIGINT, PK, AUTO_INCREMENT | 消息主键 |
| hr_id | BIGINT, NOT NULL, INDEX | 关联 HR `users.id`，会话按 HR 隔离 |
| role | VARCHAR(16), NOT NULL | `user` HR 提问 / `assistant` AI 回复 |
| content | TEXT, NOT NULL | 完整消息内容 |
| created_at | DATETIME | 消息时间 |

索引：`idx_chat_hrid_id (hr_id, id)`，按 HR + ID 倒序拉历史。

---

## 3. 角色与权限模型

| 角色 | 可操作资源 |
|---|---|
| 游客（未登录） | 仅 `GET /api/jobs` 列表与详情 |
| candidate | `candidate_profiles`（仅本人）、简历 OSS、`applications`（仅本人）、岗位浏览 |
| hr | `jobs`（仅本人创建）、`applications`（仅本人岗位）、`chat_messages`（仅本人）、`candidate_profiles`（**只读**，用于查看投递候选人档案与简历 OSS 签名下载） |

权限校验落地点：
1. **web 网关层**：`middleware.Auth + RequireRole` 在路由组上做角色白名单。
2. **logic 服务层**：每个 RPC 入口都用 `assertHR / assertCandidate` 二次校验，避免越权调用。

---

## 4. 典型 SQL（AI 业务上下文构造）

```sql
-- 平台总览
SELECT COUNT(*) FROM jobs;
SELECT COUNT(*) FROM jobs WHERE status = 'active';
SELECT COUNT(*) FROM users WHERE role = 'candidate';
SELECT COUNT(*) FROM applications;

-- HR 自己岗位的热度 Top5
SELECT j.id, j.title, COUNT(a.id) AS cnt
FROM jobs j LEFT JOIN applications a ON a.job_id = j.id
WHERE j.hr_id = ?
GROUP BY j.id, j.title
ORDER BY cnt DESC
LIMIT 5;

-- 近 30 条投递候选人快照（含档案，供 AI 推理筛选）
SELECT a.job_id, j.title AS job_title,
       p.name, p.phone, p.education, p.school, p.skills, a.applied_at
FROM applications a
JOIN jobs j ON j.id = a.job_id
LEFT JOIN candidate_profiles p ON p.user_id = a.candidate_id
WHERE a.job_id IN (?)
ORDER BY a.id DESC
LIMIT 30;
```

---

## 5. 数据安全

- **密码**：`golang.org/x/crypto/bcrypt` 默认 cost (10) 加盐哈希。
- **简历**：源文件永不落本地，只存私有 OSS Bucket，通过签名 URL 限时访问。
- **JWT**：HS256 签名，secret 来自 `configs/config.yaml`（已加入 `.gitignore`）。
- **越权防护**：jobs、applications、resume 全部强校验归属与角色。
