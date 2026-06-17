import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/',
    name: 'home',
    component: () => import('@/views/HomeView.vue')
  },
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
    meta: { guestOnly: true }
  },
  {
    path: '/register',
    redirect: '/'
  },
  {
    path: '/admin',
    redirect: '/admin/laundries'
  },
  {
    path: '/admin/laundries',
    name: 'admin-laundries',
    component: () => import('@/views/admin/AdminLaundry.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/admin/services',
    name: 'admin-services',
    component: () => import('@/views/admin/AdminService.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 })
})

// Navigation Guard
router.beforeEach((to) => {
  const auth = useAuthStore()

  // Halaman admin → harus login
  if (to.meta.requiresAuth && !auth.isLoggedIn) {
    return { name: 'login' }
  }

  // Halaman login/register → jika sudah login, redirect ke admin
  if (to.meta.guestOnly && auth.isLoggedIn) {
    return { name: 'admin-laundries' }
  }
})

export default router
