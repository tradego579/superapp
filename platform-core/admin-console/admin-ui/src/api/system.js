import request from '@/utils/request'

export const userApi = {
  list: (params) => request.get('/v1/system/users', { params }),
  create: (data) => request.post('/v1/system/users', data),
  update: (id, data) => request.put(`/v1/system/users/${id}`, data),
  delete: (id) => request.delete(`/v1/system/users/${id}`),
  updateStatus: (id, status) => request.put(`/v1/system/users/${id}/status`, { status }),
  resetPassword: (id, password) => request.put(`/v1/system/users/${id}/reset-password`, { password }),
  assignRoles: (id, roleIds) => request.put(`/v1/system/users/${id}/roles`, { roleIds }),
}

export const roleApi = {
  list: (params) => request.get('/v1/system/roles', { params }),
  create: (data) => request.post('/v1/system/roles', data),
  update: (id, data) => request.put(`/v1/system/roles/${id}`, data),
  delete: (id) => request.delete(`/v1/system/roles/${id}`),
  assignMenus: (id, menuIds) => request.put(`/v1/system/roles/${id}/menus`, { menuIds }),
  assignPermissions: (id, permissionIds) => request.put(`/v1/system/roles/${id}/permissions`, { permissionIds }),
  assignApps: (id, appIds) => request.put(`/v1/system/roles/${id}/apps`, { appIds }),
}

export const menuApi = {
  list: () => request.get('/v1/system/menus'),
  create: (data) => request.post('/v1/system/menus', data),
  update: (id, data) => request.put(`/v1/system/menus/${id}`, data),
  delete: (id) => request.delete(`/v1/system/menus/${id}`),
}

export const permissionApi = {
  list: (params) => request.get('/v1/system/permissions', { params }),
  create: (data) => request.post('/v1/system/permissions', data),
  update: (id, data) => request.put(`/v1/system/permissions/${id}`, data),
  delete: (id) => request.delete(`/v1/system/permissions/${id}`),
}
