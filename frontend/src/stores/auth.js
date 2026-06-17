import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '@/api/axios'

export const useAuthStore = defineStore('auth', () => {
  // State
  const token = ref(localStorage.getItem('arrow_token') || null)
  const user  = ref(JSON.parse(localStorage.getItem('arrow_user') || 'null'))

  // Getters
  const isLoggedIn = computed(() => !!token.value)
  const isAdmin    = computed(() => user.value?.role === 'admin')

  // Actions
  async function login(email, password) {
    const res = await api.post('/api/auth/login', { email, password })
    token.value = res.data.token
    user.value  = res.data.user
    localStorage.setItem('arrow_token', token.value)
    localStorage.setItem('arrow_user',  JSON.stringify(user.value))
    return res.data
  }

  async function register(email, password, role = 'admin') {
    const res = await api.post('/api/auth/register', { email, password, role })
    return res.data
  }

  function logout() {
    token.value = null
    user.value  = null
    localStorage.removeItem('arrow_token')
    localStorage.removeItem('arrow_user')
  }

  return { token, user, isLoggedIn, isAdmin, login, register, logout }
})
