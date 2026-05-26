<template>
  <div class="login-page gradient-bg">
    <div class="login-card">
      <h2 class="brand">智聘 · HR 管理端</h2>
      <p class="muted">仅限招聘官（HR）账号登录</p>

      <el-tabs v-model="tab" class="login-tabs">
        <el-tab-pane label="登录" name="login">
          <el-form :model="form" @submit.prevent>
            <el-form-item>
              <el-input v-model="form.username" placeholder="用户名" size="large" :prefix-icon="UserFilled" />
            </el-form-item>
            <el-form-item>
              <el-input v-model="form.password" type="password" show-password
                placeholder="密码" size="large" :prefix-icon="Lock" />
            </el-form-item>
            <el-button type="primary" size="large" :loading="loading" @click="submitLogin" class="w100">登 录</el-button>
          </el-form>
        </el-tab-pane>
        <el-tab-pane label="注册 HR 账号" name="register">
          <el-form :model="form" @submit.prevent>
            <el-form-item>
              <el-input v-model="form.username" placeholder="3-32 位字母/数字/下划线" size="large" :prefix-icon="UserFilled" />
            </el-form-item>
            <el-form-item>
              <el-input v-model="form.password" type="password" show-password
                placeholder="6-64 位密码" size="large" :prefix-icon="Lock" />
            </el-form-item>
            <el-button type="primary" size="large" :loading="loading" @click="submitRegister" class="w100">注 册</el-button>
          </el-form>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { UserFilled, Lock } from '@element-plus/icons-vue'
import { authApi } from '../api'
import { useAuthStore } from '../store/auth'
import { useRouter } from 'vue-router'

const tab = ref('login')
const form = reactive({ username: '', password: '' })
const loading = ref(false)
const router = useRouter()
const auth = useAuthStore()

async function submitLogin() {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const res = await authApi.login({ username: form.username, password: form.password })
    if (res.user.role !== 'hr') {
      ElMessage.error('该账号不是 HR，请使用候选人端登录')
      return
    }
    auth.setAuth(res.token, res.user)
    ElMessage.success('登录成功')
    router.replace('/jobs')
  } finally {
    loading.value = false
  }
}

async function submitRegister() {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const res = await authApi.register({ username: form.username, password: form.password, role: 'hr' })
    auth.setAuth(res.token, res.user)
    ElMessage.success('注册成功，已自动登录')
    router.replace('/jobs')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}
.login-card {
  background: #fff;
  padding: 36px 40px;
  width: 420px;
  border-radius: 14px;
  box-shadow: 0 12px 40px rgba(99, 102, 241, 0.18);
}
.brand {
  margin: 0 0 6px;
  color: #4f46e5;
  font-weight: 700;
}
.w100 { width: 100%; }
.login-tabs { margin-top: 14px; }
</style>
