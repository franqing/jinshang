import { NavLink, Route, Routes } from 'react-router-dom'
import { TodoApp } from './TodoApp'
import './App.css'

function AboutPage() {
  return (
    <section className="about-panel">
      <h2>关于本页</h2>
      <p>
        本页面用于演示单页应用 history 路由：直接访问或刷新{' '}
        <code>/about</code> 时，需要 Nginx 将请求回退到 <code>index.html</code>
        ，由前端路由接管。
      </p>
      <p>
        构建阶段使用 Node 镜像编译静态资源；运行阶段使用 Nginx 官方镜像，仅拷贝{' '}
        <code>dist</code> 与自定义配置，以减小最终镜像体积。
      </p>
    </section>
  )
}

export default function App() {
  return (
    <div className="app-shell">
      <header className="top-nav">
        <span className="brand">To Do List</span>
        <nav className="nav-links" aria-label="主导航">
          <NavLink to="/" end className={({ isActive }) => (isActive ? 'active' : '')}>
            待办
          </NavLink>
          <NavLink to="/about" className={({ isActive }) => (isActive ? 'active' : '')}>
            关于（测试路由）
          </NavLink>
        </nav>
      </header>
      <main className="main-area">
        <Routes>
          <Route path="/" element={<TodoApp />} />
          <Route path="/about" element={<AboutPage />} />
        </Routes>
      </main>
    </div>
  )
}
