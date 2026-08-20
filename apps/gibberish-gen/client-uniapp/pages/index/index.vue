<template>
  <view class="page">
    <view class="topbar"><text class="icon" @click="history">☰</text><text class="title">语录</text><text class="icon" @click="searching = !searching">⌕</text></view>
    <view v-if="searching" class="search"><input v-model="keyword" placeholder="搜索你想要的文案" confirm-type="search" /><text>搜索</text></view>
    <view class="grid">
      <view v-for="(c, i) in filtered" :key="c.id" class="tile" @click="open(c)">
        <view class="art"><image :src="`/static/generated/category-${i % 6 + 1}.png`" mode="aspectFill" /></view>
        <text class="name">{{ c.name }}</text>
      </view>
    </view>
    <view v-if="!filtered.length" class="empty">没有找到相关语录</view>
  </view>
</template>
<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../../utils/api'
const list = ref([]); const keyword = ref(''); const searching = ref(false)
const filtered = computed(() => list.value.filter(x => x.kind !== 'meme' && (!keyword.value || `${x.name}${x.hint}`.includes(keyword.value))))
function open(c) { uni.navigateTo({ url: `/pages/gen/index?id=${c.id}&name=${encodeURIComponent(c.name)}` }) }
function history() { uni.navigateTo({ url: '/pages/mine/index' }) }
onMounted(async () => { try { list.value = (await api.categories())?.list || [] } catch (e) { uni.showToast({ title: e.message || '加载失败', icon: 'none' }) } })
</script>
<style scoped>
.page{min-height:100vh;padding:20rpx 28rpx 150rpx;box-sizing:border-box;background:#fff}.topbar{height:94rpx;display:grid;grid-template-columns:1fr 2fr 1fr;align-items:center}.title{text-align:center;font-size:34rpx;font-weight:700;color:#333}.icon{font-size:40rpx;color:#555}.icon:last-child{text-align:right;font-size:48rpx}.search{height:76rpx;margin:0 0 24rpx;padding:0 12rpx 0 26rpx;border-radius:38rpx;background:#f6f6f6;display:flex;align-items:center}.search input{flex:1;font-size:25rpx}.search text{padding:13rpx 25rpx;border-radius:28rpx;background:#ffd643;font-size:23rpx;font-weight:700}.grid{display:grid;grid-template-columns:repeat(3,1fr);gap:28rpx 18rpx}.tile{text-align:center}.art{height:176rpx;border-radius:8rpx;overflow:hidden;background:#fff7d6;box-shadow:0 5rpx 16rpx rgba(64,52,12,.08)}.art image{width:100%;height:100%}.name{display:block;margin-top:12rpx;font-size:24rpx;color:#555;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.empty{text-align:center;padding:100rpx 0;color:#aaa}
</style>
