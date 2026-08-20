<template>
  <view class="page">
    <view class="nav"><text class="back" @click="back">‹</text><text>星座排行</text><text></text></view>
    <scroll-view class="chips" scroll-x>
      <view v-for="r in list" :key="r.id" class="chip" :class="{ on: cur === r.id }" @click="cur = r.id">{{ r.title }}</view>
    </scroll-view>
    <text class="sub">{{ currentSubtitle }}</text>
    <view v-for="item in currentItems" :key="item.signId" class="row">
      <text class="rank">{{ item.rank }}</text>
      <text class="name">{{ nameOf(item.signId) }}</text>
      <text class="cmt">{{ item.comment }}</text>
    </view>
  </view>
</template>
<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../../utils/api'
const list = ref([])
const signs = ref([])
const cur = ref('')
const current = computed(() => list.value.find((x) => x.id === cur.value) || list.value[0])
const currentSubtitle = computed(() => {
  const c = current.value
  return c ? c.subtitle : ''
})
const currentItems = computed(() => {
  const c = current.value
  return (c && c.items) || []
})
function back() { uni.navigateBack() }
function nameOf(id) {
  const s = signs.value.find((x) => x.id === id)
  return s ? `${s.symbol} ${s.name}` : id
}
onMounted(async () => {
  try {
    signs.value = (await api.signs())?.list || []
    list.value = (await api.rankings())?.list || []
    cur.value = list.value[0]?.id || ''
  } catch (e) { uni.showToast({ title: e.message || '加载失败', icon: 'none' }) }
})
</script>
<style scoped>
.page{min-height:100vh;padding:12rpx 28rpx 80rpx;box-sizing:border-box;background:#f6f7f8}
.nav{height:88rpx;display:grid;grid-template-columns:1fr 2fr 1fr;align-items:center;text-align:center;color:#3d3d46;font-weight:740}
.back{text-align:left;font-size:56rpx}
.chips{white-space:nowrap;margin:8rpx 0 16rpx}.chip{display:inline-flex;margin-right:12rpx;padding:12rpx 22rpx;border-radius:999rpx;background:#ffffff;color:#555555;font-size:22rpx}
.chip.on{background:#62c7c9;color:#3d3d46fff}
.sub{display:block;margin-bottom:18rpx;color:#999999}
.row{display:grid;grid-template-columns:70rpx 180rpx 1fr;gap:12rpx;align-items:center;padding:22rpx 8rpx;border-bottom:1rpx solid #eeeeee}
.rank{color:#62c7c9;font-size:32rpx;font-weight:860}.name{color:#3d3d46;font-weight:740}.cmt{color:#777777;font-size:22rpx}
</style>
