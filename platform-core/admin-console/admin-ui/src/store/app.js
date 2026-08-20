import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

const STORAGE_KEY = 'admin-current-app'

export const useAppStore = defineStore('app', () => {
  const sidebarCollapsed = ref(false)
  const appList = ref([])
  const currentAppId = ref(localStorage.getItem(STORAGE_KEY) || 'photo-idphoto')

  const currentApp = computed(() => appList.value.find((a) => a.id === currentAppId.value) || null)
  const currentKind = computed(() => currentApp.value?.kind || 'photo')
  const previewVisible = ref(false)
  const previewAppId = ref('')

  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  function setAppList(list) {
    appList.value = list || []
    if (appList.value.length && !appList.value.some((a) => a.id === currentAppId.value)) {
      setCurrentApp(appList.value[0].id)
    }
  }

  function setCurrentApp(id) {
    currentAppId.value = id
    localStorage.setItem(STORAGE_KEY, id)
  }

  function openH5Preview(id) {
    previewAppId.value = id || currentAppId.value
    previewVisible.value = true
  }

  function closeH5Preview() {
    previewVisible.value = false
  }

  return {
    sidebarCollapsed,
    toggleSidebar,
    appList,
    currentAppId,
    currentApp,
    currentKind,
    setAppList,
    setCurrentApp,
    previewVisible,
    previewAppId,
    openH5Preview,
    closeH5Preview,
  }
})
