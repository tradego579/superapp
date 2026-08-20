import { API_BASE as BASE } from './api-base.js'

function guestId() {
  let id = uni.getStorageSync('spin_guest_id')
  if (!id) {
    id = `g-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
    uni.setStorageSync('spin_guest_id', id)
  }
  return id
}

async function request(method, path, data) {
  const res = await uni.request({
    url: `${BASE}${path}`,
    method,
    data,
    header: { 'Content-Type': 'application/json', 'X-Guest-Id': guestId() },
  })
  const body = res.data || {}
  if (body.code !== 0) throw new Error(body.msg || body.message || '请求失败')
  return body.data
}

export const api = {
  meta: () => request('GET', '/api/v1/meta'),
  wheels: () => request('GET', '/api/v1/spin/wheels'),
  saveWheel: (data) => request('POST', '/api/v1/spin/wheels', data),
  play: (data) => request('POST', '/api/v1/spin/play', data),
  records: () => request('GET', '/api/v1/spin/records'),
}

export { guestId, BASE }
