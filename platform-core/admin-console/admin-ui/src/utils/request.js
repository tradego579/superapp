import axios from 'axios'
import { Message } from '@arco-design/web-vue'
import { useUserStore } from '@/store/user'

const request = axios.create({
  baseURL: import.meta.env.VITE_API_BASE || '/api',
  timeout: 30000,
})

request.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('admin-token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    const appId = localStorage.getItem('admin-current-app')
    if (appId) {
      config.headers['X-App-Id'] = appId
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

request.interceptors.response.use(
  (response) => {
    const res = response.data
    if (res.code !== 0) {
      Message.error(res.message || '请求失败')
      if (res.code === 401) {
        const userStore = useUserStore()
        userStore.clearUser()
        window.location.href = `${import.meta.env.BASE_URL || '/'}login`.replace(/\/{2,}/g, '/')
      }
      return Promise.reject(new Error(res.message || '请求失败'))
    }
    return res.data
  },
  async (error) => {
    const status = error.response?.status
    const cfg = error.config
    if (status === 503 && cfg && !cfg.__retried) {
      cfg.__retried = true
      await new Promise((r) => setTimeout(r, 400))
      return request(cfg)
    }
    const msg =
      status === 503
        ? '服务超时，请再点一次登录'
        : error.response?.data?.message || error.message || '网络错误'
    Message.error(msg)
    return Promise.reject(error)
  }
)

export default request
