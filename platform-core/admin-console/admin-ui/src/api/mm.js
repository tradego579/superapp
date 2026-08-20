import axios from 'axios'
import { ElMessage } from 'element-plus'

/**
 * 证件照限额 API
 * 经 Vite 代理到 Gateway → mall-api（见 vite.config.js /mall-gw）
 * 认证：优先使用 localStorage.platform-token（平台后台 JWT），
 * 否则回退 admin-token（可能因密钥不同失败，此时请用平台 admin-ui）。
 */
const mmRequest = axios.create({
  baseURL: '/mall-gw',
  timeout: 30000,
})

mmRequest.interceptors.request.use((config) => {
  const token = localStorage.getItem('platform-token') || localStorage.getItem('admin-token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

mmRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    if (res.code !== 0) {
      ElMessage.error(res.message || res.msg || '请求失败')
      return Promise.reject(new Error(res.message || res.msg || '请求失败'))
    }
    return res.data
  },
  (error) => {
    ElMessage.error(error.response?.data?.message || error.message || '网络错误')
    return Promise.reject(error)
  },
)

export const mmApi = {
  listProducts: (params) => mmRequest.get('/api/admin/mall/mm/products', { params }),
  updateProduct: (id, data) => mmRequest.put(`/api/admin/mall/mm/products/${id}`, data),
  getConfig: () => mmRequest.get('/api/admin/mall/mm/config'),
  updateConfig: (data) => mmRequest.put('/api/admin/mall/mm/config', data),
}
