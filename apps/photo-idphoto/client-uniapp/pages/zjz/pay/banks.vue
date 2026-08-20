<template>
  <view class="page">
    <view class="card">
      <text class="hint">免输卡号 快速添加</text>
      <view v-for="b in banks" :key="b.id" class="row">
        <view class="left">
          <view class="logo" :style="{ background: b.color }">{{ b.name.slice(0, 1) }}</view>
          <text class="name">{{ b.name }}</text>
        </view>
        <view class="sel" @tap="select(b)">选择</view>
      </view>
    </view>
  </view>
</template>

<script setup>
  import { ref, onMounted } from 'vue';
  import { banks as fallback } from '../common/mock.js';
  import { zjzPay } from '@/sheep/api/zjz';

  const banks = ref(fallback);

  onMounted(async () => {
    try {
      const list = await zjzPay.banks();
      if (Array.isArray(list) && list.length) banks.value = list;
    } catch (e) {
      console.warn('banks fallback', e);
    }
  });

  function select(b) {
    uni.setStorageSync('zjz_pay_bank', { id: b.id || b.code, name: b.name });
    uni.navigateTo({
      url: `/pages/zjz/pay/realname?bank=${encodeURIComponent(b.name)}&id=${b.id || b.code}`,
    });
  }
</script>

<style lang="scss" scoped>
  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    background: #f5f5f5;
    padding: 24rpx;
    box-sizing: border-box;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
  }
  .card {
    background: #fff;
    border-radius: 20rpx;
    padding: 8rpx 0;
  }
  .hint {
    display: block;
    padding: 28rpx 28rpx 12rpx;
    color: #111;
    font-size: 30rpx;
    font-weight: 700;
  }
  .row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 22rpx 28rpx;
  }
  .left {
    display: flex;
    align-items: center;
    gap: 20rpx;
  }
  .logo {
    width: 64rpx;
    height: 64rpx;
    border-radius: 50%;
    color: #fff;
    font-size: 26rpx;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .name {
    font-size: 28rpx;
  }
  .sel {
    padding: 10rpx 28rpx;
    background: #4F46E5;
    color: #fff;
    border-radius: 12rpx;
    font-size: 24rpx;
  }
</style>
