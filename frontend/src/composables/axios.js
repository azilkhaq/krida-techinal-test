import axios from 'axios'
import router from '../router'

const api = axios.create({
  baseURL: '/api',
  headers: { 'Content-Type': 'application/json' }
})

api.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  response => response,
  error => {
    if (error.response) {
      switch (error.response.status) {
        case 401:
          localStorage.removeItem('token')
          router.push('/login')
          break
        case 403:
          alert('Akses ditolak')
          break
        case 500:
          alert('Terjadi kesalahan pada server')
          break
      }
    }
    return Promise.reject(error)
  }
)

export default api
