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
  metrics: () => {
    const token = localStorage.getItem('token')
    return new WebSocket(`ws://${window.location.host}/api/v1/system/metrics?token=${token}`)
  }
}

export const deployApi = {
  deployJar: (formData) => api.post('/deploy/jar', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }),
  deployStatic: (formData) => api.post('/deploy/static', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }),
  deployBinary: (formData) => api.post('/deploy/binary', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }),
  deployDocker: (formData) => api.post('/deploy/docker', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }),
  deployScript: (formData) => api.post('/deploy/script', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  }),
  rollback: (id) => api.post(`/deploy/rollback/${id}`),
  history: () => api.get('/deploy/history'),
  historyLogs: (id) => api.get(`/deploy/history/${id}/logs`),
  streamLogs: (taskId) => new WebSocket(`ws://${window.location.host}/api/v1/logs/stream/${taskId}`)
}

export const deployConfigApi = {
  list: () => api.get('/deploy/configs'),
  get: (id) => api.get(`/deploy/configs/${id}`),
  create: (data) => api.post('/deploy/configs', data),
  update: (id, data) => api.put(`/deploy/configs/${id}`, data),
  delete: (id) => api.delete(`/deploy/configs/${id}`),
  execute: (id) => api.post(`/deploy/configs/${id}/execute`),
  toDSL: (id) => api.post(`/deploy/configs/${id}/to-dsl`),
  fromDSL: (dslContent) => api.post('/deploy/configs/from-dsl', { dsl_content: dslContent })
}

export default api
