# 智能招聘系统（AI Agent 大作业）

> 两层 gRPC 微服务架构 · 双前端独立工程 · 私有 OSS 全流程 · Eino 框架驱动 AI 业务问答

---

## 1. 项目亮点

1. **两层服务架构**：`web-gin-service`（Gin 网关，仅做 HTTP 接入、JWT、参数校验）+ `logic-grpc-service`（gRPC 业务核心，承载 MySQL/OSS/Eino），网关零业务逻辑，全程 gRPC 跨服务调用，**禁止本地函数直连**。
2. **两套独立前端工程**：`hr-frontend`（端口 5174，仅 HR 路由）与 `user-frontend`（端口 5173，仅求职者路由），任一前端不混用对方角色界面。
3. **私有 OSS 全流程闭环**：后端为简历签发 PUT 上传签名 URL，浏览器直传到私有 Bucket；HR 下载也用 GET 签名 URL，本地零文件落盘。简历后缀 + 文件头双校验。
4. **Eino 框架 AI 业务问答**：HR 提问 → 后端查 MySQL 真实业务数据 → 拼业务上下文 → 通过 `github.com/cloudwego/eino-ext/components/model/openai` 调 Eino ChatModel → 持久化历史，刷新自动恢复上下文。完全不裸写 HTTP 调大模型。
5. **JWT 鉴权 + 角色路由组**：`hr` 与 `candidate` 严格分离，单用户一种角色。
6. **零向量、零 RAG、零简历智能匹配**：紧扣作业范围，AI 仅做"基于 MySQL 真实数据的自然语言回答"。

---

## 2. 目录结构

```
final_homework/
├── proto/                       # gRPC 接口定义
│   └── recruit.proto            # 五大服务的 proto 契约
├── logic-grpc-service/          # 业务核心 gRPC 服务（Go）
│   ├── cmd/server/main.go
│   ├── internal/{config,dao,model,service,ossutil,aiclient}/
│   ├── pkg/pb/                  # protoc 生成的 gRPC 代码
│   └── configs/config.example.yaml
├── web-gin-service/             # HTTP 网关（Go + Gin）
│   ├── cmd/server/main.go
│   ├── internal/{config,handler,middleware,jwtutil,rpcclient}/
│   └── configs/config.example.yaml
├── hr-frontend/                 # HR 管理端（Vue 3 + Vite + Element Plus）
├── user-frontend/               # 求职者端（Vue 3 + Vite + Element Plus）
├── go.work                      # Go workspace：两服务共享同一 pb 模块
├── api.md                       # 接口说明
├── db.md                        # 数据库设计
├── README.md                    # 启动部署文档（当前文件）
└── answer.md                    # 拓展设计题答案：接入 OpenClaw / Hermes
```

---

## 3. 环境要求

| 依赖 | 推荐版本 |
|---|---|
| Go | 1.24 +（开发机使用 1.26.1） |
| Node.js | 18 + |
| MySQL | 8.0 + |
| protoc | 25 +（仅需要重新生成 pb 时） |
| 阿里云 OSS Bucket | 已开启「私有」读权限 |
| 大模型 API | 任何兼容 OpenAI 协议的端点（DashScope `qwen-plus` / DeepSeek / Moonshot 均可） |

---

## 4. 初始化步骤

### 4.1 准备 MySQL

```sql
CREATE DATABASE recruit DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_general_ci;
-- 建一个最小权限账号（按需）
-- CREATE USER 'recruit'@'%' IDENTIFIED BY 'xxx';
-- GRANT ALL ON recruit.* TO 'recruit'@'%';
```

启动 `logic-grpc-service` 时会自动 `AutoMigrate` 建表，无需手动建表。

### 4.2 准备阿里云私有 OSS

1. 登录 [阿里云 OSS](https://oss.console.aliyun.com/)，创建 Bucket（推荐华东 1/杭州）。
2. 在「权限管理」中：
   - 读写权限选择 **私有**
   - 关闭「Bucket 公共读」「Object 公共读写」
   - 关闭匿名访问
3. 在「数据安全 → 跨域设置」中新增一条规则：
   - 来源：`http://localhost:5173`、`http://localhost:5174`
   - Methods：`GET`、`PUT`
   - Allowed Headers：`*`
   - Expose Headers：`ETag`
4. 在「访问控制 → 用户与权限」中创建 RAM 子用户，授予该 Bucket 的 `oss:GetObject`、`oss:PutObject` 权限，记录 AccessKey ID / Secret。

### 4.3 准备大模型 API Key

任选一家兼容 OpenAI 协议的服务，例如阿里云 DashScope：

- BaseURL：`https://dashscope.aliyuncs.com/compatible-mode/v1`
- Model：`qwen-plus`（或 `qwen-max`、`deepseek-chat` 等）
- 申请 API Key，准备好备用。

### 4.4 配置文件

> **重要：所有密钥相关配置都仅写入 `configs/config.yaml`，已加入 `.gitignore`，禁止提交。**

```bash
cd logic-grpc-service/configs && cp config.example.yaml config.yaml
cd ../../web-gin-service/configs && cp config.example.yaml config.yaml
```

编辑 `logic-grpc-service/configs/config.yaml`，填入真实的：
- MySQL DSN
- OSS endpoint / region / bucket / access_key_id / access_key_secret
- AI base_url / api_key / model
- JWT secret（建议生成 32 字节随机串）

编辑 `web-gin-service/configs/config.yaml`，填入与 logic 同样的 JWT secret，并确认 `grpc.logic_addr = 127.0.0.1:50051`。

---

## 5. 启动顺序

> 推荐打开 4 个终端，按顺序启动：MySQL → logic → web → 前端。

### 5.1 启动 logic-grpc-service（务必先启动）

```bash
cd logic-grpc-service
go mod tidy        # 仅首次
go run ./cmd/server
# 看到 "[logic] gRPC listening on 0.0.0.0:50051"
```

### 5.2 启动 web-gin-service

```bash
cd web-gin-service
go mod tidy
go run ./cmd/server
# 看到 "[web] HTTP listening on :8080"
```

> 顶层 `go.work` 已配置 Workspace，确保 `web-gin-service` 能直接引用 `logic-grpc-service/pkg/pb`。

### 5.3 启动 user-frontend（求职者端）

```bash
cd user-frontend
npm install
npm run dev        # http://localhost:5173
```

### 5.4 启动 hr-frontend（HR 管理端）

```bash
cd hr-frontend
npm install
npm run dev        # http://localhost:5174
```

---

## 6. 体验流程

### 6.1 求职者侧 (5173)

1. 打开 `http://localhost:5173` → 游客直接看到岗位列表（无需登录）。
2. 点击「登录 / 注册」→ 注册求职者账号 → 自动跳到「我的资料」。
3. 填写姓名 / 电话 / 学历 / 院校 / 技能等，保存。
4. 上传 PDF 简历，浏览器直传 OSS 私有 Bucket（PUT 签名 URL）。
5. 回到岗位列表 → 进入岗位详情 → 点击「一键投递」。
6. 资料 / 简历缺失时，前端会弹窗提示并跳转完善。

### 6.2 HR 侧 (5174)

1. 打开 `http://localhost:5174` → 注册 HR 账号或登录。
2. 在「岗位管理」新增岗位 → 求职者前端将立刻在公共列表看到。
3. 在「候选人台账」分页查看本人岗位的全部投递，点击「查看简历」拿到带签名的 OSS GET URL，在新窗口预览。
4. 在「AI 智能问答」直接对话，可问：
   - 「我目前发布了多少个岗位？」
   - 「我所有岗位累计收到多少份投递？」
   - 「哪个岗位的投递最热门？」
   - 「有没有技能里包含 Go 的候选人？」
5. 关闭浏览器再次打开「AI 智能问答」，所有历史对话从 MySQL 自动恢复。

---

## 7. 重新生成 gRPC 代码（可选）

如果你修改了 `proto/recruit.proto`：

```bash
# 一次性安装插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 在仓库根目录执行（Windows PowerShell 同理）
protoc \
  --go_out=logic-grpc-service/pkg/pb --go_opt=paths=source_relative \
  --go-grpc_out=logic-grpc-service/pkg/pb --go-grpc_opt=paths=source_relative \
  --proto_path=proto proto/recruit.proto
```

---

## 8. 关键技术点速查

| 关注点 | 落地位置 |
|---|---|
| Gin + JWT 鉴权 | `web-gin-service/internal/middleware/middleware.go` |
| gRPC 客户端 | `web-gin-service/internal/rpcclient/client.go` |
| gRPC 服务定义 | `proto/recruit.proto` |
| gRPC 服务实现 | `logic-grpc-service/internal/service/*.go` |
| GORM 数据模型 + AutoMigrate | `logic-grpc-service/internal/model/models.go`、`dao/dao.go` |
| OSS 签名 URL（PUT/GET） + 文件头校验 | `logic-grpc-service/internal/ossutil/oss.go` |
| Eino ChatModel 调用 | `logic-grpc-service/internal/aiclient/eino.go` |
| AI 业务上下文查 MySQL | `logic-grpc-service/internal/service/chat.go: buildBusinessContext()` |
| AI 历史持久化 | `chat_messages` 表 + `Chat / History` RPC |
| 简历后端硬校验（后缀） | `web-gin-service/internal/handler/candidate.go: allowedExt` |
| 简历后端硬校验（文件头） | `logic-grpc-service/internal/ossutil/oss.go: VerifyResumeHeader` |
| 越权防护 | service 层 `assertHR / assertCandidate` |

---

## 9. 常见问题

**Q1：启动 web-gin-service 报 `module ... requires go >= 1.26.1`？**
A：升级本地 Go 版本，或修改 `go.work` 里的 `go` 行与各模块 `go.mod` 的 `go` 行为本机版本。

**Q2：上传简历提示 CORS 错误？**
A：去阿里云 OSS 控制台「跨域设置」补一条规则，允许 `localhost:5173` 的 `PUT` 方法，Allowed Headers `*`。

**Q3：AI 一直报 `eino generate: ...`？**
A：检查 `logic-grpc-service/configs/config.yaml` 里 AI 配置：BaseURL 不要带尾斜杠以外的多余路径，API Key 是否激活，Model 名是否存在于供应商列表。

**Q4：HR 看不到候选人的简历下载？**
A：候选人必须先上传过简历；如已上传仍 404，说明数据库 `candidate_profiles.resume_object_key` 为空，确认候选人调用了 `/api/candidate/resume/confirm`。

---

## 10. 提交前 Checklist

- [ ] `configs/config.yaml` 已写入真实密钥并 **未** 被提交。
- [ ] `logic-grpc-service` 与 `web-gin-service` 均能 `go build ./...` 通过。
- [ ] 两套前端均能 `npm run dev` 启动。
- [ ] 浏览器可走完：注册 → 完善资料 → 上传 PDF 简历 → 投递岗位 → HR 查看投递 → HR 用 AI 问答 → 刷新页面历史仍在。
- [ ] `api.md` / `db.md` / `README.md` / `answer.md` 完整存在。

祝学习愉快！
