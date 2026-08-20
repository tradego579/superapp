<template>
  <view class="page">
    <view class="intro">
      <text class="eyebrow">WRITE A WISH</text>
      <text class="title">写 下 心 愿</text>
      <text class="sub">心诚则灵 · 所愿皆有回响</text>
    </view>

    <view class="field">
      <text class="label">选择香火</text>
      <picker :range="typeNames" @change="onPick">
        <view class="picker"><text>{{ currentName || '请选择' }}</text><text class="arrow">⌄</text></view>
      </picker>
    </view>

    <view class="field">
      <text class="label">心愿笺</text>
      <textarea
        v-model="content"
        class="textarea"
        maxlength="200"
        placeholder="愿家人平安，万事顺遂..."
        placeholder-class="ph"
      />
      <text class="count">{{ content.length }}/200</text>
    </view>

    <text class="privacy">心愿仅保存在你的祈愿记录中</text>
    <button class="btn" :disabled="submitting" @click="submit">{{ submitting ? '正在托付…' : '点香祈愿' }}</button>
  </view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { api } from '../../utils/api'

const types = ref([])
const incenseId = ref('')
const content = ref('')
const submitting = ref(false)

const typeNames = computed(() => types.value.map((t) => t.name))
const currentName = computed(() => types.value.find((t) => t.id === incenseId.value)?.name)

onLoad(async (query) => {
  try {
    const data = await api.types()
    types.value = data?.list || []
    incenseId.value = query?.incenseId || types.value[0]?.id || ''
  } catch (e) {
    uni.showToast({ title: e.message || '加载失败', icon: 'none' })
  }
})

function onPick(e) {
  const t = types.value[Number(e.detail.value)]
  if (t) incenseId.value = t.id
}

async function submit() {
  if (!incenseId.value || !content.value.trim()) {
    uni.showToast({ title: '请选择香火并填写心愿', icon: 'none' })
    return
  }
  submitting.value = true
  try {
    const wish = await api.createWish({
      incenseId: incenseId.value,
      content: content.value.trim(),
    })
    await api.light({ incenseId: incenseId.value, wishId: wish.id })
    uni.showToast({ title: '心愿已托付', icon: 'none' })
    setTimeout(() => {
      uni.switchTab({ url: '/pages/wish/list' })
    }, 500)
  } catch (e) {
    uni.showToast({ title: e.message || '提交失败', icon: 'none' })
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.page {
  min-height: 100vh;
  padding: 54rpx 36rpx 80rpx;
  background: #000;
  box-sizing: border-box;
}
.intro { text-align: center; margin: 20rpx 0 70rpx; }
.eyebrow { display: block; color: #6f6255; font: 18rpx/1.4 Georgia, serif; letter-spacing: .28em; margin-bottom: 16rpx; }
.title {
  font-size: 34rpx;
  color: #fff;
  letter-spacing: .42em;
  transform: translateX(.21em);
  display: block;
  margin-bottom: 16rpx;
}
.sub {
  color: #686868;
  font-size: 22rpx;
  display: block;
  margin-bottom: 40rpx;
}
.field { margin-bottom: 38rpx; }
.label {
  display: block;
  color: #a78b6b;
  font-size: 22rpx;
  letter-spacing: .12em;
  margin-bottom: 16rpx;
}
.picker, .textarea {
  width: 100%;
  background: #0b0b0b;
  border: 1rpx solid #27221d;
  border-radius: 20rpx;
  color: #e7e2dc;
  box-sizing: border-box;
}
.picker { padding: 26rpx 28rpx; display: flex; justify-content: space-between; }
.arrow { color: #866f56; }
.textarea {
  min-height: 300rpx;
  padding: 28rpx;
  font-size: 27rpx;
  line-height: 1.8;
}
.ph { color: #4b4641; }
.count {
  display: block;
  text-align: right;
  color: #57504a;
  font-size: 22rpx;
  margin-top: 8rpx;
}
.btn {
  margin-top: 20rpx;
  height: 84rpx;
  background: linear-gradient(135deg, #d2b28a, #a98560);
  color: #16110d;
  border-radius: 999rpx;
  border: none;
}
.privacy { display: block; text-align: center; color: #494949; font-size: 20rpx; margin-top: 10rpx; }
.btn::after { border: none; }
</style>
