# calc-server 说明文档

分布式计算网关：接收多个文本文件中的算术表达式，并发计算后返回汇总结果，并将结果持久化到本地，同时异步上报到远程地址。

## 环境要求

- Go 1.26+
- 可选：`curl`（用于接口测试）

## 项目结构

```
calc-server/
├── main.go              # 入口，注册路由
├── config/              # 配置加载（.env）
├── handler/             # HTTP 接口处理
├── calculator/          # 表达式解析与计算
├── storage/             # 结果文件读写
├── reporter/            # 远程上报
├── data/                # 测试数据（a.txt ~ e.txt）
├── testdata/            # 小规模测试文件
├── results/             # 计算结果输出目录（自动创建）
└── .env                 # 环境变量（需自行配置）
```

## 配置

在项目根目录创建 `.env` 文件：

```env
REPORT_URL=https://365.kdocs.cn/chatflow/api/v2/func/webhook/你的webhook地址
```

| 变量 | 说明 |
|------|------|
| `REPORT_URL` | 远程上报地址，程序启动时读取；未配置时仅打警告日志，计算接口仍可用 |

默认监听端口：`8080`（见 `config/config.go`）。

## 启动服务

```powershell
cd d:\jinshan\calc-server
go run .
```

看到日志 `分布式计算网关启动，监听 :8080` 即表示启动成功。

---

## API 说明

### 1. 计算并上报 — `POST /api/calculate`

**Content-Type**：`multipart/form-data`

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `username` | string | 是 | 学生用户名 |
| `uuid` | string | 是 | 学生唯一标识 |
| `files` | file[] | 是 | 待计算文件，可多次指定 |

**成功响应**（`200`）：

```json
{
  "req_start": 1712345678000,
  "req_end": 1712345678050,
  "details": {
    "a.txt": "46,392,66",
    "b.txt": "54,95,91"
  },
  "sum_list": "275921,291300",
  "total_count": 2035,
  "result_file": "result_1712345678000.txt"
}
```

| 字段 | 说明 |
|------|------|
| `req_start` / `req_end` | 请求开始/结束时间戳（毫秒） |
| `details` | 各文件名 → 逗号分隔的计算结果（响应中为 JSON 对象） |
| `sum_list` | 各文件结果总和，与 `details` 中文件顺序一致（按文件名升序） |
| `total_count` | 所有文件中有效算式总数 |
| `result_file` | 本地保存的结果文件名 |

**示例**（需先 `cd` 到 `data` 目录，或写绝对路径）：

```bash
curl -X POST http://localhost:8080/api/calculate \
  -F "username=fanguanqin" \
  -F "uuid=d3a2329-100e-4cfb-a3a6-a1e1ec7c7a8c" \
  -F "files=@a.txt" \
  -F "files=@b.txt" \
  -F "files=@c.txt" \
  -F "files=@d.txt" \
  -F "files=@e.txt"
```

PowerShell 使用绝对路径示例：

```powershell
curl.exe -X POST "http://localhost:8080/api/calculate" `
  -F "username=fanguanqin" `
  -F "uuid=d3a2329-100e-4cfb-a3a6-a1e1ec7c7a8c" `
  -F "files=@d:\jinshan\calc-server\data\a.txt" `
  -F "files=@d:\jinshan\calc-server\data\b.txt" `
  -F "files=@d:\jinshan\calc-server\data\c.txt" `
  -F "files=@d:\jinshan\calc-server\data\d.txt" `
  -F "files=@d:\jinshan\calc-server\data\e.txt"
```

---

### 2. 结果文件列表 — `GET /api/result/list`

**响应**：

```json
{
  "files": ["result_1712345678000.txt", "result_1779004754628.txt"]
}
```

---

### 3. 查看 / 下载结果 — `GET /api/result/detail`

| 参数 | 必填 | 说明 |
|------|------|------|
| `fileid` | 是 | 结果文件名，如 `result_1712345678000.txt` |
| `download` | 否 | 为 `1` 时以附件下载 |

查看内容：

```bash
curl "http://localhost:8080/api/result/detail?fileid=result_1712345678000.txt"
```

下载文件：

```bash
curl -O "http://localhost:8080/api/result/detail?fileid=result_1712345678000.txt&download=1"
```

---

## 远程上报

### 上报时机

计算成功后，在**后台异步**向 `REPORT_URL` 发送 `POST`（`application/json`），不阻塞接口响应。

### 上报体格式

注意：`details` 在上报时为 **JSON 字符串**（已转义），不是 JSON 对象。

```json
{
  "username": "fanguanqin",
  "uuid": "d3a2329-100e-4cfb-a3a6-a1e1ec7c7a8c",
  "req_start": 1712345678000,
  "req_end": 1712345678050,
  "details": "{\"a.txt\":\"46,392,66\",\"b.txt\":\"54,95,91\"}",
  "sum_list": "275921,291300",
  "total_count": 2035,
  "md5": "a632607c967cd7e7fcac2f075c4e545d"
}
```

| 字段 | 说明 |
|------|------|
| `md5` | 对 `details` 字符串（UTF-8）计算的 MD5，32 位小写十六进制 |
| `details` 键序 | 按文件名升序序列化，与 `sum_list` 顺序一致 |

### 上报失败处理

- 上报失败**不影响**计算接口返回（仍为 `200` 及正常 JSON）
- 失败信息仅写入服务日志，例如：`远程上报失败: ...` 或 `远程上报成功，状态码: 200`

---

## 结果文件

### 命名与路径

- 路径：`./results/`
- 命名：`result_{req_start毫秒时间戳}.txt`
- 示例：`result_1779004754628.txt`

### 内容格式

- 按**文件名升序**排列各文件
- 每行：`原始表达式=计算结果`
- 不同文件内容连续排列，无分隔标题

示例：

```
12+34=46
56*7=392
10+90=100
```

---

## 表达式规则

- 每行一条表达式，支持运算符：`+`、`-`、`*`、`/`
- 空行忽略
- 除数为 0 或无法解析的行 → 该文件解析失败，整次请求返回 `400`
- 支持负数操作数（从第二个字符起识别运算符，避免与负号混淆）

---

## 错误处理

| 场景 | HTTP 状态码 | 响应 |
|------|-------------|------|
| 缺少 `username` 或 `uuid` | 400 | `{"error":"username and uuid are required"}` |
| 未上传文件 | 400 | `{"error":"no files uploaded"}` |
| 文件解析失败 | 400 | `{"error":"invalid expression in file: xxx.txt"}` |
| `fileid` 缺失 | 400 | `{"error":"fileid is required"}` |
| 结果文件不存在 | 404 | `{"error":"file not found"}` |
| 远程上报失败 | 200 | 正常返回计算结果，日志记录失败 |

---

## 测试数据说明（`data/`）

作业要求对 `data` 目录下 **五个文件**（`a.txt` ~ `e.txt`）进行测试。

当前仓库中以下 **3 行无法解析**，若原样上传会导致 `400`：

| 文件 | 内容 |
|------|------|
| `e.txt` | `i-` |
| `c.txt` | `a+b` |
| `c.txt` | `caik` |

五文件有效算式合计 **2035** 条（2038 行非空内容减去上述 3 行）。若老师下发的标准数据不含这三行，应使用官方数据包覆盖本地 `data` 后**原样上传**；若必须原样包含非法行，则按规范应返回 `400`，无法完成成功上报。

**五文件全部成功时的参考指标**（剔除上述 3 行后）：

| 字段 | 值 |
|------|-----|
| `total_count` | `2035` |
| `sum_list` | `275921,291300,321818,257833,316744` |
| `md5` | `a632607c967cd7e7fcac2f075c4e545d` |

---

## 作业提交检查清单

1. `.env` 中 `REPORT_URL` 已配置且有效  
2. 服务已启动，计算请求返回 `200`  
3. 日志出现 `远程上报成功，状态码: 200`  
4. 平台上 `username`、`uuid` 正确，`total_count` 为 `2035`（五文件完整场景）  
5. `GET /api/result/list` 能列出 `result_*.txt`  
6. `GET /api/result/detail` 能查看 / 下载对应结果文件  
