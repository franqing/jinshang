# 数据库设计文档

## 概览

- **数据库**：MySQL 8.0，数据库名 `wordbook`，字符集 `utf8mb4`
- **初始化方式**：通过 Docker Compose 将 `docs/init.sql` 挂载至 MySQL 容器 `/docker-entrypoint-initdb.d/`，首次启动自动执行建表，无需手工干预
- **禁止使用** GORM `AutoMigrate`，表结构以 `docs/init.sql` 为唯一来源

---

## 表结构

### 1. `users` — 用户表

存储注册用户信息，密码经 bcrypt 哈希后存储，禁止明文。

| 字段名          | 数据类型          | 约束 / 默认值                        | 说明                      |
|----------------|------------------|--------------------------------------|---------------------------|
| `id`           | BIGINT UNSIGNED  | PRIMARY KEY, AUTO_INCREMENT          | 用户主键，自增 ID          |
| `username`     | VARCHAR(64)      | NOT NULL, UNIQUE                     | 登录用户名，全局唯一        |
| `password_hash`| VARCHAR(255)     | NOT NULL                             | bcrypt 哈希密码，cost=10   |
| `created_at`   | DATETIME(3)      | NOT NULL, DEFAULT CURRENT_TIMESTAMP  | 注册时间（精确到毫秒）      |
| `updated_at`   | DATETIME(3)      | NOT NULL, ON UPDATE CURRENT_TIMESTAMP| 最后更新时间               |
| `deleted_at`   | DATETIME(3)      | NULL                                 | 软删除标记，NULL 表示有效   |

**索引**

| 索引名           | 字段          | 类型   | 说明                  |
|-----------------|---------------|--------|-----------------------|
| `PRIMARY`       | `id`          | 主键   |                       |
| `uniq_username` | `username`    | UNIQUE | 注册时用户名不可重复    |
| `idx_deleted_at`| `deleted_at`  | 普通   | 加速软删过滤查询       |

---

### 2. `user_words` — 用户单词本记录表

存储每个用户保存的单词卡片，包含 AI 生成的释义与例句。支持软删除，便于日后复习或审计。

| 字段名        | 数据类型         | 约束 / 默认值                          | 说明                                                  |
|--------------|-----------------|----------------------------------------|-------------------------------------------------------|
| `id`         | BIGINT UNSIGNED | PRIMARY KEY, AUTO_INCREMENT            | 单词记录主键                                           |
| `user_id`    | BIGINT UNSIGNED | NOT NULL, FK → `users.id`              | 所属用户，级联删除                                     |
| `word`       | VARCHAR(128)    | NOT NULL                               | 单词，存储时统一小写+trim（规范化），用于精确匹配       |
| `definition` | TEXT            | NOT NULL                               | AI 生成的中文释义（可能含词性标注）                    |
| `examples`   | JSON            | NOT NULL                               | AI 生成的 3 条英文例句，格式 `["s1","s2","s3"]`        |
| `ai_provider`| VARCHAR(32)     | NOT NULL                               | AI 来源标识：`deepseek` 或 `qwen`                     |
| `created_at` | DATETIME(3)     | NOT NULL, DEFAULT CURRENT_TIMESTAMP    | 用户点击保存的时间                                     |
| `updated_at` | DATETIME(3)     | NOT NULL, ON UPDATE CURRENT_TIMESTAMP  | 最后更新时间                                           |
| `deleted_at` | DATETIME(3)     | NULL                                   | 软删除标记，NULL 表示有效，非 NULL 表示已从单词本移除   |

**索引**

| 索引名              | 字段                              | 类型   | 说明                                                    |
|--------------------|-----------------------------------|--------|---------------------------------------------------------|
| `PRIMARY`          | `id`                              | 主键   |                                                         |
| `uniq_user_word`   | `(user_id, word)`                 | UNIQUE | 同一用户不能重复保存同一单词（应用层先软删再插入可重用）  |
| `idx_user_list`    | `(user_id, deleted_at, created_at)`| 普通  | 加速分页列表查询：按用户过滤、排除软删、按时间排序        |
| `fk_user_words_user`| `user_id`                        | 外键   | 关联 `users.id`，CASCADE DELETE                         |

---

## 表关联关系

```
users (1) ──────────< user_words (N)
  id  ←──────────── user_id
```

- 一个用户可以保存多条单词记录（1 对 N）
- `user_words.user_id` 是外键，关联 `users.id`
- 删除用户时（CASCADE），其所有单词记录一并物理删除
- 单词记录的日常删除使用软删（填写 `deleted_at`），保留数据可审计

---

## 单词规范化说明

查询「是否已保存」和写入时，统一对单词进行规范化处理：

```
normalized = strings.ToLower(strings.TrimSpace(input_word))
```

例如 `"  Apple  "` → `"apple"`，确保查询与保存使用同一 key，避免重复录入。

---

## `examples` JSON 字段格式示例

```json
[
  "She made every effort to improve her English.",
  "His efforts were rewarded with a promotion.",
  "The team put in a great deal of effort to finish the project."
]
```
