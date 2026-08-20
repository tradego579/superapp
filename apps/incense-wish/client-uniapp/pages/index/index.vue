<template>
  <view
    class="page"
    @touchstart="onPointerStart"
    @touchend="onPointerEnd"
    @touchcancel="cancelPointer"
    @mousedown="onPointerStart"
    @mouseup="onPointerEnd"
    @mouseleave="cancelPointer"
  >
    <view class="topbar">
      <view class="spacer"></view>
      <view class="heading">
        <text class="title">{{ current.title }}</text>
        <text class="subtitle">{{ current.subtitle }}</text>
      </view>
      <view class="settings" @click="openSettings"><text>⚙</text></view>
    </view>

    <view class="stage">
      <view class="switch-arrow left" @click.stop="changeRitual(-1)">‹</view>
      <view class="switch-arrow right" @click.stop="changeRitual(1)">›</view>
      <view class="smoke-field" :class="{ active: burning }">
        <view v-for="n in current.count" :key="n" class="smoke" :style="smokeStyle(n)"></view>
      </view>
      <image class="altar-image" src="/static/generated/altar.png" mode="aspectFit" />
      <view class="shade shade-left"></view>
      <view class="shade shade-right"></view>
      <view v-if="!burning" class="idle-mask"></view>
    </view>

    <view class="copy">
      <text class="blessing">{{ current.blessing }}</text>
      <text class="hint">左右滑动切换 · {{ statusText }}</text>
    </view>

    <view class="dots">
      <view v-for="(_, index) in rituals" :key="index" class="dot" :class="{ active: index === ritualIndex }" @click="select(index)"></view>
    </view>

    <view class="actions">
      <button class="wish-btn" @click="goWish">写下心愿</button>
      <button class="light-btn" :disabled="lighting" @click="onLight">
        <text class="light-icon">{{ burning ? '续' : '点' }}</text>
        <text>{{ burning ? '再上一柱' : '点燃香火' }}</text>
      </button>
    </view>
  </view>
</template>

<script setup>
import { ref, computed, onUnmounted } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { api } from '../../utils/api'
import { gestureDirection, normalizeRituals, pointerX, ritualForIndex } from '../../utils/ritual'

const rituals = ref(normalizeRituals([]))
const ritualIndex = ref(2)
const session = ref(null)
const lighting = ref(false)
const touchX = ref(0)
const tracking = ref(false)
let timer = null

const current = computed(() => ritualForIndex(rituals.value, ritualIndex.value))
const burning = computed(() => session.value?.status === 'burning')
const statusText = computed(() => burning.value ? '香火已燃' : '轻触点燃，静心片刻')

async function load() {
  try {
    const data = await api.types()
    rituals.value = normalizeRituals(data?.list || [])
  } catch (_) {
    rituals.value = normalizeRituals([])
  }
}

function select(index) {
  ritualIndex.value = ((index % rituals.value.length) + rituals.value.length) % rituals.value.length
  session.value = null
}

function changeRitual(direction) { select(ritualIndex.value + direction) }
function onPointerStart(event) {
  touchX.value = pointerX(event)
  tracking.value = true
}
function onPointerEnd(event) {
  if (!tracking.value) return
  const direction = gestureDirection(touchX.value, pointerX(event))
  tracking.value = false
  if (direction) changeRitual(direction)
}
function cancelPointer() { tracking.value = false }

function smokeStyle(n) {
  const spread = (n - (current.value.count + 1) / 2) * 42
  return { transform: `translateX(${spread}rpx)`, animationDelay: `${n * -0.7}s` }
}

async function onLight() {
  if (lighting.value) return
  lighting.value = true
  try {
    const s = await api.light({ incenseId: current.value.id })
    session.value = s
    startPoll(s.id)
    uni.vibrateShort?.()
  } catch (e) {
    session.value = { status: 'burning', durationSec: 60, progress: 0 }
    uni.showToast({ title: '静心，香火已燃', icon: 'none' })
  } finally { lighting.value = false }
}

function startPoll(id) {
  clearInterval(timer)
  timer = setInterval(async () => {
    try {
      session.value = await api.session(id)
      if (session.value.status === 'done') clearInterval(timer)
    } catch (_) { clearInterval(timer) }
  }, 1500)
}

function goWish() { uni.navigateTo({ url: `/pages/wish/create?incenseId=${current.value.id}` }) }
function openSettings() { uni.switchTab({ url: '/pages/mine/index' }) }

onShow(load)
onUnmounted(() => clearInterval(timer))
</script>

<style scoped>
.page { min-height: 100vh; height: 100vh; overflow: hidden; background: #000; color: #fff; display: flex; flex-direction: column; box-sizing: border-box; padding: calc(env(safe-area-inset-top) + 18rpx) 28rpx calc(env(safe-area-inset-bottom) + 22rpx); }
.topbar { height: 132rpx; display: grid; grid-template-columns: 70rpx 1fr 70rpx; align-items: start; }
.heading { text-align: center; padding-top: 16rpx; }
.title { display: block; font-size: 31rpx; line-height: 1.4; letter-spacing: .32em; transform: translateX(.16em); font-weight: 400; }
.subtitle { display: block; margin-top: 8rpx; color: rgba(255,255,255,.72); font: 21rpx/1.2 Georgia, serif; letter-spacing: .05em; }
.settings { width: 58rpx; height: 58rpx; display: flex; align-items: center; justify-content: center; color: #9b9b9b; font-size: 30rpx; }
.stage { position: relative; flex: 1; min-height: 0; overflow: hidden; cursor: grab; user-select: none; }
.stage:active { cursor: grabbing; }
.switch-arrow { position: absolute; z-index: 8; top: 48%; width: 62rpx; height: 82rpx; display: flex; align-items: center; justify-content: center; color: #5f564d; font: 54rpx/1 Georgia, serif; transition: color .2s; }
.switch-arrow:active { color: #c4a27a; }
.switch-arrow.left { left: -14rpx; }
.switch-arrow.right { right: -14rpx; }
.altar-image { position: absolute; width: 650rpx; height: 100%; left: 50%; bottom: -4%; transform: translateX(-50%); }
.shade { position: absolute; top: 0; bottom: 0; width: 42%; background: #000; z-index: 2; }
.shade-left { left: -24%; }
.shade-right { right: -24%; }
.idle-mask { position: absolute; left: 30%; right: 30%; top: 6%; height: 42%; background: linear-gradient(#000 12%, rgba(0,0,0,.94) 70%, transparent); z-index: 3; }
.smoke-field { position: absolute; z-index: 4; left: 50%; top: 5%; width: 1rpx; height: 42%; opacity: .45; transition: opacity .5s; }
.smoke-field.active { opacity: 1; }
.smoke { position: absolute; left: -26rpx; bottom: 0; width: 52rpx; height: 240rpx; border-radius: 50%; background: radial-gradient(ellipse at 55% 65%, rgba(220,220,220,.34), rgba(150,150,150,.12) 35%, transparent 68%); filter: blur(10rpx); animation: smoke 4.2s ease-in-out infinite; transform-origin: bottom; }
.copy { min-height: 96rpx; text-align: center; display: flex; flex-direction: column; justify-content: center; gap: 10rpx; }
.blessing { color: rgba(255,255,255,.84); font-size: 25rpx; letter-spacing: .08em; }
.hint { color: #626262; font-size: 20rpx; }
.dots { height: 42rpx; display: flex; align-items: center; justify-content: center; gap: 16rpx; }
.dot { width: 10rpx; height: 10rpx; border-radius: 50%; background: #393939; transition: all .25s; }
.dot.active { width: 28rpx; border-radius: 8rpx; background: #b89772; }
.actions { display: flex; align-items: center; gap: 20rpx; height: 96rpx; }
button::after { border: 0; }
.wish-btn, .light-btn { height: 78rpx; border-radius: 40rpx; margin: 0; font-size: 25rpx; display: flex; align-items: center; justify-content: center; }
.wish-btn { width: 220rpx; color: #c7c7c7; background: #121212; border: 1rpx solid #292929; }
.light-btn { flex: 1; color: #16110d; background: linear-gradient(135deg,#d2b28a,#a98560); font-weight: 600; gap: 12rpx; }
.light-icon { width: 42rpx; height: 42rpx; border: 1rpx solid rgba(0,0,0,.25); border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 20rpx; }
@keyframes smoke { 0% { opacity: 0; transform: translateY(35rpx) scale(.65) rotate(-5deg); } 28% { opacity: .78; } 62% { transform: translateY(-65rpx) scale(1.05) rotate(8deg); } 100% { opacity: 0; transform: translateY(-150rpx) scale(1.35) rotate(-10deg); } }
</style>
