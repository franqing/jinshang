# SSE (Server-Sent Events) 完整教程

> 每个分支对应一个独立的知识点，由浅入深，逐步演进。

## 分支总览

| 分支 | 说明 |
|---|---|
| `01_基本流程` | 原生 EventSource 基本用法 |
| `02_最佳实践` | 命名事件 + 多类型消息分发 |
| `03_通过header携带TOKEN` | 用 fetch 实现 SSE，通过自定义 header 携带 token |
| `04_通过cookie携带TOKEN` | 用 fetch 实现 SSE，通过 cookie 携带 token |
| `05_集成方案` | event-source-polyfill：兼具 EventSource API 和自定义 header |

---

## 01_基本流程

最小化的 SSE 示例，理解核心流程。

### 服务端

```javascript
const arr = ["金", "山", "办", "公", "W", "P", "S"];

app.get("/api/sse", (req, res) => {
  res.writeHead(200, {
    "Content-Type": "text/event-stream; charset=utf-8",
  });

  let counter = 0;
  const intervalId = setInterval(() => {
    // data: 开头触发前端 onmessage，\n\n 表示本条消息结束
    res.write("data:" + arr[counter] + "\n\n");
    counter++;
    if (counter >= arr.length) clearInterval(intervalId);
  }, 1000);

  res.on("close", () => {
    clearInterval(intervalId);
    res.end();
  });
});
```

### 客户端

```javascript
const eventSource = new EventSource("http://127.0.0.1:3000/api/sse");

eventSource.onmessage = (e) => {
  msgEl.textContent += e.data;
};

// 断开连接
eventSource.close();
```

### 关键点

- 响应头必须是 `Content-Type: text/event-stream`
- 每条消息以 `data:` 开头，以 `\n\n` 结尾
- 无 `event:` 字段的消息会触发 `onmessage`
- `EventSource` 断线后**自动重连**（默认行为）

---

## 02_最佳实践

同一接口通过不同 `event` 字段承载不同类型的消息。

### 服务端

```javascript
const EVENT_TYPES = {
  未读消息: { event: "未读消息", data: "你有一条未读消息" },
  订单更新: { event: "订单更新", data: "订单 #10086 已发货" },
  系统通知: { event: "系统通知", data: "系统将于今晚 22:00 维护" },
};

const intervalId = setInterval(() => {
  const key = eventKeys[tick % eventKeys.length];
  const { event, data } = EVENT_TYPES[key];
  res.write(`event: ${event}\n`);   // 指定事件类型
  res.write(`data: ${data}\n\n`);
  tick++;
}, 2000);
```

### 客户端

```javascript
// 命名事件必须用 addEventListener，onmessage 只能接收无名事件
["未读消息", "订单更新", "系统通知"].forEach((type) => {
  eventSource.addEventListener(type, (e) => {
    document.getElementById(type).textContent = e.data;
  });
});
```

### 消息更新动画

当消息内容不变时，用户感知不到更新。通过 CSS 动画在每次收到消息时给出视觉反馈：

```javascript
el.classList.remove("flash");
void el.offsetWidth; // 强制回流，使动画可以重新触发
el.classList.add("flash");
```

### 关键点

- `event:` 字段指定事件类型，客户端**必须**用 `addEventListener` 监听
- `onmessage` **不会**触发命名事件（这是最常见的坑）
- 推荐用 `Cache-Control: no-cache` + `Connection: keep-alive` 优化响应头

---

## 03_通过 header 携带 TOKEN

原生 `EventSource` **不支持自定义请求头**。本方案用 `fetch` + `ReadableStream` 手动实现 SSE，从而可以自由设置 header。

### 客户端（fetch 实现 SSE）

```javascript
class MySSE {
  constructor(url) {
    this.url = url;
    this.controller = new AbortController();
    this.el = document.getElementById("msg");
    this.init();
  }

  onmessage(data) {
    this.el.textContent += data;
  }

  async init() {
    try {
      const res = await fetch(this.url, {
        method: "GET",
        headers: {
          "Content-Type": "text/event-stream",
          token: localStorage.getItem("token") || "",
        },
        signal: this.controller.signal,
      });

      const reader = res.body.getReader();
      const decoder = new TextDecoder();

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        const text = decoder.decode(value, { stream: true });
        for (const line of text.split("\n")) {
          if (line.startsWith("data:")) {
            this.onmessage(line.slice(5).trim());
          }
        }
      }
    } catch (e) {
      if (e.name === "AbortError") {
        console.log("fetch SSE 已断开连接");
      } else {
        console.error("fetch SSE 错误:", e);
      }
    }
  }

  close() {
    this.controller.abort(); // 通过 AbortController 断开连接
  }
}
```

### 关键点

- `fetch` 可以自由设置任意请求头
- 通过 `ReadableStream` + `TextDecoder` 逐块读取流式数据
- 用 `AbortController` 实现断开连接
- **缺点**：需要自行解析 SSE 协议，不支持自动重连

---

## 04_通过 cookie 携带 TOKEN

利用浏览器自动携带 Cookie 的机制传递 token，无需自定义 header。

### 客户端

fetch 加上 `credentials: "include"`：

```javascript
const res = await fetch(this.url, {
  method: "GET",
  credentials: "include", // 告诉浏览器携带 cookie
  signal: this.controller.signal,
});
```

> 如果用的是原生 `EventSource`，写法为：
>
> ```javascript
> const es = new EventSource("/api/sse", { withCredentials: true });
> ```

### 服务端

```javascript
// CORS 配置
app.use(cors({
  origin: true,
  credentials: true,
}));

// 解析 cookie
app.get("/api/sse", (req, res) => {
  const cookies = Object.fromEntries(
    (req.headers.cookie || "").split("; ").map((c) => c.split("="))
  );
  const token = cookies.token || "";
});
```

### `origin: true` 详解

`origin: true` 表示**动态回显请求的 `Origin` 值**作为 `Access-Control-Allow-Origin` 响应头，即"你从哪来，我就允许哪"：

| 前端请求来源 | 响应头 `Access-Control-Allow-Origin` |
|---|---|
| `http://localhost:8080` | `http://localhost:8080` |
| `http://127.0.0.1:5500` | `http://127.0.0.1:5500` |

**为什么不直接用 `origin: "*"`？** 因为当 `credentials: true`（允许携带 Cookie）时，浏览器规范要求 `Access-Control-Allow-Origin` **不能**是通配符 `*`，必须是具体的域名，否则请求会被拦截。`origin: true` 自动匹配任意来源的同时满足这一要求。

> ⚠️ **生产环境安全建议**：`origin: true` 等同于允许任意站点携带凭证访问接口，存在 CSRF 风险。上线时应替换为明确的白名单：`origin: "https://your-domain.com"`

### 如何设置 Cookie

由后端登录接口通过 `Set-Cookie` 响应头写入，或手动测试：

```javascript
document.cookie = "token=your_token_here; path=/";
```

### 关键点

- Cookie 方案无需 polyfill，原生 `EventSource` 和 `fetch` 都支持
- 跨域必须配置 `credentials: true` 且 origin 不能为 `*`
- **必须通过 HTTP 协议访问页面**（见下方注意事项）

---

## 05_集成方案

使用 [event-source-polyfill](https://www.npmjs.com/package/event-source-polyfill) 库，在保持 `EventSource` API 的同时支持自定义 header。

### 客户端

```html
<script src="https://cdn.jsdelivr.net/npm/event-source-polyfill@1.0.31/src/eventsource.min.js"></script>
<script>
  const eventSource = new EventSourcePolyfill(
    "http://127.0.0.1:3000/api/sse",
    {
      headers: {
        Authorization: "Bearer " + (localStorage.getItem("token") || ""),
      },
    },
  );

  // 用法与原生 EventSource 完全一致
  eventSource.addEventListener("未读消息", (e) => { ... });
  eventSource.close();
</script>
```

### 关键点

- 用法和原生 `EventSource` 几乎一致，学习成本低
- 支持传入自定义 `headers`（原生不支持）
- 保留了自动重连等 EventSource 特性
- 适合需要 header 鉴权 + 命名事件的场景

---

## 三种 Token 方案对比

| | header (fetch) | cookie | event-source-polyfill |
|---|---|---|---|
| 自定义请求头 | ✅ 完全自由 | ❌ 不支持 | ✅ 支持 headers 选项 |
| EventSource API | ❌ 需手动实现 | ✅ 原生支持 | ✅ 完全兼容 |
| 自动重连 | ❌ 需自行实现 | ✅ 原生支持 | ✅ 内置 |
| 命名事件 | ❌ 需自行解析 | ✅ addEventListener | ✅ addEventListener |
| 额外依赖 | 无 | 无 | event-source-polyfill |
| CORS 配置 | 简单 | 需 credentials | 简单 |

---

## 注意事项

> **必须通过 HTTP 协议访问前端页面，不能使用 `file://` 协议直接打开 HTML 文件。**

`file://` 协议下浏览器处于**空源（null origin）** 环境，存在以下限制：

- **Cookie 不生效** — `document.cookie` 无法正常读写，Cookie 不会随请求发送
- **CORS 校验失败** — 请求的 `Origin` 为 `null`，后端无法正确匹配允许的来源
- **`credentials: "include"` 被拒绝** — 浏览器会直接阻止空源携带凭证的跨域请求

推荐使用以下任意方式启动本地 HTTP 服务来访问页面：

```bash
# 方式一：npx（无需全局安装）
npx serve .

# 方式二：VS Code 的 Live Server 插件

# 方式三：Python 内置 HTTP 服务
python -m http.server 8080
```

然后通过 `http://localhost:<port>/index.html` 访问。

## 启动

```bash
# 启动后端
node index.js

# 通过上述方式启动本地 HTTP 服务访问 index.html
```
