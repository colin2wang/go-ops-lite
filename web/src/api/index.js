import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 30000
})

api.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  response => response.data,
  error => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export const authApi = {
  login: (password) => api.post('/auth/login', { password })
}

export const systemApi = {
  check: () => api.get('/system/check'),
  metrics: () => new WebSocket(`ws://${window.location.host}/api/v1/system/metrics`)
}

export const deployApi = {
  deployJar: (formData) => api.post('/deploy/jar', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }),
  deployStatic: (formData) => api.post('/deploy/static', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }),
  rollback: (id) => api.post(`/deploy/rollback/${id}`),
  history: () => api.get('/deploy/history'),
  streamLogs: (taskId) => new WebSocket(`ws://${window.location.host}/api/v1/logs/stream/${taskId}`)
}

export const dslApi = {
  list: () => api.get('/dsl/list'),
  save: (data) => api.post('/dsl/save', data),
  execute: (id) => api.post(`/dsl/execute/${id}`)
}

export default api
