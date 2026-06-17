import axios from 'axios'
import { useAuthStore } from '@/stores/auth'

const api = axios.create({
  // Relative URL — Vite proxy will forward /api/* to http://localhost:3000
  // In production, set VITE_API_BASE_URL to your deployed backend URL
  baseURL: import.meta.env.VITE_API_BASE_URL || '',
  headers: { 'Content-Type': 'application/json' }
})

// Request interceptor: otomatis attach JWT token ke setiap request
api.interceptors.request.use((config) => {
  const auth = useAuthStore()
  if (auth.token) {
    config.headers.Authorization = `Bearer ${auth.token}`
  }
  return config
})

// Response interceptor: jika 401, logout dan redirect ke login
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      const auth = useAuthStore()
      auth.logout()
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export default api
