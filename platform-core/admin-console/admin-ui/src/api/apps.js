import request from '@/utils/request'

export const appsApi = {
  list: () => request.get('/v1/apps'),
  manageList: () => request.get('/v1/system/apps'),
  create: (data) => request.post('/v1/system/apps', data),
  update: (id, data) => request.put(`/v1/system/apps/${id}`, data),
  delete: (id) => request.delete(`/v1/system/apps/${id}`),
}

// 通用：当前 App 的注册用户（auth-center users 表，按 X-App-Id 过滤）
export const appUserApi = {
  list: (params) => request.get('/v1/app/users', { params }),
}

export const incenseApi = {
  dashboard: () => request.get('/v1/incense/dashboard'),
  types: () => request.get('/v1/incense/types'),
  updateType: (id, data) => request.put(`/v1/incense/types/${id}`, data),
  wishes: (params) => request.get('/v1/incense/wishes', { params }),
  sessions: (params) => request.get('/v1/incense/sessions', { params }),
}

export const healthApi = {
  dashboard: () => request.get('/v1/health/dashboard'),
  metrics: () => request.get('/v1/health/metrics'),
  createMetric: (data) => request.post('/v1/health/metrics', data),
  updateMetric: (id, data) => request.put(`/v1/health/metrics/${id}`, data),
  deleteMetric: (id) => request.delete(`/v1/health/metrics/${id}`),
  scans: (params) => request.get('/v1/health/scans', { params }),
}

export const spinApi = {
  dashboard: () => request.get('/v1/spin/dashboard'),
  wheels: () => request.get('/v1/spin/wheels'),
  updateWheel: (id, data) => request.put(`/v1/spin/wheels/${id}`, data),
  records: (params) => request.get('/v1/spin/records', { params }),
}

export const zodiacApi = {
  dashboard: () => request.get('/v1/zodiac/dashboard'),
  signs: () => request.get('/v1/zodiac/signs'),
  updateSign: (id, data) => request.put(`/v1/zodiac/signs/${id}`, data),
  quizzes: () => request.get('/v1/zodiac/quizzes'),
  updateQuiz: (id, data) => request.put(`/v1/zodiac/quizzes/${id}`, data),
  records: (params) => request.get('/v1/zodiac/records', { params }),
}

export const gibberishApi = {
  dashboard: () => request.get('/v1/gibberish/dashboard'),
  categories: () => request.get('/v1/gibberish/categories'),
  updateCategory: (id, data) => request.put(`/v1/gibberish/categories/${id}`, data),
  templates: (params) => request.get('/v1/gibberish/templates', { params }),
  createTemplate: (data) => request.post('/v1/gibberish/templates', data),
  updateTemplate: (id, data) => request.put(`/v1/gibberish/templates/${id}`, data),
  deleteTemplate: (id) => request.delete(`/v1/gibberish/templates/${id}`),
  records: (params) => request.get('/v1/gibberish/records', { params }),
}

export const sceneMap = {
  wish: '祈福许愿',
  memorial: '思念缅怀',
  focus: '专注静心',
  gratitude: '感恩知足',
}
