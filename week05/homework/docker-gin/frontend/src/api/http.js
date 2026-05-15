import axios from 'axios'

const TOKEN_KEY = 'wb_token'

export function getToken() {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(t) {
  localStorage.setItem(TOKEN_KEY, t)
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY)
}

const http = axios.create({
  baseURL: '',
  timeout: 120000,
})

http.interceptors.request.use((config) => {
  const t = getToken()
  if (t) {
    config.headers.Authorization = `Bearer ${t}`
  }
  return config
})

http.interceptors.response.use(
  (res) => res,
  (err) => {
    const payload = err.response?.data
    if (payload && typeof payload.message === 'string') {
      const e = new Error(payload.message)
      e.code = payload.code
      return Promise.reject(e)
    }
    return Promise.reject(err)
  }
)

export async function unwrap(promise) {
  const { data } = await promise
  if (data.code !== 0) {
    const err = new Error(data.message || '请求失败')
    err.code = data.code
    throw err
  }
  return data.data
}

export default http
