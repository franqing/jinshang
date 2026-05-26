# 接口说明文档（api.md）

> 所有接口由 `web-gin-service` 通过 HTTP/JSON 暴露，统一前缀 `/api`，统一响应体格式：
>
> ```json
> { "code": 0, "msg": "ok", "data": { ... } }
> ```
>
> `code = 0` 代表成功；非 0 时 `code` 与 HTTP 状态码保持一致，`msg` 为可读错误信息。
> 鉴权采用 **JWT Bearer Token**，需要登录的接口都必须带：
>
> ```
> Authorization: Bearer <token>
> ```

---

## 1. 鉴权（Auth）

### 1.1 注册

- **POST** `/api/auth/register`
- 入参：

```json
{ "username": "abc123", "password": "secret123", "role": "hr" }
```

| 字段 | 类型 | 校验 |
|---|---|---|
| username | string | 3-32 位字母/数字/下划线，唯一 |
| password | string | 6-64 位 |
| role | string | `hr` 或 `candidate` |

- 返回：

```json
{
  "code": 0,
  "data": {
    "token": "eyJhbGciOi...",
    "user": { "id": 7, "username": "abc123", "role": "hr", "created_at": 1716198000 }
  }
}
```

### 1.2 登录

- **POST** `/api/auth/login`
- 入参：`{ "username", "password" }`
- 返回：同注册。

### 1.3 当前用户信息

- **GET** `/api/auth/me`
- 需要登录
- 返回：`{ "id", "username", "role" }`

---

## 2. 岗位（公共浏览）

### 2.1 公共岗位列表（游客可访问）

- **GET** `/api/jobs?page=1&page_size=10&keyword=Go`
- 仅返回 `status = active` 的岗位。
- 返回：

```json
{
  "code": 0,
  "data": {
    "jobs": [
      { "id": 1, "hr_id": 7, "hr_username": "alice", "title": "Go 高级工程师",
        "description": "...", "requirements": "...", "salary": "20-35k",
        "location": "杭州", "status": "active", "application_count": 12,
        "created_at": 1716198000, "updated_at": 1716198000 }
    ],
    "total": 23
  }
}
```

### 2.2 岗位详情

- **GET** `/api/jobs/:id`
- 返回：`{ "id", "title", ... }`

---

## 3. HR 管理（需要 `role=hr`）

所有接口前缀 `/api/hr/`，必须携带 HR 的 JWT。

### 3.1 我发布的岗位

- **GET** `/api/hr/jobs?page=1&page_size=10&keyword=`

### 3.2 新增岗位

- **POST** `/api/hr/jobs`
- 入参：

```json
{
  "title": "Go 高级工程师",
  "description": "...",
  "requirements": "...",
  "salary": "20-35k",
  "location": "杭州"
}
```

### 3.3 编辑岗位

- **PUT** `/api/hr/jobs/:id`
- 入参可包含 `title / description / requirements / salary / location / status`
- `status` 仅支持 `active` 或 `offline`
- 仅能编辑本人创建的岗位，否则返回 403

### 3.4 下架岗位

- **DELETE** `/api/hr/jobs/:id`
- 软下架（置 `status = offline`），不删除投递历史。

### 3.5 投递候选人列表

- **GET** `/api/hr/applications?job_id=0&page=1&page_size=10`
- `job_id=0` 表示本 HR 所有岗位的投递；指定值时校验归属。
- 返回：

```json
{
  "applications": [
    {
      "id": 11, "job_id": 1, "job_title": "Go 高级工程师",
      "candidate_id": 88, "candidate_name": "李雷", "candidate_phone": "138...",
      "candidate_education": "本科", "candidate_school": "浙江大学",
      "candidate_skills": "Go, MySQL", "resume_object_key": "resumes/user-88/xxx.pdf",
      "resume_filename": "李雷-Go.pdf", "applied_at": 1716200000
    }
  ],
  "total": 1
}
```

### 3.6 获取候选人简历下载签名 URL

- **GET** `/api/hr/candidates/:candidate_id/resume`
- 返回：`{ "download_url": "https://...", "expires_at": 1716203600 }`
- 仅 HR 可调用；签名 URL 默认 10 分钟有效。

### 3.7 AI 智能问答

- **POST** `/api/hr/chat`
- 入参：`{ "question": "我目前发布了多少个岗位？" }`
- 返回：

```json
{
  "user_message": { "id": 101, "role": "user", "content": "...", "created_at": 1716...},
  "assistant_message": { "id": 102, "role": "assistant", "content": "你目前发布了 3 个岗位...", "created_at": 1716...}
}
```

后端流程：
1. 解析意图 → 查 MySQL（全平台总览、个人岗位、热度 Top5、近 30 条投递快照）
2. 拼接为业务上下文 + 历史会话
3. 通过 Eino 框架推送给大模型
4. 把 Q/A 成对入库 `chat_messages`
5. 返回成对消息

### 3.8 AI 历史会话

- **GET** `/api/hr/chat/history?limit=100`
- 返回：`{ "messages": [ {id, role, content, created_at}, ... ] }`
- 按时间正序返回，前端刷新页面即可恢复历史上下文。

---

## 4. 候选人（需要 `role=candidate`）

所有接口前缀 `/api/candidate/`，必须携带候选人的 JWT。

### 4.1 获取个人资料

- **GET** `/api/candidate/profile`
- 返回：

```json
{
  "user_id": 88, "name": "李雷", "phone": "138...",
  "education": "本科", "school": "浙江大学", "experience": "...",
  "skills": "Go, MySQL", "resume_url": "resumes/user-88/xxx.pdf",
  "resume_filename": "李雷-Go.pdf", "resume_uploaded_at": 1716...
}
```

### 4.2 更新个人资料

- **PUT** `/api/candidate/profile`
- 入参（必填：name、phone）：

```json
{
  "name": "李雷", "phone": "13800001111",
  "education": "本科", "school": "浙江大学",
  "experience": "2024-至今 ...",
  "skills": "Go, Vue, MySQL, Docker"
}
```

### 4.3 申请简历上传签名 URL

- **POST** `/api/candidate/resume/upload-url`
- 入参：`{ "filename": "李雷.pdf", "content_type": "application/pdf" }`
- 后端校验：扩展名必须是 `.pdf / .doc / .docx`
- 返回：

```json
{
  "upload_url": "https://your-bucket.oss-cn-hangzhou.aliyuncs.com/...&Signature=...",
  "object_key": "resumes/user-88/1716198000-abcdef.pdf",
  "method": "PUT",
  "expires_at": 1716198900
}
```

前端拿到 `upload_url` 后用 `PUT` 直传文件到 OSS（不经过后端）：

```http
PUT <upload_url> HTTP/1.1
Content-Type: application/pdf
<binary file>
```

### 4.4 确认简历上传成功

- **POST** `/api/candidate/resume/confirm`
- 入参：`{ "object_key": "...", "filename": "李雷.pdf" }`
- 后端校验 `object_key` 必须命中本人前缀 `resumes/user-<uid>/`，否则 403。
- 返回更新后的 profile。

### 4.5 候选人下载本人简历（预览用）

- **GET** `/api/candidate/resume/download`
- 返回：`{ "download_url": "...", "expires_at": ... }`

### 4.6 一键投递岗位

- **POST** `/api/candidate/applications`
- 入参：`{ "job_id": 1 }`
- 后端前置校验：
  - 岗位必须存在且 `status=active`
  - 候选人档案必须填写 `name + phone`
  - 必须已上传简历（resume_object_key 非空）
  - 不允许同岗位重复投递
- 失败时返回 `409` 与人类可读 msg，前端弹窗引导补全资料。

### 4.7 我的投递记录

- **GET** `/api/candidate/applications`
- 返回结构同 HR 的 `/api/hr/applications`。

---

## 5. 错误码约定

HTTP 状态码与 gRPC code 一一映射：

| gRPC | HTTP | 含义 |
|---|---|---|
| InvalidArgument | 400 | 入参非法 |
| Unauthenticated | 401 | 未登录 / Token 无效 |
| PermissionDenied | 403 | 角色或归属不通过 |
| NotFound | 404 | 资源不存在 |
| AlreadyExists / FailedPrecondition | 409 | 已存在或前置条件不满足 |
| Internal | 500 | 服务异常 |

---

## 6. CORS

`web-gin-service` 在配置中允许：

- `http://localhost:5173`（求职者前端）
- `http://localhost:5174`（HR 前端）

如需新增前端来源，请在 `web-gin-service/configs/config.yaml` 的 `cors.allow_origins` 内追加。
