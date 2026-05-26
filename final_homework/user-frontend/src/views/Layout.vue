<template>
  <div class="layout">
    <header class="topbar">
      <div class="inner">
        <div class="brand" @click="$router.push('/')">
          <el-icon size="22"><Suitcase /></el-icon>
          <span>智聘 · 求职平台</span>
        </div>
        <nav class="menu">
          <router-link to="/jobs" class="nav-item">岗位浏览</router-link>
          <router-link v-if="auth.isLogin" to="/profile" class="nav-item">我的资料</router-link>
          <router-link v-if="auth.isLogin" to="/applications" class="nav-item">我的投递</router-link>
        </nav>
        <div class="right">
          <template v-if="auth.isLogin">
            <el-tag effect="dark" round>{{ auth.user.username }}</el-tag>
            <el-button text @click="logout">退出</el-button>
          </template>
          <template v-else>
            <el-button type="primary" plain @click="$router.push('/login')">登录 / 注册</el-button>
          </template>
        </div>
      </div>
    </header>
    <main class="main">
      <router-view v-slot="{ Component }">
        <component :is="Component" />
      </router-view>
    </main>
    <footer class="footer muted">© 2026 智聘 · 求职者端 · 游客可浏览岗位，登录后可投递</footer>
  </div>
</template>

<script setup>
import { useAuthStore } from '../store/auth'
import { useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'

const auth = useAuthStore()
const router = useRouter()

async function logout() {
  await ElMessageBox.confirm('确认退出登录？', '提示', { type: 'warning' })
  auth.logout()
  router.replace('/jobs')
}
</script>

<style scoped>
.layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}
.topbar {
  background: #fff;
  box-shadow: 0 2px 12px rgba(15,23,42,0.05);
  position: sticky; top: 0; z-index: 10;
}
.topbar .inner {
  max-width: 1200px;
  margin: 0 auto;
  display: flex; align-items: center;
  height: 64px;
  padding: 0 24px;
  gap: 28px;
}
.brand {
  display: flex; align-items: center; gap: 8px;
  font-size: 18px; font-weight: 700;
  color: #4f46e5; cursor: pointer;
}
.menu { display: flex; gap: 22px; }
.nav-item {
  text-decoration: none;
  color: #475569;
  font-size: 14px;
}
.nav-item.router-link-active {
  color: #4f46e5;
  font-weight: 600;
}
.right { margin-left: auto; display: flex; align-items: center; gap: 12px; }
.main { max-width: 1200px; width: 100%; margin: 0 auto; padding: 28px 24px; flex: 1; }
.footer { text-align: center; padding: 24px 0; font-size: 13px; }
</style>
