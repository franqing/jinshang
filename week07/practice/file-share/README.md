# Docker 课堂练习：简易文件上传共享平台

前后端分离 + **MySQL 数据持久化**（`mysql-data` 目录挂载）+ **上传文件本地挂载**（`upload-files` 目录映射进后端容器）。前端通过 Nginx 反向代理调用后端 `/api/*` 与静态文件 `/uploads/*`。

## 目录结构

```
week07/practice/file-share
├── frontend/           # 静态前端 + Dockerfile + Nginx 代理配置
├── backend/            # Go + Gin + GORM + Dockerfile（详见 backend/README.md 中的完整 SQL）
├── mysql-data/         # MySQL 持久化（运行时生成数据文件；仓库内仅保留 .gitkeep）
├── upload-files/       # 上传文件挂载目录（运行时写入；仓库内仅保留 .gitkeep）
├── docker-compose.yml
├── dockerignore        # 作业要求的 Docker 忽略模板（构建上下文在子目录，详见下文）
├── .gitignore
└── README.md           # 本文档
```

### 关于根目录 `dockerignore`

Docker 默认读取的是**构建上下文目录**下的 `.dockerignore`（本项目已在 `frontend/`、`backend/` 各自维护）。根目录 `dockerignore` 作为作业要求的汇总参考；若需在仓库根执行自定义构建，可复制为 `.dockerignore` 或按需合并到子目录。

## 前置条件

- 已安装 [Docker](https://docs.docker.com/get-docker/) 与 [Docker Compose](https://docs.docker.com/compose/)
- 端口 **3306**（MySQL）、**8080**（后端 API）、**8088**（前端页面）未被占用

## 一键启动

在项目根目录 `file-share` 执行：

```bash
docker compose up -d --build
```

首次启动 MySQL 初始化可能需要数十秒，健康检查通过后会自动拉起后端。

## 访问方式

| 说明 | 地址 |
|------|------|
| **前端页面（推荐）** | http://localhost:8088 |
| **后端 API（直连调试）** | http://localhost:8080 |

默认数据库：`file_share_db`，用户 `root` / 密码 `root`（仅适用于本地练习，切勿用于生产）。

## 核心业务接口（前后端联调）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/file/upload` | `multipart/form-data`，字段名 **`file`** |
| GET | `/api/file/list` | 返回全部文件记录列表 |
| POST | `/api/file/delete` | JSON：`{"id": <记录ID>}` |

上传成功响应中含 **`accessURL`**（形如 `/uploads/<存储文件名>`）；浏览器经过前端 Nginx 访问时需使用同源路径（页面已处理）。

## 持久化与挂载说明

- **`./mysql-data` → 容器 `/var/lib/mysql`**：数据库文件持久化到本机，删除容器不丢库（除非删掉该目录）。
- **`./upload-files` → 后端容器 `/app/uploads`**：上传实体文件保存在本机目录，便于查看与备份。

停止服务：

```bash
docker compose down
```

如需连同匿名卷一并清理（**不会删除已挂载的 `mysql-data`、`upload-files` 目录内容**）：

```bash
docker compose down --remove-orphans
```

## 数据库脚本位置

完整 **建库、建表 SQL** 已写在 **`backend/README.md`**，可直接复制到 MySQL 客户端执行（与 GORM 模型字段一致）。

## 常见问题

1. **后端反复重启**：多为 MySQL 尚未就绪；Compose 已配置 `depends_on` + `healthcheck`，请稍等或查看 `docker compose logs backend`。  
2. **端口冲突**：修改 `docker-compose.yml` 中对应 `ports` 映射即可。  
3. **上传大文件失败**：前端 Nginx 已设置 `client_max_body_size 100M`，可按需调大。
