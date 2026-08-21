import { API_BASE as BASE } from './api-base.js'

function guestId() {
  let id = uni.getStorageSync('spin_guest_id')
  if (!id) {
    id = `g-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
    uni.setStorageSync('spin_guest_id', id)
  }
  return id
}

function token() {
  return uni.getStorageSync('spin_token') || ''
}

// 登录成功后保存 token + 用户信息；退出登录时 clearAuth 清掉
function setAuth(t, user) {
  uni.setStorageSync('spin_token', t || '')
  uni.setStorageSync('spin_user', user || null)
}

function clearAuth() {
  uni.removeStorageSync('spin_token')
  uni.removeStorageSync('spin_user')
}

function currentUser() {
  return uni.getStorageSync('spin_user') || null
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
  wheels: () => request('GET', '/api/v1/spin/wheels'),
  saveWheel: (data) => request('POST', '/api/v1/spin/wheels', data),
  play: (data) => request('POST', '/api/v1/spin/play', data),
  records: () => request('GET', '/api/v1/spin/records'),
  sendSmsCode: (mobile) => request('POST', '/api/v1/auth/sms/send', { mobile }),
  smsLogin: (mobile, code) => request('POST', '/api/v1/auth/sms/login', { mobile, code }),
}

export { guestId, token, setAuth, clearAuth, currentUser, BASE }
