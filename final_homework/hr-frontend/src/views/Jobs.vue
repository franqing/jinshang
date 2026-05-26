<template>
  <div>
    <div class="action-bar">
      <el-input v-model="query.keyword" placeholder="搜索岗位标题/描述" clearable
        style="width: 280px" @keydown.enter="load" />
      <el-button type="primary" @click="load">搜索</el-button>
      <el-button type="success" :icon="Plus" @click="openCreate">新增岗位</el-button>
    </div>

    <el-table :data="list" v-loading="loading" stripe class="card-shadow">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="title" label="岗位标题" min-width="180" />
      <el-table-column prop="salary" label="薪资" width="140" />
      <el-table-column prop="location" label="工作地" width="120" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag v-if="row.status === 'active'" type="success">在招</el-tag>
          <el-tag v-else type="info">已下架</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="application_count" label="投递人数" width="100" />
      <el-table-column label="创建时间" width="170">
        <template #default="{ row }">{{ formatTs(row.created_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="240" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="openEdit(row)">编辑</el-button>
          <el-button v-if="row.status === 'active'" size="small" type="warning" @click="offline(row)">下架</el-button>
          <el-button v-else size="small" type="success" @click="setStatus(row, 'active')">恢复</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager">
      <el-pagination v-model:current-page="query.page" v-model:page-size="query.page_size"
        :total="total" layout="total, prev, pager, next" @current-change="load" />
    </div>

    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑岗位' : '新增岗位'" width="640px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="标题"><el-input v-model="form.title" maxlength="128" show-word-limit /></el-form-item>
        <el-form-item label="薪资"><el-input v-model="form.salary" placeholder="如 15-25k·14薪" /></el-form-item>
        <el-form-item label="城市"><el-input v-model="form.location" placeholder="如 杭州" /></el-form-item>
        <el-form-item label="岗位描述"><el-input v-model="form.description" type="textarea" :rows="4" /></el-form-item>
        <el-form-item label="岗位要求"><el-input v-model="form.requirements" type="textarea" :rows="4" /></el-form-item>
        <el-form-item v-if="form.id" label="状态">
          <el-select v-model="form.status">
            <el-option value="active" label="在招" />
            <el-option value="offline" label="已下架" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { jobApi } from '../api'

const list = ref([])
const total = ref(0)
const loading = ref(false)
const dialogVisible = ref(false)
const saving = ref(false)

const query = reactive({ page: 1, page_size: 10, keyword: '' })
const form = reactive({ id: 0, title: '', description: '', requirements: '', salary: '', location: '', status: 'active' })

function formatTs(t) { return t ? new Date(t * 1000).toLocaleString() : '' }

async function load() {
  loading.value = true
  try {
    const res = await jobApi.myList(query)
    list.value = res.jobs || []
    total.value = Number(res.total || 0)
  } finally { loading.value = false }
}

function openCreate() {
  Object.assign(form, { id: 0, title: '', description: '', requirements: '', salary: '', location: '', status: 'active' })
  dialogVisible.value = true
}

function openEdit(row) {
  Object.assign(form, { ...row })
  dialogVisible.value = true
}

async function save() {
  if (!form.title.trim()) {
    ElMessage.warning('请填写标题')
    return
  }
  saving.value = true
  try {
    if (form.id) await jobApi.update(form.id, form)
    else await jobApi.create(form)
    ElMessage.success('已保存')
    dialogVisible.value = false
    load()
  } finally { saving.value = false }
}

async function offline(row) {
  await ElMessageBox.confirm(`确认下架《${row.title}》？`, '提示', { type: 'warning' })
  await jobApi.remove(row.id)
  ElMessage.success('已下架')
  load()
}

async function setStatus(row, status) {
  await jobApi.update(row.id, { ...row, status })
  load()
}

onMounted(load)
</script>

<style scoped>
.action-bar { display: flex; gap: 12px; margin-bottom: 16px; }
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
