<template>
  <div class="login-wrap">
    <div class="card card-shadow">
      <h2 class="title">求职者账号</h2>
      <p class="muted">登录后即可投递岗位、上传简历</p>

      <el-tabs v-model="tab" class="tabs">
        <el-tab-pane label="登录" name="login">
          <el-form :model="form" @submit.prevent>
            <el-form-item><el-input v-model="form.username" placeholder="用户名" size="large" :prefix-icon="User" /></el-form-item>
            <el-form-item><el-input v-model="form.password" type="password" show-password placeholder="密码" size="large" :prefix-icon="Lock" /></el-form-item>
            <el-button type="primary" size="large" :loading="loading" class="w100" @click="submitLogin">登 录</el-button>
          </el-form>
        </el-tab-pane>
        <el-tab-pane label="注册求职者" name="register">
          <el-form :model="form" @submit.prevent>
            <el-form-item><el-input v-model="form.username" placeholder="3-32 位字母/数字/下划线" size="large" :prefix-icon="User" /></el-form-item>
            <el-form-item><el-input v-model="form.password" type="password" show-password placeholder="6-64 位密码" size="large" :prefix-icon="Lock" /></el-form-item>
            <el-button type="success" size="large" :loading="loading" class="w100" @click="submitRegister">注册并登录</el-button>
          </el-form>
        </el-tab-pane>
      </el-tabs>
      <p class="muted tips">注意：HR 账号请前往 HR 管理端，求职者与 HR 不互通。</p>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import { useRouter, useRoute } from 'vue-router'
import { authApi } from '../api'
import { useAuthStore } from '../store/auth'

const tab = ref('login')
const form = reactive({ username: '', password: '' })
const loading = ref(false)
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

async function submitLogin() {
  loading.value = true
  try {
    const res = await authApi.login(form)
    if (res.user.role !== 'candidate') {
      ElMessage.error('该账号不是求职者，请前往 HR 管理端登录')
      return
    }
    auth.setAuth(res.token, res.user)
    ElMessage.success('登录成功')
    router.replace(route.query.redirect || '/jobs')
  } finally { loading.value = false }
}

async function submitRegister() {
  loading.value = true
  try {
    const res = await authApi.register({ ...form, role: 'candidate' })
    auth.setAuth(res.token, res.user)
    ElMessage.success('注册成功')
    router.replace('/profile')
  } finally { loading.value = false }
}
</script>

<style scoped>
.login-wrap {
  display: flex; align-items: center; justify-content: center;
  min-height: calc(100vh - 200px);
}
.card { width: 420px; padding: 32px 36px; background: #fff; }
.title { color: #4f46e5; margin: 0 0 6px; font-weight: 700; }
.w100 { width: 100%; }
.tips { margin-top: 20px; }
</style>
