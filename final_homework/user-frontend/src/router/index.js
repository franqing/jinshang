import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../store/auth'

const routes = [
  {
    path: '/',
    component: () => import('../views/Layout.vue'),
    redirect: '/jobs',
    children: [
      { path: 'jobs', name: 'jobs', component: () => import('../views/Jobs.vue'), meta: { title: '岗位浏览' } },
      { path: 'jobs/:id', name: 'jobDetail', component: () => import('../views/JobDetail.vue'), meta: { title: '岗位详情' } },
      { path: 'login', name: 'login', component: () => import('../views/Login.vue'), meta: { title: '登录 / 注册' } },
      { path: 'profile', name: 'profile', component: () => import('../views/Profile.vue'), meta: { title: '我的资料', requiresAuth: true } },
      { path: 'applications', name: 'myApplications', component: () => import('../views/MyApplications.vue'), meta: { title: '我的投递', requiresAuth: true } }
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
  if (to.meta.requiresAuth && !auth.isLogin) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (auth.isLogin && auth.user?.role !== 'candidate') {
    auth.logout()
  }
  return true
})

export default router
