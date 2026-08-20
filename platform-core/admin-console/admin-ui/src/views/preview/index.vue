<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <span class="page-kicker">CLIENT PREVIEW</span>
        <h2 class="admin-page-title">H5 预览</h2>
        <p class="admin-page-subtitle">在手机框里查看每个 App 的 C 端页面</p>
      </div>
    </div>
    <div class="grid">
      <button v-for="a in apps" :key="a.id" class="card" :disabled="!a.h5Url" @click="open(a)">
        <div class="phone-mini">
          <span>{{ a.name.slice(0, 1) }}</span>
        </div>
        <strong>{{ a.name }}</strong>
        <small>{{ a.h5Url || '未配置 H5 地址' }}</small>
      </button>
    </div>
  </div>
</template>
<script setup>
import { computed } from 'vue'
import { Message } from '@arco-design/web-vue'
import { useAppStore } from '@/store/app'
const appStore = useAppStore()
const apps = computed(() => appStore.appList || [])
function open(app) {
  if (!app.h5Url) {
    Message.warning('该 App 还没有配置 H5 地址')
    return
  }
  appStore.openH5Preview(app.id)
}
</script>
<style scoped>
.page-kicker { display: block; margin-bottom: 5px; color: #4f46e5; font-size: 9px; font-weight: 800; letter-spacing: 1.8px; }
.admin-page-header { margin-bottom: 20px; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
.grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 16px; }
.card {
  display: flex; flex-direction: column; align-items: flex-start; gap: 8px;
  padding: 18px; border: 1px solid #e9ebf3; border-radius: 18px; background: #fff;
  text-align: left; cursor: pointer;
}
.card:hover { border-color: #c7c3ff; box-shadow: 0 12px 28px rgba(79,70,229,.08); transform: translateY(-2px); }
.card:disabled { opacity: .5; cursor: not-allowed; }
.phone-mini {
  width: 44px; height: 44px; display: flex; align-items: center; justify-content: center;
  border-radius: 14px; color: #fff; background: linear-gradient(135deg, #7169ec, #4f46e5); font-weight: 800;
}
.card strong { color: #252c41; font-size: 15px; }
.card small { color: #9aa2b3; font-size: 12px; word-break: break-all; }
</style>
