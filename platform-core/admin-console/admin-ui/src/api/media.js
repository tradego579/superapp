import request from '@/utils/request'

export const MEDIA_OPTIONS = [
  { value: 'tuia', label: 'tuia（推啊）' },
  { value: 'bxm', label: 'bxm（变现猫）' },
  { value: 'ks', label: 'ks（快手）' },
  { value: 'baidu', label: 'baidu（百度）' },
  { value: 'ocean', label: 'ocean（巨量引擎）' },
  { value: 'jxd', label: 'jxd（聚享点）' },
]

export const PAY_OPTIONS = [
  { value: 'alipay', label: '支付宝' },
  { value: 'langzhijie', label: '南京朗之捷支付宝' },
  { value: 'wechat', label: '微信' },
  { value: 'baofu', label: '宝付' },
]

export function mediaLabel(name) {
  return MEDIA_OPTIONS.find((i) => i.value === name)?.label || name
}

export const mediaCompanyApi = {
  list: (params) => request.get('/v1/media/companies', { params }),
  create: (data) => request.post('/v1/media/companies', data),
  update: (id, data) => request.put(`/v1/media/companies/${id}`, data),
  status: (id, status) => request.put(`/v1/media/companies/${id}/status`, { status }),
  remove: (id) => request.delete(`/v1/media/companies/${id}`),
}

export const mediaTemplateApi = {
  list: (params) => request.get('/v1/media/templates', { params }),
  create: (data) => request.post('/v1/media/templates', data),
  update: (id, data) => request.put(`/v1/media/templates/${id}`, data),
  status: (id, status) => request.put(`/v1/media/templates/${id}/status`, { status }),
  remove: (id) => request.delete(`/v1/media/templates/${id}`),
}

export const mediaLinkApi = {
  list: (params) => request.get('/v1/media/links', { params }),
  create: (data) => request.post('/v1/media/links', data),
  update: (id, data) => request.put(`/v1/media/links/${id}`, data),
  quick: (id, field, value) => request.patch(`/v1/media/links/${id}/quick`, { field, value }),
  remove: (id) => request.delete(`/v1/media/links/${id}`),
}
