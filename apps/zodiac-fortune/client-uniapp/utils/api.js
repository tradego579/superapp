import { API_BASE as BASE } from './api-base.js'

function guestId() {
  let id = uni.getStorageSync('zodiac_guest_id')
  if (!id) {
    id = `g-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
    uni.setStorageSync('zodiac_guest_id', id)
  }
  return id
}

function token() {
  return uni.getStorageSync('zodiac_token') || ''
}

// 登录成功后保存 token + 用户信息；退出登录时 clearAuth 清掉
function setAuth(t, user) {
  uni.setStorageSync('zodiac_token', t || '')
  uni.setStorageSync('zodiac_user', user || null)
}

function clearAuth() {
  uni.removeStorageSync('zodiac_token')
  uni.removeStorageSync('zodiac_user')
}

function currentUser() {
  return uni.getStorageSync('zodiac_user') || null
}

async function request(method, path, data) {
  const header = {
    'Content-Type': 'application/json',
    // X-Guest-Id 登录后也继续带：登录接口要靠它把游客存量数据绑定到账号
    'X-Guest-Id': guestId(),
  }
  if (token()) {
    header.Authorization = `Bearer ${token()}`
  }
  const res = await uni.request({
    url: `${BASE}${path}`,
    method,
    data,
    header,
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
  sendSmsCode: (mobile) => request('POST', '/api/v1/auth/sms/send', { mobile }),
  smsLogin: (mobile, code) => request('POST', '/api/v1/auth/sms/login', { mobile, code }),
}

export function mySignId() {
  return uni.getStorageSync('zodiac_my_sign') || 'aries'
}

export function setMySign(id) {
  uni.setStorageSync('zodiac_my_sign', id)
}

export { guestId, token, setAuth, clearAuth, currentUser, BASE }
