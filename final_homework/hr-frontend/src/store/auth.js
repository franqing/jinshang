import { defineStore } from 'pinia'

const KEY = 'hr_auth'

export const useAuthStore = defineStore('auth', {
  state: () => {
    const raw = localStorage.getItem(KEY)
    if (raw) {
      try {
        return JSON.parse(raw)
      } catch (_) {}
    }
    return { token: '', user: null }
  },
  getters: {
    isLogin: (s) => !!s.token,
    isHR: (s) => s.user?.role === 'hr'
  },
  actions: {
    setAuth(token, user) {
      this.token = token
      this.user = user
      localStorage.setItem(KEY, JSON.stringify({ token, user }))
    },
    logout() {
      this.token = ''
      this.user = null
      localStorage.removeItem(KEY)
    }
  }
})
