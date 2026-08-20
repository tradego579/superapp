<template>
  <view class="page">
    <view class="intro">
      <text class="eyebrow">WISHES</text>
      <text class="title">祈 愿 录</text>
      <text class="sub">一念一愿，皆有所寄</text>
    </view>

    <view v-if="!list.length" class="empty">
      <view class="empty-mark">愿</view>
      <text class="empty-title">此处尚无心愿</text>
      <text class="empty-copy">点一柱香，写下第一句祈愿</text>
      <button class="btn" @click="goCreate">去祈愿</button>
    </view>

    <view v-for="w in list" :key="w.id" class="card">
      <view class="row">
        <text class="scene">{{ sceneLabel(w.scene) }}</text>
        <text class="time">{{ formatTime(w.createdAt) }}</text>
      </view>
      <text class="content">{{ w.content }}</text>
      <view class="card-foot"><view class="line"></view><text class="name">{{ w.incenseName }}</text></view>
    </view>
    <button v-if="list.length" class="float-add" @click="goCreate">＋</button>
  </view>
</template>

<script setup>
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { api } from '../../utils/api'

const list = ref([])

const sceneMap = {
  wish: '祈福许愿',
  memorial: '思念缅怀',
  focus: '专注静心',
  gratitude: '感恩知足',
}

function sceneLabel(s) {
  return sceneMap[s] || s || '祈福'
}

function formatTime(t) {
  if (!t) return ''
  const d = new Date(t)
  const pad = (n) => `${n}`.padStart(2, '0')
  return `${d.getMonth() + 1}/${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

async function load() {
  try {
    const data = await api.listWishes()
    list.value = data?.list || []
  } catch (e) {
    uni.showToast({ title: e.message || '加载失败', icon: 'none' })
  }
}

function goCreate() {
  uni.navigateTo({ url: '/pages/wish/create' })
}

onShow(load)
</script>

<style scoped>
.page {
  min-height: 100vh;
  padding: 54rpx 36rpx 120rpx;
  background: #000;
  box-sizing: border-box;
}
.intro { text-align: center; margin: 20rpx 0 62rpx; }
.eyebrow { display: block; color: #6f6255; font: 18rpx/1.4 Georgia, serif; letter-spacing: .28em; margin-bottom: 16rpx; }
.title { display: block; font-size: 34rpx; color: #fff; letter-spacing: .42em; transform: translateX(.21em); }
.sub { display: block; margin-top: 16rpx; color: #686868; font-size: 22rpx; }
.empty {
  margin-top: 100rpx;
  text-align: center;
  color: #666;
  display: flex;
  flex-direction: column;
  gap: 28rpx;
  align-items: center;
}
.empty-mark { width: 112rpx; height: 112rpx; border: 1rpx solid #4a3d31; color: #a78b6b; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 36rpx; margin-bottom: 18rpx; }
.empty-title { color: #d6d0c9; font-size: 27rpx; }
.empty-copy { color: #555; font-size: 22rpx; }
.card {
  background: #0a0a0a;
  border: 1rpx solid #24201c;
  border-radius: 22rpx;
  padding: 30rpx;
  margin-bottom: 22rpx;
}
.row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 12rpx;
}
.name { color: #67605a; font-size: 20rpx; }
.time { color: #504a45; font-size: 20rpx; }
.content {
  color: #d9d4ce;
  font-size: 28rpx;
  line-height: 1.8;
  display: block;
  margin-bottom: 12rpx;
}
.scene { color: #a78b6b; font-size: 21rpx; letter-spacing: .1em; }
.card-foot { display: flex; align-items: center; gap: 14rpx; }
.line { width: 30rpx; height: 1rpx; background: #5d4a38; }
.btn {
  background: linear-gradient(135deg, #d2b28a, #a98560);
  color: #16110d;
  border-radius: 999rpx;
  border: none;
  padding: 0 48rpx;
}
.float-add { position: fixed; right: 34rpx; bottom: 145rpx; width: 92rpx; height: 92rpx; padding: 0; line-height: 92rpx; border-radius: 50%; background: linear-gradient(135deg, #d2b28a, #a98560); color: #17110c; font-size: 42rpx; box-shadow: 0 12rpx 38rpx rgba(169,133,96,.2); }
.btn::after { border: none; }
</style>
