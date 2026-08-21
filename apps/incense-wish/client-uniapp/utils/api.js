import { API_BASE as BASE } from './api-base.js'

function guestId() {
  let id = uni.getStorageSync('incense_guest_id')
  if (!id) {
    id = `g-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
    uni.setStorageSync('incense_guest_id', id)
  }
  return id
}

function token() {
  return uni.getStorageSync('incense_token') || ''
}

// 登录成功后保存 token + 用户信息；退出登录时 clearAuth 清掉
function setAuth(t, user) {
  uni.setStorageSync('incense_token', t || '')
  uni.setStorageSync('incense_user', user || null)
}

function clearAuth() {
  uni.removeStorageSync('incense_token')
  uni.removeStorageSync('incense_user')
}

function currentUser() {
  return uni.getStorageSync('incense_user') || null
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
  sendSmsCode: (mobile) => request('POST', '/api/v1/auth/sms/send', { mobile }),
  smsLogin: (mobile, code) => request('POST', '/api/v1/auth/sms/login', { mobile, code }),
}

export { guestId, token, setAuth, clearAuth, currentUser, BASE }
