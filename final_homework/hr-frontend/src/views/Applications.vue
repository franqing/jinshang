<template>
  <div>
    <div class="action-bar">
      <el-select v-model="query.job_id" placeholder="筛选岗位" clearable style="width: 280px" @change="load">
        <el-option label="全部岗位" :value="0" />
        <el-option v-for="j in jobs" :key="j.id" :label="`#${j.id} ${j.title}`" :value="j.id" />
      </el-select>
      <el-button type="primary" @click="load">刷新</el-button>
    </div>

    <el-table :data="list" v-loading="loading" stripe class="card-shadow">
      <el-table-column prop="job_title" label="投递岗位" min-width="160" />
      <el-table-column prop="candidate_name" label="姓名" width="120" />
      <el-table-column prop="candidate_phone" label="联系电话" width="140" />
      <el-table-column prop="candidate_education" label="学历" width="100" />
      <el-table-column prop="candidate_school" label="毕业院校" width="160" />
      <el-table-column prop="candidate_skills" label="技能标签" min-width="220" />
      <el-table-column label="投递时间" width="170">
        <template #default="{ row }">{{ formatTs(row.applied_at) }}</template>
      </el-table-column>
      <el-table-column label="简历" width="120" fixed="right">
        <template #default="{ row }">
          <el-button size="small" :disabled="!row.resume_object_key" @click="downloadResume(row)">查看简历</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager">
      <el-pagination v-model:current-page="query.page" v-model:page-size="query.page_size"
        :total="total" layout="total, prev, pager, next" @current-change="load" />
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { applicationApi, jobApi } from '../api'

const list = ref([])
const total = ref(0)
const loading = ref(false)
const jobs = ref([])
const query = reactive({ page: 1, page_size: 10, job_id: 0 })

function formatTs(t) { return t ? new Date(t * 1000).toLocaleString() : '' }

async function loadJobs() {
  const res = await jobApi.myList({ page: 1, page_size: 100 })
  jobs.value = res.jobs || []
}

async function load() {
  loading.value = true
  try {
    const res = await applicationApi.list(query)
    list.value = res.applications || []
    total.value = Number(res.total || 0)
  } finally { loading.value = false }
}

async function downloadResume(row) {
  if (!row.resume_object_key) {
    ElMessage.warning('该候选人尚未上传简历')
    return
  }
  const res = await applicationApi.resumeDownload(row.candidate_id)
  if (res?.download_url) {
    window.open(res.download_url, '_blank')
  }
}

onMounted(async () => {
  await loadJobs()
  await load()
})
</script>

<style scoped>
.action-bar { display: flex; gap: 12px; margin-bottom: 16px; }
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
