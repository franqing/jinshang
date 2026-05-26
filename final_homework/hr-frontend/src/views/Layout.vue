<template>
  <el-container class="layout">
    <el-aside width="220px" class="aside">
      <div class="brand">智聘 HR</div>
      <el-menu :default-active="active" router class="menu" background-color="transparent" text-color="#cbd5e1" active-text-color="#fff">
        <el-menu-item index="/jobs">
          <el-icon><Briefcase /></el-icon>
          <span>岗位管理</span>
        </el-menu-item>
        <el-menu-item index="/applications">
          <el-icon><DocumentChecked /></el-icon>
          <span>候选人台账</span>
        </el-menu-item>
        <el-menu-item index="/chat">
          <el-icon><ChatDotRound /></el-icon>
          <span>AI 智能问答</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <div class="title">{{ $route.meta.title || '智聘 HR' }}</div>
        <el-dropdown @command="onCmd">
          <span class="user-trig">
            <el-icon><UserFilled /></el-icon>
            <span class="uname">{{ auth.user?.username }}</span>
            <el-tag size="small" type="primary" effect="dark">HR</el-tag>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-header>
      <el-main>
        <router-view v-slot="{ Component }">
          <component :is="Component" />
        </router-view>
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../store/auth'
import { ElMessageBox } from 'element-plus'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const active = computed(() => route.path)

async function onCmd(cmd) {
  if (cmd === 'logout') {
    await ElMessageBox.confirm('确认退出登录？', '提示', { type: 'warning' })
    auth.logout()
    router.replace('/login')
  }
}
</script>

<style scoped>
.layout { height: 100vh; }
.aside {
  background: linear-gradient(180deg, #1e1b4b 0%, #312e81 100%);
  color: #cbd5e1;
  padding-top: 18px;
}
.brand {
  color: #fff;
  font-size: 20px;
  font-weight: 700;
  margin: 0 22px 24px;
  letter-spacing: 1px;
}
.menu { border-right: none; }
.menu :deep(.el-menu-item.is-active) {
  background: rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  margin: 0 12px;
}
.menu :deep(.el-menu-item) { margin: 4px 12px; border-radius: 8px; }
.header {
  background: #fff;
  display: flex;
  align-items: center;
  justify-content: space-between;
  box-shadow: 0 2px 8px rgba(15,23,42,0.04);
}
.title { font-size: 18px; font-weight: 600; }
.user-trig {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  font-size: 14px;
}
.uname { color: #1f2937; font-weight: 500; }
</style>
