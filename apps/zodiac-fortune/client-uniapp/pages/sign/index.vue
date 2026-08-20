<template>
  <view class="page">
    <view class="nav"><text class="back" @click="back">‹</text><text>{{ sign.name || '星座' }}</text><text class="act" @click="setMine">设为我的</text></view>
    <view class="hero">
      <text class="sym">{{ sign.symbol }}</text>
      <text class="name">{{ sign.name }} {{ sign.enName }}</text>
      <text class="meta">{{ sign.dates }} · {{ sign.element }}象 · {{ sign.ruler }}</text>
    </view>
    <view class="tabs">
      <text v-for="t in tabs" :key="t.id" :class="{ on: tab === t.id }" @click="tab = t.id">{{ t.name }}</text>
    </view>
    <view v-if="tab === 'today'" class="card">
      <text class="scoreline">综合 {{ fortune.overall || '-' }} 分</text>
      <text class="p">{{ fortune.summary }}</text>
      <text class="p">爱情：{{ fortune.loveText }}</text>
      <text class="p">事业：{{ fortune.careerText }}</text>
      <text class="p">财富：{{ fortune.wealthText }}</text>
      <text class="p">健康：{{ fortune.healthText }}</text>
      <text class="tip">建议：{{ fortune.advice }}</text>
    </view>
    <view v-else class="card">
      <text class="p">{{ body }}</text>
    </view>
  </view>
</template>
<script setup>
import { computed, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { api, setMySign } from '../../utils/api'
const sign = ref({})
const fortune = ref({})
const tab = ref('today')
const tabs = [
  { id: 'today', name: '今日' },
  { id: 'personality', name: '性格' },
  { id: 'love', name: '恋爱' },
  { id: 'origin', name: '起源' },
]
const body = computed(() => {
  if (tab.value === 'personality') return sign.value.personality
  if (tab.value === 'love') return `${sign.value.love}\n\n事业：${sign.value.career}`
  if (tab.value === 'origin') return sign.value.origin
  return ''
})
function back() { uni.navigateBack() }
function setMine() { if (sign.value.id) { setMySign(sign.value.id); uni.showToast({ title: '已设为我的星座', icon: 'none' }) } }
onLoad(async (q) => {
  try {
    sign.value = await api.sign(q.id)
    fortune.value = await api.fortune(q.id)
  } catch (e) { uni.showToast({ title: e.message || '加载失败', icon: 'none' }) }
})
</script>
<style scoped>
.page{min-height:100vh;padding:12rpx 28rpx 80rpx;box-sizing:border-box;background:#f6f7f8}
.nav{height:88rpx;display:grid;grid-template-columns:1fr 2fr 1fr;align-items:center;text-align:center;color:#3d3d46;font-weight:740}
.back{text-align:left;font-size:56rpx}.act{text-align:right;color:#62c7c9;font-size:22rpx}
.hero{text-align:center;padding:20rpx 0 8rpx}.sym{display:block;font-size:88rpx}.name{display:block;margin-top:8rpx;font-size:36rpx;font-weight:860;color:#3d3d46}.meta{display:block;margin-top:8rpx;color:#999999}
.tabs{margin:24rpx 0;display:flex;gap:12rpx}.tabs text{flex:1;text-align:center;padding:14rpx 0;border-radius:999rpx;background:#ffffff;color:#999999;font-size:22rpx}
.tabs .on{background:#62c7c9;color:#3d3d46fff;font-weight:760}
.card{padding:28rpx;border-radius:24rpx;background:#ffffff}.scoreline{display:block;color:#62c7c9;font-weight:800;margin-bottom:16rpx}
.p{display:block;margin-bottom:16rpx;line-height:1.75;color:#555555;font-size:27rpx;white-space:pre-wrap}
.tip{display:block;color:#62c7c9;font-size:24rpx}
</style>
