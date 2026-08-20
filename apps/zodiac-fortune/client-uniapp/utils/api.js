import { API_BASE as BASE } from './api-base.js'

function guestId() {
  let id = uni.getStorageSync('zodiac_guest_id')
  if (!id) {
    id = `g-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
    uni.setStorageSync('zodiac_guest_id', id)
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
  signs: () => request('GET', '/api/v1/zodiac/signs'),
  sign: (id) => request('GET', `/api/v1/zodiac/signs/${id}`),
  fortune: (signId, date) => request('GET', `/api/v1/zodiac/fortune?signId=${signId}${date ? `&date=${date}` : ''}`),
  match: (signA, signB) => request('POST', '/api/v1/zodiac/match', { signA, signB }),
  rankings: () => request('GET', '/api/v1/zodiac/rankings'),
  tests: () => request('GET', '/api/v1/zodiac/tests'),
  test: (id) => request('GET', `/api/v1/zodiac/tests/${id}`),
  submitTest: (id, answers) => request('POST', `/api/v1/zodiac/tests/${id}/submit`, { answers }),
  animals: () => request('GET', '/api/v1/zodiac/animals'),
  bloods: () => request('GET', '/api/v1/zodiac/bloods'),
  combo: (data) => request('POST', '/api/v1/zodiac/combo', data),
  records: () => request('GET', '/api/v1/zodiac/records'),
}

export function mySignId() {
  return uni.getStorageSync('zodiac_my_sign') || 'aries'
}

export function setMySign(id) {
  uni.setStorageSync('zodiac_my_sign', id)
}
