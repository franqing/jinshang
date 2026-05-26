import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../store/auth'

const routes = [
  { path: '/login', name: 'login', component: () => import('../views/Login.vue') },
  {
    path: '/',
    component: () => import('../views/Layout.vue'),
    redirect: '/jobs',
    children: [
      { path: 'jobs', name: 'jobs', component: () => import('../views/Jobs.vue'), meta: { title: '岗位管理' } },
      { path: 'applications', name: 'applications', component: () => import('../views/Applications.vue'), meta: { title: '候选人台账' } },
      { path: 'chat', name: 'chat', component: () => import('../views/Chat.vue'), meta: { title: 'AI 智能问答' } }
    ]
  },
  { path: '/:pathMatch(.*)*', redirect: '/' }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  if (to.path === '/login') return true
  if (!auth.isLogin) return { path: '/login' }
  if (!auth.isHR) {
    auth.logout()
    return { path: '/login' }
  }
  return true
})

export default router
