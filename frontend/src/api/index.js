import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 30000
})

export const streamAPI = {
  list: () => api.get('/streams').then(r => r.data.data),
  create: (data) => api.post('/streams', data).then(r => r.data.data),
  get: (id) => api.get(`/streams/${id}`).then(r => r.data.data),
  remove: (id) => api.delete(`/streams/${id}`),
  start: (id) => api.post(`/streams/${id}/start`).then(r => r.data.data),
  stop: (id) => api.post(`/streams/${id}/stop`).then(r => r.data.data),
  metrics: (id) => api.get(`/streams/${id}/metrics`).then(r => r.data.data),
  metricsHistory: (id, limit = 300) => api.get(`/streams/${id}/metrics/history?limit=${limit}`).then(r => r.data.data)
}

export const watermarkAPI = {
  list: () => api.get('/watermarks').then(r => r.data.data),
  upload: (file) => {
    const formData = new FormData()
    formData.append('file', file)
    return api.post('/watermarks/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    }).then(r => r.data.data)
  },
  remove: (id) => api.delete(`/watermarks/${id}`)
}

export const historyAPI = {
  today: () => api.get('/history/today').then(r => r.data.data),
  byDate: (date) => api.get(`/history?date=${date}`).then(r => r.data.data)
}

export default api
