<template>
  <div>
    <div class="hero card-shadow">
      <div>
        <h1>找到属于你的下一个机会</h1>
        <p>所有岗位无需登录即可浏览，登录后可一键投递。</p>
      </div>
      <el-input v-model="query.keyword" placeholder="搜索岗位、技能、城市..." size="large"
        clearable class="search" @keydown.enter="load">
        <template #append>
          <el-button :icon="Search" @click="load">搜索</el-button>
        </template>
      </el-input>
    </div>

    <div class="grid">
      <div v-for="job in list" :key="job.id" class="job-card card-shadow" @click="$router.push(`/jobs/${job.id}`)">
        <div class="job-top">
          <h3>{{ job.title }}</h3>
          <el-tag type="warning" size="small">{{ job.salary || '面议' }}</el-tag>
        </div>
        <div class="job-meta">
          <span><el-icon><LocationFilled /></el-icon> {{ job.location || '不限' }}</span>
          <span><el-icon><Office /></el-icon> HR @{{ job.hr_username }}</span>
        </div>
        <p class="job-desc">{{ truncate(job.description) }}</p>
        <div class="job-foot">
          <span class="muted">已收 {{ job.application_count }} 份投递</span>
          <el-button type="primary" plain size="small">查看详情</el-button>
        </div>
      </div>
      <el-empty v-if="!loading && list.length === 0" description="暂无在招岗位" />
    </div>

    <div class="pager">
      <el-pagination v-model:current-page="query.page" v-model:page-size="query.page_size"
        :total="total" layout="prev, pager, next, total" @current-change="load" />
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { Search, LocationFilled, Office } from '@element-plus/icons-vue'
import { jobApi } from '../api'

const list = ref([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 9, keyword: '' })

function truncate(s) {
  if (!s) return '岗位描述待补充...'
  return s.length > 80 ? s.slice(0, 80) + '...' : s
}

async function load() {
  loading.value = true
  try {
    const res = await jobApi.list(query)
    list.value = res.jobs || []
    total.value = Number(res.total || 0)
  } finally { loading.value = false }
}

onMounted(load)
</script>

<style scoped>
.hero {
  background: linear-gradient(135deg, #0ea5e9 0%, #6366f1 100%);
  color: #fff;
  padding: 36px 40px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 32px;
  margin-bottom: 28px;
}
.hero h1 { margin: 0; font-size: 26px; font-weight: 700; }
.hero p { margin: 6px 0 0; opacity: 0.85; }
.search { width: 440px; max-width: 50%; }
.search :deep(.el-input__wrapper) { background: rgba(255,255,255,0.95); }

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(330px, 1fr));
  gap: 18px;
}
.job-card {
  background: #fff;
  border-radius: 14px;
  padding: 20px;
  cursor: pointer;
  transition: transform .18s, box-shadow .18s;
  display: flex; flex-direction: column;
}
.job-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 16px 32px rgba(99,102,241,0.15);
}
.job-top { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
.job-top h3 { margin: 0; font-size: 17px; color: #111827; }
.job-meta { display: flex; gap: 18px; color: #6b7280; font-size: 13px; margin-top: 10px; }
.job-meta span { display: inline-flex; align-items: center; gap: 4px; }
.job-desc { color: #4b5563; font-size: 14px; line-height: 1.6; margin: 14px 0; min-height: 60px; }
.job-foot { display: flex; justify-content: space-between; align-items: center; margin-top: auto; }

.pager { display: flex; justify-content: center; margin-top: 28px; }
</style>
