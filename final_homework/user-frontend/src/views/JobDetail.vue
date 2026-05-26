<template>
  <div v-loading="loading">
    <div v-if="job" class="detail card-shadow">
      <div class="head">
        <div>
          <h1>{{ job.title }}</h1>
          <div class="meta">
            <el-tag type="warning">{{ job.salary || '面议' }}</el-tag>
            <span><el-icon><LocationFilled /></el-icon> {{ job.location || '不限' }}</span>
            <span><el-icon><Office /></el-icon> HR @{{ job.hr_username }}</span>
            <span class="muted">已收 {{ job.application_count }} 份投递</span>
          </div>
        </div>
        <div>
          <el-button v-if="auth.isLogin" type="primary" size="large" :loading="applying" @click="apply">
            一键投递
          </el-button>
          <el-button v-else type="primary" size="large" @click="$router.push({ path: '/login', query: { redirect: $route.fullPath } })">
            登录后投递
          </el-button>
        </div>
      </div>

      <el-divider />

      <section>
        <h3>岗位描述</h3>
        <p class="content">{{ job.description || '暂未填写' }}</p>
      </section>
      <section>
        <h3>岗位要求</h3>
        <p class="content">{{ job.requirements || '暂未填写' }}</p>
      </section>
    </div>
    <el-empty v-else-if="!loading" description="未找到该岗位" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { LocationFilled, Office } from '@element-plus/icons-vue'
import { jobApi, applicationApi } from '../api'
import { useAuthStore } from '../store/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const job = ref(null)
const loading = ref(false)
const applying = ref(false)

async function load() {
  loading.value = true
  try {
    job.value = await jobApi.get(route.params.id)
  } finally { loading.value = false }
}

async function apply() {
  applying.value = true
  try {
    await applicationApi.apply(Number(route.params.id))
    ElMessage.success('投递成功，HR 将尽快查看')
    await load()
  } catch (e) {
    // 拦截前置校验失败：引导补全资料
    if ((e?.response?.status === 409 || e?.response?.status === 412) && /资料|简历|电话|姓名/.test(e?.response?.data?.msg || '')) {
      await ElMessageBox.confirm(`${e.response.data.msg}\n是否前往完善个人资料？`, '需要先完善资料', {
        confirmButtonText: '去完善',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => router.push('/profile')).catch(() => {})
    }
  } finally { applying.value = false }
}

onMounted(load)
</script>

<style scoped>
.detail {
  background: #fff;
  border-radius: 14px;
  padding: 28px 32px;
}
.head { display: flex; justify-content: space-between; align-items: flex-start; gap: 20px; }
.head h1 { margin: 0; }
.meta {
  display: flex; flex-wrap: wrap; gap: 16px; align-items: center;
  color: #6b7280; font-size: 14px; margin-top: 10px;
}
.meta span { display: inline-flex; align-items: center; gap: 4px; }
section { margin-top: 18px; }
section h3 { color: #4f46e5; margin: 0 0 8px; }
.content { color: #374151; line-height: 1.8; white-space: pre-wrap; }
</style>
