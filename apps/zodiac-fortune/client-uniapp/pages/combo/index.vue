<template>
  <view class="page">
    <view class="nav"><text class="back" @click="back">‹</text><text>星座生肖血型</text><text></text></view>
    <text class="lead">三个角度解析你的性格特点</text>
    <text class="lab">星座</text>
    <view class="wrap">
      <view v-for="s in signs" :key="s.id" class="chip" :class="{ on: signId === s.id }" @click="signId = s.id">{{ s.symbol }} {{ s.name }}</view>
    </view>
    <text class="lab">生肖</text>
    <view class="wrap">
      <view v-for="a in animals" :key="a.id" class="chip" :class="{ on: animalId === a.id }" @click="animalId = a.id">{{ a.name }}</view>
    </view>
    <text class="lab">血型</text>
    <view class="wrap">
      <view v-for="b in bloods" :key="b.id" class="chip" :class="{ on: blood === b.id }" @click="blood = b.id">{{ b.name }}</view>
    </view>
    <button class="cta" @click="run">开始解析</button>
    <view v-if="result" class="card">
      <text class="ttl">{{ result.title }}</text>
      <text class="sum">{{ result.summary }}</text>
      <view v-for="(l, i) in result.layers || []" :key="i" class="layer">
        <text class="ln">{{ l.name }}</text>
        <text class="lt">{{ l.text }}</text>
      </view>
    </view>
  </view>
</template>
<script setup>
import { onMounted, ref } from 'vue'
import { api, mySignId } from '../../utils/api'
const signs = ref([])
const animals = ref([])
const bloods = ref([])
const signId = ref(mySignId())
const animalId = ref('dragon')
const blood = ref('A')
const result = ref(null)
function back() { uni.navigateBack() }
async function run() {
  try { result.value = await api.combo({ signId: signId.value, animalId: animalId.value, blood: blood.value }) }
  catch (e) { uni.showToast({ title: e.message || '失败', icon: 'none' }) }
}
onMounted(async () => {
  try {
    signs.value = (await api.signs())?.list || []
    animals.value = (await api.animals())?.list || []
    bloods.value = (await api.bloods())?.list || []
  } catch (e) { uni.showToast({ title: e.message || '加载失败', icon: 'none' }) }
})
</script>
<style scoped>
.page{min-height:100vh;padding:12rpx 28rpx 80rpx;box-sizing:border-box;background:#f6f7f8}
.nav{height:88rpx;display:grid;grid-template-columns:1fr 3fr 1fr;align-items:center;text-align:center;color:#3d3d46;font-weight:740}
.back{text-align:left;font-size:56rpx}.lead{display:block;color:#999999;margin-bottom:16rpx}
.lab{display:block;margin:18rpx 0 10rpx;color:#62c7c9;font-weight:740}
.wrap{display:flex;flex-wrap:wrap;gap:10rpx}
.chip{padding:12rpx 18rpx;border-radius:999rpx;background:#ffffff;color:#555555;font-size:22rpx}
.chip.on{background:#62c7c9;color:#3d3d46fff}
.cta{margin-top:28rpx;height:88rpx;line-height:88rpx;border:0;border-radius:44rpx;background:#62c7c9;color:#3d3d46fff;font-weight:800}
.cta:after{border:0}
.card{margin-top:24rpx;padding:28rpx;border-radius:24rpx;background:#ffffff}
.ttl{display:block;color:#3d3d46;font-size:32rpx;font-weight:860}.sum{display:block;margin:12rpx 0 20rpx;color:#777777;line-height:1.7}
.layer{margin-bottom:18rpx}.ln{display:block;color:#62c7c9;font-weight:740;margin-bottom:6rpx}.lt{display:block;color:#555555;line-height:1.7;font-size:25rpx}
</style>
