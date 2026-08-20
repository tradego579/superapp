<template>
  <view class="page">
    <view class="nav"><text class="back" @click="back">‹</text><text>{{ quiz.name || '心理测试' }}</text><text></text></view>
    <view v-if="!done">
      <text class="intro">{{ quiz.intro }}</text>
      <text class="progress">{{ step + 1 }} / {{ questions.length || 0 }}</text>
      <text class="q">{{ currentText }}</text>
      <view v-for="(o, i) in currentOptions" :key="i" class="opt" @click="choose(i)">{{ o.text }}</view>
    </view>
    <view v-else class="card">
      <text class="score">{{ result.score }}</text>
      <text class="ttl">{{ result.title }}</text>
      <text class="body">{{ result.body }}</text>
      <button class="cta" @click="again">再测一次</button>
    </view>
  </view>
</template>
<script setup>
import { computed, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { api } from '../../utils/api'
const quiz = ref({})
const questions = ref([])
const answers = ref([])
const step = ref(0)
const done = ref(false)
const result = ref({})
const current = computed(() => questions.value[step.value])
const currentText = computed(() => {
  const c = current.value
  return c ? c.text : ''
})
const currentOptions = computed(() => {
  const c = current.value
  return (c && c.options) || []
})
function back() { uni.navigateBack() }
async function choose(i) {
  answers.value[step.value] = i
  if (step.value < questions.value.length - 1) { step.value += 1; return }
  try {
    result.value = await api.submitTest(quiz.value.id, answers.value)
    done.value = true
  } catch (e) { uni.showToast({ title: e.message || '提交失败', icon: 'none' }) }
}
function again() { answers.value = []; step.value = 0; done.value = false; result.value = {} }
onLoad(async (q) => {
  try {
    const data = await api.test(q.id)
    quiz.value = data
    questions.value = data.questions || []
  } catch (e) { uni.showToast({ title: e.message || '加载失败', icon: 'none' }) }
})
</script>
<style scoped>
.page{min-height:100vh;padding:12rpx 28rpx 80rpx;box-sizing:border-box;background:#f6f7f8}
.nav{height:88rpx;display:grid;grid-template-columns:1fr 3fr 1fr;align-items:center;text-align:center;color:#3d3d46;font-weight:740}
.back{text-align:left;font-size:56rpx}.intro{display:block;color:#999999;margin-bottom:12rpx}
.progress{display:block;color:#62c7c9;margin-bottom:24rpx}.q{display:block;font-size:34rpx;font-weight:800;color:#3d3d46;line-height:1.5;margin-bottom:28rpx}
.opt{margin-bottom:16rpx;padding:26rpx;border-radius:20rpx;background:#ffffff;color:#555555;font-size:28rpx}
.card{margin-top:24rpx;padding:36rpx;border-radius:24rpx;background:#ffffff;text-align:center}
.score{display:block;font-size:64rpx;color:#62c7c9;font-weight:900}.ttl{display:block;margin:8rpx 0 16rpx;color:#3d3d46;font-size:34rpx;font-weight:800}
.body{display:block;text-align:left;line-height:1.75;color:#555555}
.cta{margin-top:28rpx;height:84rpx;line-height:84rpx;border:0;border-radius:42rpx;background:#62c7c9;color:#3d3d46fff;font-weight:800}
.cta:after{border:0}
</style>
