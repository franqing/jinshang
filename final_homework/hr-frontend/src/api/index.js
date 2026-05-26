import axios from 'axios'
import { ElMessage } from 'element-plus'
import router from '../router'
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
      router.replace('/login')
    }
    ElMessage.error(msg)
    return Promise.reject(err)
  }
)

export default http

export const authApi = {
  login: (data) => http.post('/auth/login', data),
  register: (data) => http.post('/auth/register', data),
  me: () => http.get('/auth/me')
}

export const jobApi = {
  myList: (params) => http.get('/hr/jobs', { params }),
  create: (data) => http.post('/hr/jobs', data),
  update: (id, data) => http.put(`/hr/jobs/${id}`, data),
  remove: (id) => http.delete(`/hr/jobs/${id}`),
  get: (id) => http.get(`/jobs/${id}`)
}

export const applicationApi = {
  list: (params) => http.get('/hr/applications', { params }),
  resumeDownload: (candidateId) => http.get(`/hr/candidates/${candidateId}/resume`)
}

export const chatApi = {
  history: (limit = 100) => http.get('/hr/chat/history', { params: { limit } }),
  send: (question) => http.post('/hr/chat', { question })
}
