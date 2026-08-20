import { watch } from 'vue'
import { useAppStore } from '@/store/app'

export function onAppChange(fn) {
  const appStore = useAppStore()
  watch(() => appStore.currentAppId, fn)
}
