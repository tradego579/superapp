<template>
  <teleport to="body">
    <div v-if="appStore.previewVisible" class="preview-mask" @click.self="close">
      <div class="preview-shell">
        <div class="preview-side">
          <div class="preview-head">
            <strong>H5 预览</strong>
            <span>手机框内嵌 C 端页面</span>
          </div>
          <button
            v-for="a in apps"
            :key="a.id"
            class="app-chip"
            :class="{ on: a.id === activeId }"
            :disabled="!a.h5Url"
            @click="select(a)"
          >
            <span>{{ a.name }}</span>
            <small>{{ a.h5Url || '未配置 H5 地址' }}</small>
          </button>
        </div>
        <div class="preview-stage">
          <div class="phone">
            <div class="notch"></div>
            <iframe v-if="frameUrl" :src="frameUrl" class="screen" title="H5 preview"></iframe>
            <div v-else class="empty">该 App 还没有 H5 地址</div>
          </div>
          <div class="preview-actions">
            <button type="button" @click="reload" :disabled="!frameUrl">刷新</button>
            <button type="button" @click="openTab" :disabled="!frameUrl">新窗口打开</button>
            <button type="button" class="close" @click="close">关闭</button>
          </div>
        </div>
      </div>
    </div>
  </teleport>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useAppStore } from '@/store/app'

const appStore = useAppStore()
const apps = computed(() => appStore.appList || [])
const activeId = ref('')
const frameUrl = ref('')

watch(() => appStore.previewVisible, (open) => {
  if (!open) return
  const id = appStore.previewAppId || appStore.currentAppId
  const app = apps.value.find((a) => a.id === id) || apps.value[0]
  if (app) select(app)
})

function select(app) {
  activeId.value = app.id
  appStore.previewAppId = app.id
  frameUrl.value = app.h5Url || ''
}

function reload() {
  if (!frameUrl.value) return
  const url = frameUrl.value
  frameUrl.value = ''
  requestAnimationFrame(() => { frameUrl.value = url })
}

function openTab() {
  if (frameUrl.value) window.open(frameUrl.value, '_blank')
}

function close() {
  appStore.closeH5Preview()
}
</script>

<style scoped>
.preview-mask {
  position: fixed;
  inset: 0;
  z-index: 80;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: rgba(18, 16, 40, .58);
  backdrop-filter: blur(8px);
}
.preview-shell {
  display: grid;
  grid-template-columns: 240px auto;
  gap: 28px;
  max-width: min(960px, 100%);
  max-height: 92vh;
}
.preview-side {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}
.preview-head {
  margin-bottom: 8px;
  color: #fff;
}
.preview-head strong { display: block; font-size: 18px; }
.preview-head span { display: block; margin-top: 4px; color: rgba(255,255,255,.62); font-size: 12px; }
.app-chip {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  padding: 12px 14px;
  border: 1px solid rgba(255,255,255,.12);
  border-radius: 14px;
  color: #fff;
  background: rgba(255,255,255,.08);
  text-align: left;
  cursor: pointer;
}
.app-chip small { color: rgba(255,255,255,.5); font-size: 11px; word-break: break-all; }
.app-chip.on { background: #fff; color: #4338ca; }
.app-chip.on small { color: #8b86c9; }
.app-chip:disabled { opacity: .45; cursor: not-allowed; }
.preview-stage { display: flex; flex-direction: column; align-items: center; gap: 14px; }
.phone {
  position: relative;
  width: 375px;
  height: min(760px, calc(92vh - 80px));
  padding: 14px 10px 18px;
  border-radius: 42px;
  background: #111;
  box-shadow: 0 28px 70px rgba(0,0,0,.35);
  box-sizing: border-box;
}
.notch {
  position: absolute;
  left: 50%;
  top: 10px;
  z-index: 2;
  width: 118px;
  height: 22px;
  transform: translateX(-50%);
  border-radius: 16px;
  background: #000;
}
.screen, .empty {
  width: 100%;
  height: 100%;
  border: 0;
  border-radius: 32px;
  background: #fff;
}
.empty {
  display: flex;
  align-items: center;
  justify-content: center;
  color: #94a3b8;
  font-size: 14px;
}
.preview-actions { display: flex; gap: 8px; }
.preview-actions button {
  height: 36px;
  padding: 0 14px;
  border: 0;
  border-radius: 10px;
  color: #fff;
  background: rgba(255,255,255,.16);
  cursor: pointer;
}
.preview-actions .close { background: #4f46e5; }
@media (max-width: 860px) {
  .preview-shell { grid-template-columns: 1fr; }
  .preview-side { max-height: 160px; overflow: auto; }
  .phone { width: min(375px, 92vw); height: min(640px, calc(92vh - 240px)); }
}
</style>
