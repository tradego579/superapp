<template>
  <view class="page">
    <view class="intro">
      <text class="eyebrow">MOMENT OF PEACE</text>
      <text class="brand">我 的</text>
      <text class="desc">守一份清静，存一念安然</text>
    </view>

    <view class="seal"><text>静</text></view>
    <text class="welcome">今日亦是心安日</text>

    <view class="group">
      <view class="item">
        <view><text class="item-title">静音模式</text><text class="item-sub">沉浸式体验，不受打扰</text></view>
        <switch color="#a98560" :checked="silent" @change="silent = $event.detail.value" />
      </view>
      <view class="divider"></view>
      <view class="item" @click="goWishes">
        <view><text class="item-title">我的祈愿</text><text class="item-sub">查看曾经托付的心愿</text></view>
        <text class="chevron">›</text>
      </view>
    </view>

    <view class="group compact">
      <view class="item"><text class="item-title">应用版本</text><text class="item-value">v0.1.0</text></view>
      <view class="divider"></view>
      <view class="item"><text class="item-title">祈愿身份</text><text class="item-value">{{ shortGuest }}</text></view>
    </view>
    <text class="note">上柱香 · 愿你身体健康，平安喜乐</text>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { api, guestId } from '../../utils/api'

const meta = ref({})
const guest = ref('')
const silent = ref(true)
const shortGuest = computed(() => guest.value ? `${guest.value.slice(0, 6)}…${guest.value.slice(-4)}` : '静心访客')
function goWishes() { uni.switchTab({ url: '/pages/wish/list' }) }

onShow(async () => {
  guest.value = guestId()
  try {
    meta.value = (await api.meta()) || {}
  } catch (_) {}
})
</script>

<style scoped>
.page {
  min-height: 100vh;
  padding: 54rpx 36rpx 100rpx;
  background: #000;
  box-sizing: border-box;
}
.intro { text-align: center; margin: 20rpx 0 58rpx; }
.eyebrow { display: block; color: #6f6255; font: 18rpx/1.4 Georgia, serif; letter-spacing: .28em; margin-bottom: 16rpx; }
.brand { display: block; font-size: 34rpx; color: #fff; letter-spacing: .42em; transform: translateX(.21em); }
.desc { display: block; margin-top: 16rpx; color: #686868; font-size: 22rpx; }
.seal { margin: 0 auto 22rpx; width: 112rpx; height: 112rpx; border-radius: 50%; border: 1rpx solid #594734; color: #b69773; display: flex; align-items: center; justify-content: center; font-size: 38rpx; box-shadow: inset 0 0 30rpx rgba(169,133,96,.08); }
.welcome { display: block; text-align: center; color: #d3cdc6; font-size: 25rpx; margin-bottom: 58rpx; }
.group { background: #0a0a0a; border: 1rpx solid #24201c; border-radius: 22rpx; padding: 0 28rpx; margin-bottom: 24rpx; }
.item { min-height: 104rpx; display: flex; align-items: center; justify-content: space-between; }
.item-title { display: block; color: #d4d0cb; font-size: 25rpx; }
.item-sub { display: block; color: #55514d; font-size: 19rpx; margin-top: 8rpx; }
.item-value { color: #6e655d; font-size: 21rpx; max-width: 300rpx; overflow: hidden; }
.divider { height: 1rpx; background: #1e1c1a; }
.chevron { color: #776654; font-size: 40rpx; font-family: Arial, sans-serif; }
.compact .item { min-height: 88rpx; }
.note {
  display: block;
  margin-top: 50rpx;
  color: #45413d;
  text-align: center;
  font-size: 20rpx;
  letter-spacing: .08em;
}
</style>
