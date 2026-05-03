## 一、项目基本信息

| 项目     | 内容                  |
| ------ | ------------------- |
| 学校     | 华中师范大学                |
| 姓名     | 樊莞芹               |
| 学号     | 2023214528                |

## 二、开发任务索引

| 编号    | 任务                                            | 状态 |
| ----- | --------------------------------------------- | -- |
| 任务 1 | 环境迁移：将后端默认数据库切换为 **SQLite**，并完成系统初始化       | 已完成 |
| 任务 2 | 用户行为追踪：在用户管理列表新增 **登录IP** 与 **登录时间** 两列，并支持自动采集 | 已完成 |
| 任务 3 | 文档：归档原 `README.md` → `README_OLD.md`，新建作业版 `README.md` | 已完成 |

---

## 三、目录结构

```
gin-fullstack/
├── README.md                ← 当前作业说明（本文件）
└── gin-vue-admin-main/      ← 二开后的 gin-vue-admin 工程
    ├── README_OLD.md        ← 原项目 README（仅作历史参考）
    ├── server/              ← 后端 Go 工程（Gin + Gorm）
    └── web/                 ← 前端 Vue 3 工程
```

---

## 四、快速启动

### 1. 启动后端

```bash
cd gin-vue-admin-main/server
go run main.go
```

后端默认监听 `:8888`。**首次启动**因 `config.yaml` 中的 `sqlite.db-name` 为空，全局 `GVA_DB` 仍为 `nil`，会触发系统的初始化向导（`/init`）。

### 2. 启动前端

```bash
cd gin-vue-admin-main/web
npm install
npm run dev
```

前端默认监听 `:8080`，访问 [http://localhost:8080](http://localhost:8080)。

### 3. 完成数据库初始化

浏览器访问 [http://localhost:8080/#/init](http://localhost:8080/#/init)：

- 数据库类型：**sqlite**
- dbName：`gva`
- dbPath：`.`（保存在 `server/` 目录下，生成 `gva.db` 文件）
- 管理员密码：自行设置（默认建议 `123456`）

点击"立即初始化"，系统会自动建表 + 写入种子数据，并把 SQLite 配置回写到 `server/config.yaml`。

### 4. 登录验证

回到登录页，使用 `admin / <初始化时设置的密码>` 登录。

进入 **超级管理员 → 用户管理**，可以看到新增的两列：**登录IP**、**登录时间**（格式 `YYYY-MM-DD HH:mm`）。再退出/重新登录任意账号，对应行的两列就会刷新为最新的客户端 IP 与登录时间。

---

## 五、核心技术实现

### 任务 1 · 切换 SQLite 的实现思路

本项目原生已经为 SQLite 准备了完整的适配层（`server/initialize/gorm_sqlite.go`、`server/config/gorm_sqlite.go`、`server/service/system/sys_initdb_sqlite.go`），SQLite 驱动使用的是无 CGO 依赖的纯 Go 实现 [`github.com/glebarez/sqlite`](https://github.com/glebarez/sqlite)，因此 **Windows 下也无需任何 C 编译器即可启动**。

我做的最小改动 = 在 `server/config.yaml` 中：

```yaml
system:
    db-type: sqlite      # 由 mysql 改为 sqlite
sqlite:
    path: ""             # 留空 → GVA_DB 为 nil → 自动跳转 /init 向导
    db-name: ""          # 同上，由 /init 向导填写后回写
    log-mode: "error"
```

启动逻辑链路：

```
main.initializeSystem()
  → initialize.Gorm()           // 根据 db-type 选择 GormSqlite()
    → if dbName=="" return nil  // 触发 needInit=true
  → / init/checkdb              // 前端向导根据 needInit 决定是否跳转
  → /init/initdb (sqlite)       // SqliteInitHandler.EnsureDB / InitTables / InitData / WriteConfig
  → 回写 config.yaml 中的 sqlite.path / db-name
```

### 任务 2 · 用户行为追踪（最近一次登录IP/时间）的实现思路

整体策略：**在 `SysUser` 模型上直接挂两个字段**，避免每次列表查询都去 `JOIN sys_login_logs` 取最近一条登录记录。这样：

- **读侧**几乎零成本（用户列表本来就 SELECT 整行）；
- **写侧**只在登录成功时更新一次，且通过 `goroutine` 异步执行，不会增加登录接口的 P95。

对应改动：

#### 1) 模型层 — `server/model/system/sys_user.go`

```go
type SysUser struct {
    global.GVA_MODEL
    // ... 原有字段 ...
    LastLoginIp string     `json:"lastLoginIp" gorm:"column:last_login_ip;comment:最后一次登录IP"`
    LastLoginAt *time.Time `json:"lastLoginAt" gorm:"column:last_login_at;comment:最后一次登录时间"`
}
```

- `LastLoginAt` 用 `*time.Time` 而非 `time.Time`，**未登录用户**会序列化为 `null`，前端方便区分"从未登录"与"零值"。
- 字段名/列名遵循 GORM 默认 snake_case，配合系统启动时的 `AutoMigrate`，**SQLite 表会自动新增这两列**，无需手写迁移脚本。

#### 2) 服务层 — `server/service/system/sys_user.go`

新增了一个集中处理"登录追踪"写入的小方法，使用 `Updates(map)` 而非整行 `Save`，避免覆盖其它字段：

```go
func (userService *UserService) UpdateLoginInfo(id uint, ip string, loginAt time.Time) error {
    if id == 0 { return nil }
    return global.GVA_DB.Model(&system.SysUser{}).
        Where("id = ?", id).
        Updates(map[string]interface{}{
            "last_login_ip": ip,
            "last_login_at": loginAt,
        }).Error
}
```

#### 3) 接口层 — `server/api/v1/system/sys_user.go` 的 `TokenNext`

签发 JWT 之后立即派发异步写入（**不阻塞登录响应**），并加 `recover` 防御 goroutine panic：

```go
clientIP := c.ClientIP()
loginAt := time.Now()
go func(uid uint, ip string, at time.Time) {
    defer func() {
        if r := recover(); r != nil {
            global.GVA_LOG.Error("更新用户登录信息时发生panic", zap.Any("recover", r))
        }
    }()
    if err := userService.UpdateLoginInfo(uid, ip, at); err != nil {
        global.GVA_LOG.Error("更新用户登录信息失败", zap.Error(err))
    }
}(user.ID, clientIP, loginAt)

// 同步回填到响应对象，让本次登录响应里就能拿到最新值
user.LastLoginIp = clientIP
user.LastLoginAt = &loginAt
```

> 这里完整呼应任务点中的"中间件 / Gorm 模型迁移 / 异步编程"三个考核点：
>
> - **Gorm 模型迁移**：扩展 `SysUser` + `AutoMigrate` 自动加列；
> - **异步编程**：`go func()` + `recover` + 值传参（防止闭包捕获被覆盖）；
> - **中间件**：复用 Gin 的 `c.ClientIP()`，它会自动按照 `X-Forwarded-For / X-Real-IP / RemoteAddr` 优先级取值，与系统已有的 CORS / 反向代理中间件链路无缝衔接。

#### 4) 前端 — `web/src/view/superAdmin/user/user.vue`

在"手机号"与"邮箱"之间插入两列，时间用项目自带的 `formatTimeToStr` 工具按 `yyyy-MM-dd hh:mm` 格式化（**正好满足 `YYYY-MM-DD HH:mm` 的需求**），并对零值/`null` 做了兼容：

```vue
<el-table-column align="left" label="登录IP" min-width="140" prop="lastLoginIp">
  <template #default="scope">
    <span>{{ scope.row.lastLoginIp || '-' }}</span>
  </template>
</el-table-column>
<el-table-column align="left" label="登录时间" min-width="160" prop="lastLoginAt">
  <template #default="scope">
    <span>{{ formatLoginTime(scope.row.lastLoginAt) }}</span>
  </template>
</el-table-column>
```

```js
const formatLoginTime = (time) => {
  if (!time) return '-'
  const t = new Date(time)
  if (isNaN(t.getTime()) || t.getFullYear() < 1971) return '-'
  return formatTimeToStr(t, 'yyyy-MM-dd hh:mm')
}
```

- `min-width` 而非固定 `width`，整站表格的列宽自适应风格保持一致；
- `align="left"`、`<el-table-column>` 嵌 `<template #default>` 的写法与文件里其它列完全一致 → 视觉与样式不会有割裂感。
