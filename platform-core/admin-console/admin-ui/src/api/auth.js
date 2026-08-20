import request from '@/utils/request'

export function login(data) {
  return request.post('/v1/auth/login', data)
}

export function logout() {
  return request.post('/v1/auth/logout')
}

export function getProfile() {
  return request.get('/v1/auth/profile')
}

export function changePassword(data) {
  return request.put('/v1/auth/password', data)
}
