<template>
  <div>
    <h2 class="page-title">我的投递记录</h2>
    <el-table :data="list" v-loading="loading" class="card-shadow" stripe>
      <el-table-column prop="job_title" label="投递岗位" min-width="220" />
      <el-table-column label="投递时间" width="200">
        <template #default="{ row }">{{ formatTs(row.applied_at) }}</template>
      </el-table-column>
      <el-table-column label="状态" width="120">
        <template #default><el-tag type="success">已投递</el-tag></template>
      </el-table-column>
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button size="small" type="primary" link @click="$router.push(`/jobs/${row.job_id}`)">查看岗位</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-empty v-if="!loading && list.length === 0" description="你还没有投递过岗位" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { applicationApi } from '../api'

const list = ref([])
const loading = ref(false)

function formatTs(t) { return t ? new Date(t * 1000).toLocaleString() : '' }

async function load() {
  loading.value = true
  try {
    const res = await applicationApi.mine()
    list.value = res.applications || []
  } finally { loading.value = false }
}

onMounted(load)
</script>
