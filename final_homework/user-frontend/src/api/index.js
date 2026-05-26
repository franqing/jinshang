import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '../store/auth'

const http = axios.create({
  baseURL: '/api',
  timeout: 60000
})

http.interceptors.request.use((cfg) => {
  const auth = useAuthStore()
  if (auth.token) cfg.headers.Authorization = `Bearer ${auth.token}`
  return cfg
})

http.interceptors.response.use(
  (res) => {
    const body = res.data
    if (body && body.code === 0) return body.data
    ElMessage.error(body?.msg || '请求失败')
    return Promise.reject(new Error(body?.msg || 'request failed'))
  },
  (err) => {
    const status = err?.response?.status
    const msg = err?.response?.data?.msg || err.message || '网络错误'
    if (status === 401) {
      const auth = useAuthStore()
      auth.logout()
    }
    ElMessage.error(msg)
    return Promise.reject(err)
  }
)

export default http

export const authApi = {
  login: (data) => http.post('/auth/login', data),
  register: (data) => http.post('/auth/register', data)
}

export const jobApi = {
  list: (params) => http.get('/jobs', { params }),
  get: (id) => http.get(`/jobs/${id}`)
}

export const profileApi = {
  get: () => http.get('/candidate/profile'),
  update: (data) => http.put('/candidate/profile', data)
}

export const resumeApi = {
  getUploadURL: (data) => http.post('/candidate/resume/upload-url', data),
  confirm: (data) => http.post('/candidate/resume/confirm', data),
  download: () => http.get('/candidate/resume/download')
}

export const applicationApi = {
  apply: (jobId) => http.post('/candidate/applications', { job_id: jobId }),
  mine: () => http.get('/candidate/applications')
}
