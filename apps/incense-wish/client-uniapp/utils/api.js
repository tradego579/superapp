import { API_BASE as BASE } from './api-base.js'

function guestId() {
  let id = uni.getStorageSync('incense_guest_id')
  if (!id) {
    id = `g-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
    uni.setStorageSync('incense_guest_id', id)
  }
  return id
}

async function request(method, path, data) {
  const res = await uni.request({
    url: `${BASE}${path}`,
    method,
    data,
    header: {
      'Content-Type': 'application/json',
      'X-Guest-Id': guestId(),
    },
  })
  const body = res.data || {}
  if (body.code !== 0) {
    throw new Error(body.msg || body.message || '请求失败')
  }
  return body.data
}

export const api = {
  meta: () => request('GET', '/api/v1/meta'),
  types: () => request('GET', '/api/v1/incense/types'),
  createWish: (payload) => request('POST', '/api/v1/wish', payload),
  listWishes: () => request('GET', '/api/v1/wish/list'),
  light: (payload) => request('POST', '/api/v1/incense/light', payload),
  session: (id) => request('GET', `/api/v1/incense/session/${id}`),
}

export { guestId, BASE }
