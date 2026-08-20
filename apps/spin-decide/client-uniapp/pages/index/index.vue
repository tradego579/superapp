<template>
  <view class="page">
    <view class="head">
      <text class="title">大转盘</text>
      <text class="sub">不知道选什么，转一转</text>
    </view>

    <scroll-view class="chips" scroll-x>
      <view
        v-for="w in wheels"
        :key="w.id"
        class="chip"
        :class="{ on: w.id === currentId }"
        @click="select(w)"
      >{{ w.name }}</view>
      <view class="chip add" @click="showCreate = true">+ 自定义</view>
    </scroll-view>

    <view class="stage">
      <view class="pointer">▼</view>
      <view class="wheel-wrap">
        <view class="wheel" :style="wheelStyle">
          <view
            v-for="(item, i) in items"
            :key="i"
            class="label"
            :style="labelStyle(i)"
          >{{ item }}</view>
        </view>
        <view class="hub" @click="spin">{{ spinning ? '…' : 'GO' }}</view>
      </view>
    </view>

    <view v-if="result" class="result">
      <text class="result-kicker">决定是</text>
      <text class="result-text">{{ result }}</text>
    </view>

    <button class="cta" :disabled="spinning || items.length < 2" @click="spin">
      {{ spinning ? '转动中…' : '点击旋转' }}
    </button>

    <view v-if="showCreate" class="mask" @click="showCreate = false">
      <view class="sheet" @click.stop>
        <text class="sheet-title">新建转盘</text>
        <input v-model="draft.name" class="inp" placeholder="转盘名称，如 今晚喝什么" />
        <textarea v-model="draft.items" class="area" placeholder="每行一个选项" />
        <button class="cta mini" @click="saveDraft">保存并使用</button>
      </view>
    </view>
  </view>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../../utils/api'

const PALETTE = ['#ff6b6b', '#feca57', '#48dbfb', '#1dd1a1', '#5f27cd', '#ff9ff3', '#54a0ff', '#00d2d3']
const wheels = ref([])
const currentId = ref('')
const deg = ref(0)
const spinning = ref(false)
const result = ref('')
const showCreate = ref(false)
const draft = reactive({ name: '', items: '' })

function parseItems(w) {
  if (!w) return []
  if (Array.isArray(w.items)) return w.items.filter(Boolean)
  try { return JSON.parse(w.items || '[]').filter(Boolean) } catch { return [] }
}

const current = computed(() => wheels.value.find((w) => w.id === currentId.value) || wheels.value[0] || null)
const items = computed(() => parseItems(current.value))

const wheelStyle = computed(() => {
  const n = Math.max(items.value.length, 1)
  const stops = items.value.map((_, i) => {
    const c = PALETTE[i % PALETTE.length]
    const a = (i / n) * 100
    const b = ((i + 1) / n) * 100
    return `${c} ${a}% ${b}%`
  })
  return {
    background: `conic-gradient(from -90deg, ${stops.join(',') || '#ff6b6b 0 100%'})`,
    transform: `rotate(${deg.value}deg)`,
    transition: spinning.value ? 'transform 3.2s cubic-bezier(.12,.7,.08,1)' : 'none',
  }
})

function labelStyle(i) {
  const n = items.value.length || 1
  const angle = -90 + ((i + 0.5) * 360) / n
  return { transform: `rotate(${angle}deg) translateY(-118rpx) rotate(${-angle}deg)` }
}

function select(w) {
  if (spinning.value) return
  currentId.value = w.id
  result.value = ''
}

async function load() {
  try {
    const data = await api.wheels()
    wheels.value = data?.list || []
    if (!currentId.value && wheels.value.length) currentId.value = wheels.value[0].id
  } catch (e) {
    uni.showToast({ title: e.message || '加载失败', icon: 'none' })
  }
}

async function spin() {
  if (spinning.value || items.value.length < 2) return
  spinning.value = true
  result.value = ''
  try {
    const rec = await api.play({ wheelId: currentId.value, tool: 'wheel' })
    const list = items.value
    let idx = list.findIndex((x) => x === rec.result)
    if (idx < 0) idx = 0
    const slice = 360 / list.length
    const target = 360 * (6 + Math.floor(Math.random() * 2)) + (360 - (idx + 0.5) * slice)
    deg.value = (deg.value % 360) + target
    setTimeout(() => {
      result.value = rec.result
      spinning.value = false
    }, 3300)
  } catch (e) {
    spinning.value = false
    uni.showToast({ title: e.message || '转动失败', icon: 'none' })
  }
}

async function saveDraft() {
  const name = draft.name.trim()
  const list = draft.items.split(/[\n,，]/).map((s) => s.trim()).filter(Boolean)
  if (!name || list.length < 2) {
    uni.showToast({ title: '至少填写名称和 2 个选项', icon: 'none' })
    return
  }
  try {
    const saved = await api.saveWheel({ name, items: list })
    showCreate.value = false
    draft.name = ''
    draft.items = ''
    await load()
    currentId.value = saved.id
  } catch (e) {
    uni.showToast({ title: e.message || '保存失败', icon: 'none' })
  }
}

onMounted(load)
</script>

<style scoped>
.page { min-height: 100vh; padding: 56rpx 28rpx 140rpx; box-sizing: border-box; background: #fff; color: #29282b; }
.head { text-align: center; }
.kicker { display: block; color: #ffd369; font-size: 18rpx; letter-spacing: .28em; }
.title { display: block; margin-top: 10rpx; font-size: 48rpx; font-weight: 900; }
.sub { display: block; margin-top: 8rpx; color: #77747a; font-size: 24rpx; }
.chips { white-space: nowrap; margin: 36rpx 0 12rpx; }
.chip { display: inline-block; margin-right: 14rpx; padding: 12rpx 24rpx; border-radius: 999rpx; background: #f5f4f7; font-size: 24rpx; }
.chip.on { background: #f0eef2; color: #29282b; font-weight: 800; }
.chip.add { border: 1rpx dashed #d9d6db; color:#df4c57; }
.stage { position: relative; width: 560rpx; height: 560rpx; margin: 28rpx auto 12rpx; }
.pointer { position: absolute; left: 50%; top: -8rpx; z-index: 3; transform: translateX(-50%); color: #df4c57; font-size: 40rpx; }
.wheel-wrap { position: relative; width: 100%; height: 100%; }
.wheel { width: 100%; height: 100%; border-radius: 50%; box-shadow: 0 18rpx 48rpx rgba(0,0,0,.35), inset 0 0 0 12rpx rgba(255,255,255,.18); }
.label { position: absolute; left: 50%; top: 50%; width: 140rpx; margin-left: -70rpx; margin-top: -18rpx; text-align: center; font-size: 22rpx; font-weight: 700; color: #fff; text-shadow: 0 2rpx 8rpx rgba(0,0,0,.45); pointer-events: none; }
.hub { position: absolute; left: 50%; top: 50%; width: 128rpx; height: 128rpx; margin: -64rpx 0 0 -64rpx; border-radius: 50%; display: flex; align-items: center; justify-content: center; background: #fff; color: #df4c57; font-size: 30rpx; font-weight: 900; box-shadow: 0 8rpx 24rpx rgba(45,43,48,.2); }
.result { margin: 8rpx auto 0; width: 560rpx; padding: 22rpx; text-align: center; border-radius: 24rpx; background: #f7f6f8; }
.result-kicker { display: block; color: #df4c57; font-size: 20rpx; letter-spacing: .16em; }
.result-text { display: block; margin-top: 8rpx; font-size: 44rpx; font-weight: 900; }
.cta { height: 88rpx; margin-top: 28rpx; border: 0; border-radius: 44rpx; background: #f4f2f5; color: #df4c57; font-size: 30rpx; font-weight: 800; }
.cta::after { border: 0; }
.cta.mini { margin-top: 18rpx; height: 76rpx; }
.mask { position: fixed; inset: 0; z-index: 20; background: rgba(8,4,20,.55); display: flex; align-items: flex-end; }
.sheet { width: 100%; padding: 36rpx 32rpx 48rpx; border-radius: 32rpx 32rpx 0 0; background: #fff; color:#29282b; box-sizing: border-box; }
.sheet-title { display: block; font-size: 32rpx; font-weight: 800; margin-bottom: 20rpx; }
.inp, .area { width: 100%; margin-bottom: 16rpx; padding: 20rpx; box-sizing: border-box; border-radius: 16rpx; background: #f6f5f7; color: #29282b; font-size: 26rpx; }
.area { height: 220rpx; }
</style>
