<template>
  <view class="page">
    <view class="card">
      <view class="row">
        <text class="label">宽度 (px)</text>
        <input class="input" type="number" v-model="w" placeholder="如 295" />
      </view>
      <view class="row">
        <text class="label">高度 (px)</text>
        <input class="input" type="number" v-model="h" placeholder="如 413" />
      </view>
    </view>
    <view class="btn" @tap="submit">开始制作</view>
  </view>
</template>

<script setup>
  import { ref } from 'vue';
  import { goMake } from '../common/mock.js';

  const w = ref('');
  const h = ref('');

  function submit() {
    if (!w.value || !h.value) {
      uni.showToast({ title: '请输入宽高', icon: 'none' });
      return;
    }
    goMake({ name: `自定义 ${w.value}x${h.value}` });
  }
</script>

<style lang="scss" scoped>
  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    padding: 24rpx;
    background: #f5f6f8;
    box-sizing: border-box;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
  }
  .card {
    background: #fff;
    border-radius: 16rpx;
    padding: 8rpx 24rpx;
  }
  .row {
    display: flex;
    align-items: center;
    height: 100rpx;
    border-bottom: 1rpx solid #f0f0f0;
  }
  .row:last-child {
    border-bottom: none;
  }
  .label {
    width: 200rpx;
    color: #666;
  }
  .input {
    flex: 1;
    text-align: right;
  }
  .btn {
    margin-top: 48rpx;
    height: 88rpx;
    line-height: 88rpx;
    text-align: center;
    background: #4F46E5;
    color: #fff;
    border-radius: 16rpx;
    font-size: 30rpx;
  }
</style>
