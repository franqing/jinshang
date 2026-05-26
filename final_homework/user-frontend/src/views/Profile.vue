<template>
  <div class="profile">
    <el-row :gutter="20">
      <el-col :xs="24" :md="14">
        <div class="card-shadow box">
          <h2 class="page-title">个人资料</h2>
          <p class="muted">填写完整后才能投递岗位。</p>
          <el-form :model="form" label-width="100px" v-loading="loading">
            <el-form-item label="姓名" required>
              <el-input v-model="form.name" maxlength="32" show-word-limit />
            </el-form-item>
            <el-form-item label="联系电话" required>
              <el-input v-model="form.phone" maxlength="32" />
            </el-form-item>
            <el-form-item label="最高学历">
              <el-select v-model="form.education" style="width:100%">
                <el-option label="高中" value="高中" />
                <el-option label="大专" value="大专" />
                <el-option label="本科" value="本科" />
                <el-option label="硕士" value="硕士" />
                <el-option label="博士" value="博士" />
              </el-select>
            </el-form-item>
            <el-form-item label="毕业院校">
              <el-input v-model="form.school" />
            </el-form-item>
            <el-form-item label="核心技能">
              <el-input v-model="form.skills" placeholder="逗号分隔，如：Go, Vue, MySQL, Docker" />
            </el-form-item>
            <el-form-item label="工作经历">
              <el-input v-model="form.experience" type="textarea" :rows="5" placeholder="请简述项目/工作经历" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="saving" @click="save">保存资料</el-button>
            </el-form-item>
          </el-form>
        </div>
      </el-col>

      <el-col :xs="24" :md="10">
        <div class="card-shadow box">
          <h2 class="page-title">简历文件</h2>
          <p class="muted">支持 PDF / DOC / DOCX，直传至私有 OSS Bucket。</p>

          <el-upload
            drag
            :auto-upload="false"
            :show-file-list="false"
            :accept="'.pdf,.doc,.docx'"
            :on-change="handleSelect"
          >
            <el-icon class="el-icon--upload"><upload-filled /></el-icon>
            <div class="el-upload__text">将简历拖到此处，或<em>点击选择</em></div>
            <template #tip>
              <div class="el-upload__tip">仅支持 PDF/DOC/DOCX，最大 20 MB</div>
            </template>
          </el-upload>

          <div v-if="form.resume_url" class="resume-info">
            <el-tag type="success">已上传</el-tag>
            <span>{{ form.resume_filename }}</span>
            <el-button text type="primary" @click="preview">预览简历</el-button>
          </div>
          <div v-else class="resume-info">
            <el-tag type="info">未上传</el-tag>
            <span class="muted">投递前必须先上传一份合规简历</span>
          </div>
        </div>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { UploadFilled } from '@element-plus/icons-vue'
import axios from 'axios'
import { profileApi, resumeApi } from '../api'

const form = reactive({
  name: '', phone: '', education: '', school: '', experience: '', skills: '',
  resume_url: '', resume_filename: ''
})
const loading = ref(false)
const saving = ref(false)

async function load() {
  loading.value = true
  try {
    const p = await profileApi.get()
    Object.assign(form, p)
  } finally { loading.value = false }
}

async function save() {
  if (!form.name.trim() || !form.phone.trim()) {
    ElMessage.warning('请填写姓名和电话')
    return
  }
  saving.value = true
  try {
    await profileApi.update({
      name: form.name, phone: form.phone, education: form.education,
      school: form.school, experience: form.experience, skills: form.skills
    })
    ElMessage.success('已保存')
  } finally { saving.value = false }
}

async function handleSelect(file) {
  const f = file.raw
  if (!f) return
  if (f.size > 20 * 1024 * 1024) {
    ElMessage.error('简历大小不能超过 20MB')
    return
  }
  const lower = f.name.toLowerCase()
  if (!/\.(pdf|doc|docx)$/.test(lower)) {
    ElMessage.error('仅支持 PDF/DOC/DOCX')
    return
  }

  try {
    const meta = await resumeApi.getUploadURL({ filename: f.name, content_type: f.type })

    await axios.put(meta.upload_url, f, {
      headers: { 'Content-Type': f.type || 'application/octet-stream' }
    })

    await resumeApi.confirm({ object_key: meta.object_key, filename: f.name })
    ElMessage.success('简历上传成功')
    await load()
  } catch (e) {
    ElMessage.error('上传失败：' + (e.message || ''))
  }
}

async function preview() {
  const res = await resumeApi.download()
  if (res?.download_url) window.open(res.download_url, '_blank')
}

onMounted(load)
</script>

<style scoped>
.profile { padding-bottom: 32px; }
.box { background: #fff; border-radius: 14px; padding: 24px; margin-bottom: 18px; }
.resume-info {
  display: flex; align-items: center; gap: 10px;
  margin-top: 14px; font-size: 14px;
}
</style>
