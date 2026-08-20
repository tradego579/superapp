import request from '@/utils/request'

export const channelApi = {
  list: (params) => request.get('/v1/payment/channels', { params }),
  create: (data) => request.post('/v1/payment/channels', data),
  update: (id, data) => request.put(`/v1/payment/channels/${id}`, data),
  delete: (id) => request.delete(`/v1/payment/channels/${id}`),
  updateStatus: (id, status) => request.put(`/v1/payment/channels/${id}/status`, { status }),
}

export const transactionApi = {
  list: (params) => request.get('/v1/payment/transactions', { params }),
  get: (no) => request.get(`/v1/payment/transactions/${no}`),
  refund: (no, data) => request.post(`/v1/payment/transactions/${no}/refund`, data),
  simulatePay: (no) => request.post(`/v1/payment/transactions/${no}/simulate-pay`),
}

export const refundApi = {
  list: (params) => request.get('/v1/payment/refunds', { params }),
  approve: (id) => request.put(`/v1/payment/refunds/${id}/approve`),
  reject: (id) => request.put(`/v1/payment/refunds/${id}/reject`),
  execute: (id) => request.put(`/v1/payment/refunds/${id}/execute`),
}

export const settlementApi = {
  list: (params) => request.get('/v1/payment/settlements', { params }),
  create: (data) => request.post('/v1/payment/settlements', data),
  execute: (id) => request.put(`/v1/payment/settlements/${id}/execute`),
  details: (id) => request.get(`/v1/payment/settlements/${id}/details`),
}

export const invoiceApi = {
  list: (params) => request.get('/v1/payment/invoices', { params }),
  create: (data) => request.post('/v1/payment/invoices', data),
  issue: (id) => request.put(`/v1/payment/invoices/${id}/issue`),
  redFlush: (id) => request.put(`/v1/payment/invoices/${id}/red-flush`),
}

export const reconciliationApi = {
  list: (params) => request.get('/v1/payment/reconciliations', { params }),
  create: (data) => request.post('/v1/payment/reconciliations', data),
  download: (id) => request.get(`/v1/payment/reconciliations/${id}/download`, { responseType: 'blob' }),
}
