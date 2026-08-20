import request from '@/utils/request'

export const photoDashboardApi = {
  stats: () => request.get('/v1/photo/dashboard'),
}

export const photoCategoryApi = {
  list: () => request.get('/v1/photo/categories'),
  create: (data) => request.post('/v1/photo/categories', data),
  update: (id, data) => request.put(`/v1/photo/categories/${id}`, data),
  remove: (id) => request.delete(`/v1/photo/categories/${id}`),
}

export const photoSpecApi = {
  list: (params) => request.get('/v1/photo/specs', { params }),
  create: (data) => request.post('/v1/photo/specs', data),
  update: (id, data) => request.put(`/v1/photo/specs/${id}`, data),
  remove: (id) => request.delete(`/v1/photo/specs/${id}`),
}

export const photoPlanApi = {
  list: () => request.get('/v1/photo/plans'),
  create: (data) => request.post('/v1/photo/plans', data),
  update: (id, data) => request.put(`/v1/photo/plans/${id}`, data),
  remove: (id) => request.delete(`/v1/photo/plans/${id}`),
}

export const photoUserApi = {
  list: (params) => request.get('/v1/photo/users', { params }),
  updateStatus: (id, status) => request.put(`/v1/photo/users/${id}/status`, { status }),
}

export const photoOrderApi = {
  list: (params) => request.get('/v1/photo/orders', { params }),
}

export const photoSubscriptionApi = {
  list: (params) => request.get('/v1/photo/subscriptions', { params }),
  cancel: (id) => request.put(`/v1/photo/subscriptions/${id}/cancel`),
}

export const photoTaskApi = {
  list: (params) => request.get('/v1/photo/tasks', { params }),
}

export const photoBannerApi = {
  list: () => request.get('/v1/photo/banners'),
  create: (data) => request.post('/v1/photo/banners', data),
  update: (id, data) => request.put(`/v1/photo/banners/${id}`, data),
  remove: (id) => request.delete(`/v1/photo/banners/${id}`),
}

export const photoAgreementApi = {
  list: () => request.get('/v1/photo/agreements'),
  create: (data) => request.post('/v1/photo/agreements', data),
  update: (id, data) => request.put(`/v1/photo/agreements/${id}`, data),
  remove: (id) => request.delete(`/v1/photo/agreements/${id}`),
}

export const photoClothApi = {
  list: () => request.get('/v1/photo/cloths'),
  create: (data) => request.post('/v1/photo/cloths', data),
  update: (id, data) => request.put(`/v1/photo/cloths/${id}`, data),
  remove: (id) => request.delete(`/v1/photo/cloths/${id}`),
}

export const photoReviewApi = {
  list: () => request.get('/v1/photo/reviews'),
  create: (data) => request.post('/v1/photo/reviews', data),
  update: (id, data) => request.put(`/v1/photo/reviews/${id}`, data),
  remove: (id) => request.delete(`/v1/photo/reviews/${id}`),
}

export const photoInboxApi = {
  list: () => request.get('/v1/photo/inbox'),
  create: (data) => request.post('/v1/photo/inbox', data),
  update: (id, data) => request.put(`/v1/photo/inbox/${id}`, data),
  remove: (id) => request.delete(`/v1/photo/inbox/${id}`),
}

export const vipStatusMap = {
  none: '非会员',
  trial: '试用中',
  active: '生效中',
  cancelled: '已取消',
  expired: '已过期',
}

export const planTypeMap = {
  trial: '试用',
  week: '周卡',
  month: '连续包月',
  year: '包年',
  lifetime: '终身',
}

export const taskStatusMap = {
  pending: '处理中',
  success: '成功',
  failed: '失败',
}

export const orderStatusMap = {
  pending: '待支付',
  paid: '已支付',
  refunded: '已退款',
  closed: '已关闭',
  cancelled: '已取消',
}
