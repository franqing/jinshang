# Phone Album Server

基于 **Go + Gin + GORM + SQLite** 的私有相册后端，支持用户鉴权、相册管理与照片上传。

## 技术栈

- Web 框架: [Gin](https://github.com/gin-gonic/gin)
- ORM: [GORM](https://gorm.io)
- 数据库: SQLite（纯 Go 驱动 `github.com/glebarez/sqlite`，无需 CGO）
- 鉴权: JWT (HS256)
- 密码: bcrypt

## 目录结构

```
phone-album-server/
├── cmd/server/main.go        程序入口
├── internal/
│   ├── config/               配置（端口、JWT 密钥、上传限制）
│   ├── database/             GORM 初始化 + AutoMigrate
│   ├── models/               User / Album / Photo
│   ├── middleware/           JWT 鉴权中间件
│   ├── handlers/             user / album / photo handler
│   ├── router/               路由分组装配
│   └── utils/                jwt / password / file / response / pagination
├── uploads/                  静态资源根目录（运行时生成）
│   ├── avatars/
│   └── photos/<album_id>/
└── ...
```

## 启动

```bash
# 默认监听 :8080，使用本地 album.db
go run ./cmd/server

# 自定义端口与 JWT 密钥
$env:PORT="9090"; $env:JWT_SECRET="my-secret"; go run ./cmd/server
```

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8080` | 监听端口 |
| `JWT_SECRET` | `phone-album-secret-change-me` | JWT 签名密钥 |
| `DB_PATH` | `album.db` | SQLite 数据库文件路径 |
| `UPLOAD_DIR` | `uploads` | 上传文件根目录 |

## 接口一览

> 所有需鉴权接口在 Header 中携带 `Authorization: Bearer <token>`

### 公开接口

| Method | Path | Body | 说明 |
| --- | --- | --- | --- |
| POST | `/api/v1/register` | multipart: `username`, `password`, `avatar`(file) | 注册并上传头像 |
| POST | `/api/v1/login` | json: `username`, `password` | 登录获取 Token |

### 鉴权接口

| Method | Path | Body | 说明 |
| --- | --- | --- | --- |
| POST | `/api/v1/albums` | json: `name`, `description`, `is_public` | 创建相册 |
| GET | `/api/v1/albums?page=1&page_size=10` | - | 我的相册列表 |
| GET | `/api/v1/albums/public?page=1&page_size=10` | - | 公开广场（含创建者信息）|
| POST | `/api/v1/albums/:id/photos` | multipart: `photo`(file) | 上传照片到指定相册 |
| GET | `/api/v1/albums/:id/photos?page=1&page_size=10` | - | 查看相册照片（按时间倒序）|

### 静态资源

| Method | Path | 说明 |
| --- | --- | --- |
| GET | `/uploads/*filepath` | 直接访问头像/照片 |

## 示例 curl

```bash
# 1) 注册（含头像）
curl -X POST http://localhost:8080/api/v1/register \
  -F "username=alice" -F "password=123456" -F "avatar=@./avatar.png"

# 2) 登录
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"123456"}'

# 3) 创建相册
curl -X POST http://localhost:8080/api/v1/albums \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"name":"旅行","description":"2026 春游","is_public":true}'

# 4) 上传照片
curl -X POST http://localhost:8080/api/v1/albums/1/photos \
  -H "Authorization: Bearer <TOKEN>" \
  -F "photo=@./img.jpg"

# 5) 公开广场
curl http://localhost:8080/api/v1/albums/public?page=1&page_size=10 \
  -H "Authorization: Bearer <TOKEN>"
```

## 安全要点

- 密码使用 bcrypt 哈希存储，永不明文保存或回传。
- 所有写操作与查看私有数据接口均经 JWT 中间件鉴权。
- 上传文件三重校验：扩展名白名单 + MIME 嗅探 + 大小限制。
- 文件名使用 UUID 重命名，避免覆盖与路径穿越。
- 相册按 `user_id` 分目录存储，照片访问严格做水平越权拦截。
