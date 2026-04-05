# 学习管理平台（Course Learning Platform）

## 项目基本信息
- 姓名：樊莞芹
- 学校：华中师范大学
- 学号：2023214528
- 项目路径：`course`（含 `client` + `server`）

## 开发任务索引
- [x] 登录与认证（`/api/auth`）
- [x] 仪表盘（学生/课程/选课统计与图表）
- [x] 课程管理（分页、搜索、增删改、服务端排序）
- [x] 学生管理（分页、搜索、详情）
- [x] 学习记录统计（选课人数、平均成绩、分布、地理图）
- [x] 学习总结（Markdown 渲染、代码高亮、图片显示）
- [x] 静态资源托管（`/api/static/*`）
- [x] 通用接口层（`axios` + token 拦截）
- [x] ESLint/TypeScript 与 Ant Design 5 兼容修复

## 核心技术实现
### 前端（client）
- React + TypeScript + Vite
- Ant Design 组件库（`Card`, `Table`, `Pagination`, `Form` 等）
- 路由：`react-router-dom`（多页面模块/权限控制）
- API：`axios` 封装统一 `baseURL`、请求头 `Authorization`、401 重定向、错误提示
- 课程排序：`Table` 的 `onChange` 传 `sorter`，向 `/api/courses?sortField=student_count&sortOrder=asc|desc` 请求
- 学习总结（`summary`）：
  - `marked` 解析 `summary.md`，    
  - 自定义 `renderer.code` 代码高亮（`highlight.js`）
  - 自定义 `renderer.image` 将相对路径 `assets/flower.png` 转为 `/api/static/assets/flower.png`

### 后端（server）
- Koa2 + Router + better-sqlite3
- JWT 认证中间件（`Authorization: Bearer <token>`）
- API：
  - `GET /api/dashboard` 统计数据
  - `GET/POST/PUT/DELETE /api/courses` 课程列表、排序、添加、编辑、删除
  - `GET /api/students` 学生列表
  - `GET /api/summary` 读取 `data/summary.md`
  - `GET /api/static/*` 访问 `data/*` 静态文件
- 防护：
  - `static` 路由过滤目录穿越，`normalize` + 前缀匹配
  - 服务端排序字段白名单（`course_name`、`student_count` 等）
  - 全局异常捕获统一返回 `{code,msg,data}`

## 其他希望老师看到的内容
- 已修复“选课人数少 1”统计问题，并校对 SQL 汇总逻辑
- 已处理 Ant Design 与 TypeScript 的高亮报错（例如 `Table` 排序与 `pagination` API）
- 已处理生产静态托管：`npm run build` 产物放 `client/dist`，`server` 通过 `koa-static` 直接提供
- 已验证前端开发调试（5173 + /api 代理到3000）和生产访问（3000 一站式页面+接口）

## 核心技术点讲解与优化思路
### 1. Markdown 图片路径解决方案
- 在 `summary.md` 中：`![flower](assets/flower.png)`
- 下载到前端时，base URL 会指向前端 SPA 页面，若不改会 404；解决：`marked` 自 `image` 渲染中 `href = '/api/static/' + href`
- 后端 `faviconRoute` 读取 `data/assets/flower.png`，返回 `image/png`

### 2. 服务端排序与防注入
- 课程排序请求示例：`/api/courses?page=1&pageSize=10&sortField=student_count&sortOrder=desc`
- 后端只接收预设字段，避免 `ORDER BY` 直接拼接风险

### 3. 生产环境静态托管实现
- 打包后 `client/dist` 内容由 `server/src/index.js` `koa-static` 托管
- 访问 `http://localhost:3000` 直接弹出前端页面，SPA fallback 处理除 `/api/*` 以外路由

### 4. 额外优化建议（可写到作业补充）
- 增加测试：前端 `React Testing Library`、后端 `supertest` + `jest`
- 添加缓存：`/api/dashboard`、`/api/courses` 结果缓存
- 添加角色分层：普通学生/管理员权限区分
- 使用 `nginx` 或 CDN 做静态托管，生产上可提高性能和安全
