# AI 智能单词本（全栈 Docker 交付）

| 项目信息 | 请填写 |
|----------|--------|
| **姓名** | （请填写） |
| **学校** | （请填写） |
| **学号** | （请填写） |

---

## 任务清单（自查）

- [x] 后端 Go ≥ 1.21 + Gin，JWT 鉴权，密码 bcrypt，**无 CORS 中间件**
- [x] 前端 Vue 3 + Vite，开发环境 `/api` **proxy**，生产环境 **Nginx 反代**
- [x] MySQL 8 + GORM（**禁止 AutoMigrate**），`docs/init.sql` 一键建表
- [x] Docker / Docker Compose：`db` + `backend` + `frontend`，对外仅暴露前端 Nginx 映射端口
- [x] 智能查词（DeepSeek / 通义千问兼容模式）、手动保存、分页列表、软删
- [x] 文档：`README.md`、`docs/api.md`、`docs/db.md`

---

## 项目简介

面向英语学习者的「AI 智能单词本」：**登录后可查询单词**，后端优先命中个人已保存记录；否则调用大模型生成**释义 + 3 条例句**。查询结果仅展示，用户点击**保存**后写入 MySQL，可在单词本中分页浏览与软删除。

### 架构说明

```mermaid
flowchart LR
  subgraph dev [开发环境]
    BrowserDev[浏览器] --> Vite[Vite_dev_server]
    Vite -->|proxy_/api| GinDev[Gin_backend]
    GinDev --> MySQLDev[(MySQL)]
  end
```

```mermaid
flowchart LR
  subgraph prod [Docker生产编排]
    Browser[浏览器] --> Nginx[Nginx_frontend]
    Nginx -->|静态资源| Dist[Vite_dist]
    Nginx -->|"/api"| Gin[Gin_backend]
    Gin --> MySQL[(MySQL_8)]
  end
```

---

## 前置依赖

1. **Docker Desktop**（或兼容的 Docker Engine + Compose V2）
2.（可选本地开发）**Go 1.21+**、**Node.js 20+**

---

## AI API Key 配置

后端通过环境变量读取密钥（**切勿将真实 Key 提交到公开仓库**）。

| 变量名 | 说明 |
|--------|------|
| `DEEPSEEK_API_KEY` | [DeepSeek](https://platform.deepseek.com/) |
| `DASHSCOPE_API_KEY` | [阿里云 DashScope](https://dashscope.aliyuncs.com/) 通义千问兼容 OpenAI 模式 |

**方式一（推荐，Compose）**：在项目根目录创建 `.env`（该文件名已被全局 `.gitignore` 忽略示例可自行添加），内容示例：

```env
JWT_SECRET=请替换为足够长的随机字符串
DEEPSEEK_API_KEY=sk-xxxx
DASHSCOPE_API_KEY=sk-xxxx
```

Compose 已配置 `${DEEPSEEK_API_KEY}`、`${DASHSCOPE_API_KEY}`、`${JWT_SECRET}` 注入 `backend` 服务。

**方式二（本地调试后端）**：复制 [`backend/.env`](backend/.env) 为同名本地文件并填入真实值（示例文件仅含占位符）。

---

## 一键启动（Docker Compose）

在项目根目录 [`docker-gin/`](.) 执行：

```bash
docker compose up -d --build
```

首次启动 MySQL 会通过挂载的 [`docs/init.sql`](docs/init.sql) 自动建库建表。

### 访问地址

- **前端页面（唯一对外入口）**：<http://localhost:8080>  
  （映射关系：`宿主机 8080` → `frontend 容器 80`，避免 Windows 绑定 80 端口权限问题；如需改为 `80:80` 可自行修改 [`docker-compose.yml`](docker-compose.yml)。）
- **后端 Gin**：默认 **不映射宿主机端口**，集群内服务名 `backend:8080`，仅能通过 Docker 网络或 `docker exec` 访问。

### 常用运维命令

```bash
docker compose logs -f backend
docker compose down
```

---

## 本地开发（可选）

适合调试前端热更新或单独排查后端。

### 1. 启动 MySQL

仍推荐使用 Compose 仅启动数据库：

```bash
docker compose up -d db
```

等待 healthy 后，本地后端 `DB_HOST=127.0.0.1`，用户名密码与 [`docker-compose.yml`](docker-compose.yml) 中 `db` 服务一致。

### 2. 启动后端

```bash
cd backend
# 配置 .env 或导出环境变量后
go run .
```

默认监听 `:8080`。

### 3. 启动前端

```bash
cd frontend
npm install
npm run dev
```

Vite 已将 `/api` **代理**至 `http://localhost:8080`，浏览器访问控制台输出的本地 URL（默认 `http://localhost:5173`）。

---

## 目录索引

| 路径 | 说明 |
|------|------|
| [`backend/`](backend/) | Go + Gin 源码与后端 Dockerfile |
| [`frontend/`](frontend/) | Vue3 + Vite 源码、Nginx 配置与前端 Dockerfile |
| [`docs/api.md`](docs/api.md) | HTTP API 文档 |
| [`docs/db.md`](docs/db.md) | 数据库设计文档 |
| [`docs/init.sql`](docs/init.sql) | 初始化 SQL（挂载进 MySQL 容器） |
| [`docker-compose.yml`](docker-compose.yml) | 三服务编排 |

---

## 说明给助教 / 老师

1. **跨域**：后端刻意未启用 CORS；同源访问依赖 **Vite proxy（开发）** 与 **Nginx `proxy_pass`（生产）**。  
2. **数据库**：未使用 GORM AutoMigrate，表结构以 SQL 脚本为单一真相来源（SoT）。  
3. **安全**：密码 bcrypt；JWT 对称密钥务必在生产环境更换。

祝阅卷顺利。
