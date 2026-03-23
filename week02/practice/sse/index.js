const express = require("express");
const cors = require("cors");
const cookieParser = require("cookie-parser");

const app = express();
const PORT = 3000;

// 允许的源列表
const allowedOrigins = [
  'http://localhost:3000',
  'http://127.0.0.1:3000',
  'http://localhost:5500',
  'http://127.0.0.1:5500',
  'http://localhost:55379',
  'http://127.0.0.1:55379'
];

// CORS 配置 - 完全依赖 cors 中间件处理 OPTIONS
app.use(cors({
  origin: function (origin, callback) {
    // 允许没有 origin 的请求（如 Postman）
    if (!origin) return callback(null, true);
    
    if (allowedOrigins.indexOf(origin) !== -1) {
      callback(null, true);
    } else {
      console.log(`CORS blocked: ${origin}`);
      // 开发环境下临时允许所有
      callback(null, true);
    }
  },
  credentials: true,
  methods: ['GET', 'POST', 'PUT', 'DELETE', 'OPTIONS'],
  allowedHeaders: ['Content-Type', 'Authorization', 'token', 'Cookie']
}));

app.use(express.json());
app.use(cookieParser());

// 添加请求日志中间件
app.use((req, res, next) => {
  console.log(`${req.method} ${req.url}`);
  next();
});

// 登录接口
app.post("/api/login", (req, res) => {
  console.log('登录请求:', req.body);
  const { username, password } = req.body;
  
  // 简单验证：用户名 admin，密码 123456
  if (username === 'admin' && password === '123456') {
    const token = 'mock-jwt-token-' + Date.now();
    
    // 设置 cookie
    res.cookie('token', token, {
      httpOnly: true,
      maxAge: 3600000, // 1小时
      sameSite: 'lax'
    });
    
    console.log('登录成功，token:', token);
    res.json({
      success: true,
      token: token,
      message: '登录成功'
    });
  } else {
    console.log('登录失败：用户名或密码错误');
    res.status(401).json({
      success: false,
      message: '用户名或密码错误'
    });
  }
});

// 登出接口
app.post("/api/logout", (req, res) => {
  res.clearCookie('token');
  res.json({ success: true, message: '已登出' });
});

// SSE 基础接口（对应 demo1）
app.get("/api/sse", (req, res) => {
  console.log('SSE 连接: /api/sse');
  
  res.setHeader("Content-Type", "text/event-stream");
  res.setHeader("Cache-Control", "no-cache");
  res.setHeader("Connection", "keep-alive");

  let count = 0;

  const timer = setInterval(() => {
    count++;
    res.write(`data: 当前时间 ${new Date().toLocaleTimeString()} (消息 ${count}/10)\n\n`);

    if (count >= 10) {
      clearInterval(timer);
      res.write(`data: 连接结束\n\n`);
      res.end();
    }
  }, 1000);
  
  req.on('close', () => {
    console.log('SSE 连接关闭: /api/sse');
    clearInterval(timer);
  });
});

// 命名事件 SSE（对应 demo2）
app.get("/api/sse/named", (req, res) => {
  console.log('SSE 连接: /api/sse/named');
  
  res.setHeader("Content-Type", "text/event-stream");
  res.setHeader("Cache-Control", "no-cache");
  res.setHeader("Connection", "keep-alive");

  const events = [
    { event: '未读消息', data: '您有3条未读消息' },
    { event: '订单更新', data: '订单 #12345 已发货' },
    { event: '系统通知', data: '系统将于今晚2点维护' },
    { event: '未读消息', data: '您有1条新私信' },
    { event: '订单更新', data: '订单 #67890 已完成' },
    { event: '系统通知', data: '新版本已发布，请刷新页面' },
  ];
  
  let index = 0;

  const timer = setInterval(() => {
    if (index >= events.length) {
      res.write(`event: complete\ndata: 所有消息推送完成\n\n`);
      clearInterval(timer);
      res.end();
      return;
    }
    
    const { event, data } = events[index];
    res.write(`event: ${event}\ndata: ${data}\n\n`);
    index++;
  }, 1500);
  
  req.on('close', () => {
    console.log('SSE 连接关闭: /api/sse/named');
    clearInterval(timer);
  });
});

// Header 携带 Token 的 SSE（对应 demo3 和 demo4）
app.get("/api/sse/auth", (req, res) => {
  // 支持多种方式获取 token
  const token = req.headers.token || req.headers.authorization?.replace('Bearer ', '');
  const cookieToken = req.cookies.token;
  
  const authToken = token || cookieToken;
  
  console.log('SSE Auth 连接:', { authToken: authToken?.substring(0, 20) });

  res.setHeader("Content-Type", "text/event-stream");
  res.setHeader("Cache-Control", "no-cache");
  res.setHeader("Connection", "keep-alive");

  if (!authToken) {
    console.log('SSE Auth 连接失败: 无 token');
    res.write(`event: error\ndata: 未提供有效的 token，请先登录\n\n`);
    return res.end();
  }

  // 发送连接成功事件
  res.write(`event: connected\ndata: 连接成功，token: ${authToken.substring(0, 20)}...\n\n`);
  
  let count = 0;

  const timer = setInterval(() => {
    count++;
    res.write(`data: 推送消息 ${count}/10\n\n`);

    if (count >= 10) {
      res.write(`event: complete\ndata: 所有消息推送完成\n\n`);
      clearInterval(timer);
      res.end();
    }
  }, 1000);
  
  req.on('close', () => {
    console.log('SSE Auth 连接关闭');
    clearInterval(timer);
  });
});

// 根路径测试
app.get("/", (req, res) => {
  res.json({ message: "SSE Server is running", status: "ok" });
});

// 错误处理中间件
app.use((err, req, res, next) => {
  console.error('服务器错误:', err);
  res.status(500).json({ error: '服务器内部错误' });
});

app.listen(PORT, () => {
  console.log(`\n SSE 服务运行在 http://localhost:${PORT}`);
  console.log(` 测试接口：`);
  console.log(`   - GET  http://localhost:${PORT}/`);
  console.log(`   - POST http://localhost:${PORT}/api/login`);
  console.log(`   - GET  http://localhost:${PORT}/api/sse`);
  console.log(`   - GET  http://localhost:${PORT}/api/sse/named`);
  console.log(`   - GET  http://localhost:${PORT}/api/sse/auth`);
  console.log(`\n前端可以运行在以下地址：`);
  allowedOrigins.forEach(origin => {
    console.log(`   - ${origin}`);
  });
  console.log('');
});