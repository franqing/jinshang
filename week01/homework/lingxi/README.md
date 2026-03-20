## 灵犀风格 AI 对话助手

项目基本信息：
姓名：樊莞芹
学校：华中师范大学
学号：2023214528

##### 一、项目简介

本项目是一个仿 WPS 灵犀风格的 AI 对话助手，基于阿里云百炼大模型 API，实现真实 AI 对话，并支持流式输出、Markdown 渲染、主题切换等功能。

技术栈：HTML + CSS + JavaScript

##### 二、开发任务索引

已完成功能如下：

- 首页欢迎界面（渐变标题 + 快捷卡片）
- AI 对话功能（接入阿里云百炼）
- 流式响应（打字机效果）
- Markdown 渲染（代码高亮 + 表格）
- 深色 / 浅色主题切换（持久化）
- 图片上传（图文对话）
- 停止生成
- 清空对话
- 代码块复制
- 键盘快捷键（Enter / Shift+Enter）
- 本地 API Key 存储（LINGXI_API_KEY）
- 用户 / AI 头像支持（assets/1.png, 2.png）

##### 三、核心技术实现

1. 流式响应

通过 `fetch` + `ReadableStream` 解析 SSE 数据流，实现逐字输出效果。



2. Markdown 渲染

使用 `marked.js` 将 AI 返回内容转换为 HTML，并结合 `highlight.js` 实现代码高亮。



3. 多模型切换

根据是否上传图片自动选择模型：

- 文本对话：qwen-plus
- 图文对话：qwen-vl-plus



4. 主题切换

使用 CSS 变量 + localStorage 实现深浅色模式切换，并支持刷新保持状态。



##### 四、使用方法

1. 使用 Live Server 打开 index.html
2. 按 `Ctrl + ,` 打开设置面板
3. 输入阿里云百炼 API Key
4. 开始对话

