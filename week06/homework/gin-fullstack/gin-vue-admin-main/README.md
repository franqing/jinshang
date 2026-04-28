# Gin-Vue-Admin 二次开发项目说明

## 项目基本信息

| 项目 | 信息 |
|------|------|
| 学校 | 华中师范大学 |
| 姓名 | 樊莞芹 |
| 学号 | 2023214528 |

---

## 开发任务索引

| 任务编号 | 任务名称 | 状态 |
|----------|----------|------|
| 任务1 | 环境搭建与初始化（SQLite 数据库迁移） | 已完成 |
| 任务2 | 用户行为追踪功能开发（登录IP + 登录时间） | 已完成 |

---

## 任务1 — 环境搭建与初始化

### 说明
放弃 MySQL/PostgreSQL，改用轻量级 SQLite 启动项目。

### 修改内容
- 文件：`server/config.yaml`
- 将 `system.db-type` 由 `mysql` 改为 `sqlite`
- 在 `sqlite` 节填写：`path: "."` 和 `db-name: "gva.db"`

GORM 的 `disable-auto-migrate: false`（默认）会在首次启动时自动完成所有表的创建，无需手动执行 SQL。

### 启动步骤

```bash
# 1. 启动后端
cd server
go run main.go

# 2. 启动前端
cd web
npm install
npm run dev
```

浏览器访问 `http://localhost:8080`，进入系统初始化页面，选择 SQLite 并完成初始化，随后使用管理员账户登录。

---

## 任务2 — 用户行为追踪功能开发

### 业务背景
为提高系统安全性，需要记录每个用户最后一次登录的 IP 地址及登录时间，并在用户管理列表中展示。

### 核心技术实现思路

#### 1. 数据库字段扩展（GORM 模型迁移）

在 `server/model/system/sys_user.go` 的 `SysUser` 结构体中新增两个字段：

```go
LastLoginIp   string     `json:"lastLoginIp"   gorm:"comment:最后登录IP"`
LastLoginTime *time.Time `json:"lastLoginTime" gorm:"comment:最后登录时间"`
```

GORM AutoMigrate 会在服务启动时自动向 `sys_users` 表追加 `last_login_ip` 和 `last_login_time` 两列。

#### 2. 登录时写入数据（Gin 中间件 + GORM 更新）

在 `server/api/v1/system/sys_user.go` 的 `TokenNext` 函数中，JWT 签发成功并记录登录日志后，立即使用 `global.GVA_DB` 更新当前用户记录：

```go
now := time.Now()
global.GVA_DB.Model(&system.SysUser{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
    "last_login_ip":   c.ClientIP(),
    "last_login_time": &now,
})
```

- `c.ClientIP()` 由 Gin 自动从请求头（`X-Forwarded-For` / `X-Real-IP`）或 RemoteAddr 中提取真实 IP。
- 使用指针 `*time.Time` 以支持 NULL（新注册但从未登录的用户）。

#### 3. 前端展示（Vue3 响应式 + 时间格式化）

在 `web/src/view/superAdmin/user/user.vue` 的表格中新增两列：

- "登录IP" 列直接绑定 `prop="lastLoginIp"`，自适应列宽。
- "登录时间" 列使用自定义插槽，调用 `formatDate()` 将后端返回的 ISO 时间字符串格式化为 `YYYY-MM-DD HH:mm`：

```js
const formatDate = (dateStr) => {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}
```

无需引入额外的日期库，利用原生 `Date` 对象完成格式化，保持项目依赖简洁。

---

## 验证步骤

1. 启动前后端服务（见任务1启动步骤）。
2. 使用管理员账户登录，进入「超级管理员 → 用户管理」。
3. 新增一个普通用户（如 `user_a`）。
4. 用另一个浏览器或无痕窗口，访问相同地址并以新用户登录。
5. 回到管理员浏览器，刷新「用户管理」页面，可见 `user_a` 行的「登录IP」和「登录时间」已正确填充。
