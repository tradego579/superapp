<template>
  <view class="page">
    <view class="nav"><text class="back" @click="back">‹</text><text>星座配对</text><text></text></view>
    <text class="lead">测你和恋人之间的爱情指数</text>
    <view class="pickers">
      <view class="col">
        <text class="lab">我</text>
        <view v-for="s in signs" :key="'a'+s.id" class="opt" :class="{ on: a === s.id }" @click="a = s.id">{{ s.symbol }} {{ s.name }}</view>
      </view>
      <view class="col">
        <text class="lab">对方</text>
        <view v-for="s in signs" :key="'b'+s.id" class="opt" :class="{ on: b === s.id }" @click="b = s.id">{{ s.symbol }} {{ s.name }}</view>
      </view>
    </view>
    <button class="cta" @click="run">开始配对</button>
    <view v-if="result" class="card">
      <text class="score">{{ result.score }}</text>
      <text class="ttl">{{ result.title }}</text>
      <text class="body">{{ result.body }}</text>
      <text v-for="(t, i) in result.tips || []" :key="i" class="tip">{{ t }}</text>
    </view>
  </view>
</template>
<script setup>
import { onMounted, ref } from 'vue'
import { api, mySignId } from '../../utils/api'
const signs = ref([])
const a = ref(mySignId())
const b = ref('leo')
const result = ref(null)
function back() { uni.navigateBack() }
async function run() {
  try { result.value = await api.match(a.value, b.value) } catch (e) { uni.showToast({ title: e.message || '失败', icon: 'none' }) }
}
onMounted(async () => {
  try { signs.value = (await api.signs())?.list || [] } catch (e) { uni.showToast({ title: e.message || '加载失败', icon: 'none' }) }
})
</script>
<style scoped>
.page{min-height:100vh;padding:12rpx 28rpx 80rpx;box-sizing:border-box;background:#f6f7f8}
.nav{height:88rpx;display:grid;grid-template-columns:1fr 2fr 1fr;align-items:center;text-align:center;color:#3d3d46;font-weight:740}
.back{text-align:left;font-size:56rpx}.lead{display:block;margin:8rpx 0 20rpx;color:#999999}
.pickers{display:grid;grid-template-columns:1fr 1fr;gap:16rpx;max-height:620rpx;overflow:hidden}
.col{overflow:auto;max-height:620rpx}.lab{display:block;margin-bottom:10rpx;color:#62c7c9;font-weight:740}
.opt{padding:14rpx 12rpx;margin-bottom:8rpx;border-radius:14rpx;background:#ffffff;color:#555555;font-size:24rpx}
.opt.on{background:#62c7c9;color:#3d3d46fff}
.cta{margin-top:24rpx;height:88rpx;line-height:88rpx;border:0;border-radius:44rpx;background:#62c7c9;color:#3d3d46fff;font-weight:800}
.cta:after{border:0}
.card{margin-top:24rpx;padding:32rpx;border-radius:24rpx;background:#ffffff;text-align:center}
.score{display:block;font-size:72rpx;font-weight:900;color:#62c7c9}.ttl{display:block;margin:8rpx 0 16rpx;color:#3d3d46;font-size:32rpx;font-weight:800}
.body{display:block;text-align:left;line-height:1.7;color:#555555}.tip{display:block;margin-top:12rpx;text-align:left;color:#777777;font-size:24rpx}
</style>
