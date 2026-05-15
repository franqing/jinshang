# API 接口文档

本文档描述「AI 智能单词本」后端 HTTP JSON API。  
**统一前缀**：`/api`  
**统一响应信封**（JSON）：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

- `code === 0` 表示业务成功；非 0 表示失败（同时 HTTP 状态码通常为 4xx / 5xx）。
- 失败时 `data` 通常省略，仅返回 `code` 与 `message`。

---

## 鉴权说明

除注册、登录外，其余接口均需在请求头携带 JWT：

```
Authorization: Bearer <token>
```

Token 由登录接口返回，前端建议保存在 `localStorage`（示例项目键名 `wb_token`）。

---

## 错误码约定

| code    | HTTP | 含义说明 |
|---------|------|----------|
| 0       | 200  | 成功 |
| 40001   | 400  | 请求参数错误或格式非法 |
| 40101   | 401  | 未登录或 Token 无效 / 过期 |
| 40301   | 403  | 无权访问（预留） |
| 40401   | 404  | 资源不存在 |
| 40901   | 409  | 资源冲突（如用户名已注册、单词已在单词本） |
| 50001   | 500  | 服务器内部错误 |
| 50201   | 502  | AI 上游调用失败（网络 / HTTP 非 2xx / 供应商报错） |
| 50202   | 502  | AI 返回内容无法解析为约定 JSON |

---

## 1. 用户注册

- **路径**：`POST /api/auth/register`
- **鉴权**：不需要

### 请求体（JSON）

| 字段       | 类型   | 必填 | 说明 |
|------------|--------|------|------|
| username   | string | 是   | 用户名，最长 64 |
| password   | string | 是   | 密码，不少于 6 位 |

### 成功示例

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "username": "alice"
  }
}
```

### 失败示例

用户名已存在（409 / 40901）：

```json
{
  "code": 40901,
  "message": "用户名已存在"
}
```

---

## 2. 用户登录

- **路径**：`POST /api/auth/login`
- **鉴权**：不需要

### 请求体（JSON）

| 字段       | 类型   | 必填 |
|------------|--------|------|
| username   | string | 是   |
| password   | string | 是   |

### 成功示例

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_in": 259200,
    "user_id": 1
  }
}
```

`expires_in` 单位为秒（默认约等于 `JWT_EXPIRE_HOURS * 3600`）。

### 失败示例（401 / 40101）

```json
{
  "code": 40101,
  "message": "用户名或密码错误"
}
```

---

## 3. 智能查询单词

- **路径**：`POST /api/words/query`
- **鉴权**：需要 Bearer Token

### 业务逻辑概要

1. 将 `word` 规范化：`trim + 转小写`。
2. 若当前用户单词本中**存在未软删**的同名记录，则直接返回数据库内容，`source` 为 `database`。
3. 否则调用所选 AI（`deepseek` 或 `qwen`），返回释义与 3 条例句，`source` 为 `ai`。  
   **注意**：此步骤**不会写入数据库**。

### 请求体（JSON）

| 字段         | 类型   | 必填 | 说明 |
|--------------|--------|------|------|
| word         | string | 是   | 英文单词 |
| ai_provider  | string | 是   | `deepseek` 或 `qwen` |

### 成功示例（来自 AI）

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "word": "effort",
    "definition": "n. 努力；力气",
    "examples": [
      "Great effort leads to great results.",
      "She put a lot of effort into learning Japanese.",
      "The task requires considerable effort."
    ],
    "ai_provider": "deepseek",
    "source": "ai"
  }
}
```

### 成功示例（来自数据库）

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "word": "effort",
    "definition": "...",
    "examples": ["...", "...", "..."],
    "ai_provider": "deepseek",
    "source": "database"
  }
}
```

### 失败示例

- AI Key 未配置（400 / 40001）：`未配置有效的 DEEPSEEK_API_KEY` 等。
- AI JSON 解析失败（502 / 50202）。

---

## 4. 手动保存单词

- **路径**：`POST /api/words/save`
- **鉴权**：需要 Bearer Token

将前端展示的查询结果写入 MySQL，与当前 `user_id` 绑定。  
若该单词曾因软删除移除，则应用层会**恢复**该行（清空 `deleted_at` 并更新内容）。

### 请求体（JSON）

| 字段         | 类型     | 必填 | 说明 |
|--------------|----------|------|------|
| word         | string   | 是   | 单词原文（后端会规范化） |
| definition   | string   | 是   | 释义 |
| examples     | string[] | 是   | **恰好 3 条**英文例句 |
| ai_provider  | string   | 是   | `deepseek` 或 `qwen` |

### 成功示例

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 12
  }
}
```

### 失败示例（409 / 40901）

单词已在单词本且未删除：

```json
{
  "code": 40901,
  "message": "该单词已在单词本中"
}
```

---

## 5. 分页获取单词列表

- **路径**：`GET /api/words`
- **鉴权**：需要 Bearer Token

### Query 参数

| 参数       | 类型 | 默认 | 说明 |
|------------|------|------|------|
| page       | int  | 1    | 页码，从 1 开始 |
| page_size  | int  | 5    | 每页条数，最大 100 |

仅返回**当前用户**且**未软删**的记录，按 `created_at` 降序。

### 成功示例

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "total": 25,
    "list": [
      {
        "id": 12,
        "word": "effort",
        "definition": "n. 努力",
        "examples": ["...", "...", "..."],
        "ai_provider": "deepseek",
        "created_at": "2026-05-13 18:30:00"
      }
    ]
  }
}
```

---

## 6. 删除单词（软删除）

- **路径**：`DELETE /api/words/:id`
- **鉴权**：需要 Bearer Token

### 路径参数

| 参数 | 类型 | 说明 |
|------|------|------|
| id   | uint64 | 单词记录主键 |

### 成功示例

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "deleted": true
  }
}
```

### 失败示例（404 / 40401）

记录不存在或不属于当前用户：

```json
{
  "code": 40401,
  "message": "记录不存在"
}
```

---

## 附录：跨域策略说明

按课程要求，**后端不提供 CORS 响应头**。  

- **开发环境**：由 Vite `server.proxy` 将浏览器同源路径 `/api` 转发至 Gin。  
- **生产环境**：由前端 Nginx 容器 `proxy_pass` 将 `/api` 转发至 `backend:8080`，浏览器始终与页面同源。
