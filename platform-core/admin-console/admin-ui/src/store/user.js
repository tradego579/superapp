import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { login as loginApi, getProfile, logout as logoutApi } from '@/api/auth'

export const useUserStore = defineStore('user', () => {
  const token = ref(localStorage.getItem('admin-token') || '')
  const userInfo = ref(null)
  const menus = ref([])
  const permissions = ref([])
  const roles = ref([])
  // appScopes：当前用户可管理的 app_id 列表，"*" 表示不限。后端 P3 新加的字段
  // （见根目录 docs/开发任务清单.md），目前只读展示，没有做任何前端权限拦截。
  const appScopes = ref([])

  const isLoggedIn = computed(() => !!token.value)

  function setToken(value) {
    token.value = value
    localStorage.setItem('admin-token', value)
  }

  function clearUser() {
    token.value = ''
    userInfo.value = null
    menus.value = []
    permissions.value = []
    roles.value = []
    appScopes.value = []
    localStorage.removeItem('admin-token')
  }

  async function login(form) {
    const res = await loginApi(form)
    setToken(res.token)
    try {
      await fetchProfile()
    } catch (e) {
      clearUser()
      throw e
    }
    return res
  }

  async function fetchProfile() {
    const res = await getProfile()
    userInfo.value = res.user
    menus.value = res.menus || []
    permissions.value = res.permissions || []
    roles.value = res.roles || []
    appScopes.value = res.appScopes || []
    return res
  }

  async function logout() {
    try {
      await logoutApi()
    } finally {
      clearUser()
    }
  }

  function hasPermission(code) {
    if (!code) return true
    if (permissions.value.includes('*')) return true
    if (permissions.value.includes(code)) return true
    const prefix = code.split(':').slice(0, 2).join(':') + ':*'
    return permissions.value.includes(prefix)
  }

  return {
    token,
    userInfo,
    menus,
    permissions,
    roles,
    appScopes,
    isLoggedIn,
    setToken,
    clearUser,
    login,
    fetchProfile,
    logout,
    hasPermission,
  }
})
