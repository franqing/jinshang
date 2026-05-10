# file-share-backend

简易文件上传共享平台后端：Go + Gin + GORM + MySQL。

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `DB_HOST` | localhost | MySQL 主机 |
| `DB_PORT` | 3306 | 端口 |
| `DB_USER` | root | 用户名 |
| `DB_PASSWORD` | root | 密码 |
| `DB_NAME` | file_share_db | 数据库名 |
| `UPLOAD_DIR` | ./uploads | 上传文件存储目录（容器内需与挂载卷一致） |
| `PORT` | 8080 | HTTP 监听端口 |

## 接口

- `POST /api/file/upload` — multipart 表单字段名：`file`
- `GET /api/file/list`
- `POST /api/file/delete` — JSON：`{"id": <文件记录ID>}`

静态访问：`GET /uploads/<存储文件名>`（与 `accessURL` 一致）。

---

## 数据库完整 SQL（建库、建表）

以下为本次项目对应的完整建库、建表语句，可直接在 MySQL 客户端执行。

```sql
-- 创建数据库（utf8mb4）
CREATE DATABASE IF NOT EXISTS file_share_db
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE file_share_db;

-- 文件记录表：原始文件名、存储文件名、路径、大小、类型、上传时间
CREATE TABLE IF NOT EXISTS file_info (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  file_name VARCHAR(255) NOT NULL COMMENT '原始文件名',
  stored_file_name VARCHAR(255) NOT NULL COMMENT '磁盘存储文件名',
  file_path VARCHAR(512) NOT NULL COMMENT '容器内完整存储路径',
  file_size BIGINT NOT NULL COMMENT '文件大小（字节）',
  file_type VARCHAR(128) NOT NULL COMMENT 'MIME 类型',
  upload_time DATETIME(3) NOT NULL COMMENT '上传时间',
  PRIMARY KEY (id),
  KEY idx_upload_time (upload_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='上传文件元数据';
```

若本地已有旧表 `file_records`，可手工迁移：`RENAME TABLE file_records TO file_info;`（数据结构与字段一致时）。

说明：程序首次连接时会执行 GORM `AutoMigrate` 对齐结构；生产环境建议以本文 SQL 为准做版本管理。

## 本地开发（非 Docker）

```bash
cd backend
go mod tidy
export DB_HOST=127.0.0.1
export UPLOAD_DIR=./uploads
go run .
```
