<template>
  <view class="page">
    <text class="back" @tap="back">‹</text>

    <!-- 银行横幅（还原 produce/088ed6d6） -->
    <view class="banner">
      <view class="logo">{{ bankInitial }}</view>
      <text class="bank-name">{{ bankName }}</text>
    </view>

    <view class="field">
      <text class="label">手机号</text>
      <input class="value" v-model="mobile" placeholder="请输入银行预留手机号" />
    </view>
    <view class="divider" />

    <view class="btn" @tap="next">下一步</view>
  </view>
</template>

<script setup>
  import { ref, computed } from 'vue';
  import { onLoad } from '@dcloudio/uni-app';
  import { getPhotoUser } from '@/sheep/request/photo';

  const bankName = ref('中国建设银行');
  const mobile = ref('');

  onLoad((q) => {
    if (q?.bank) bankName.value = decodeURIComponent(q.bank);
    // 默认展示登录用户脱敏手机号，可编辑
    const m = getPhotoUser()?.mobile || '';
    mobile.value = m && m.length >= 7 ? `${m.slice(0, 3)} **** ${m.slice(-4)}` : m;
  });

  const bankInitial = computed(() => bankName.value.replace(/^中国/, '').slice(0, 1) || '建');

  function back() {
    uni.navigateBack();
  }
  function next() {
    // 仍为脱敏值则取登录手机号；用户改过则取其输入
    const real = mobile.value.includes('*')
      ? getPhotoUser()?.mobile || ''
      : mobile.value.replace(/\s/g, '');
    if (!real) {
      uni.showToast({ title: '请输入银行预留手机号', icon: 'none' });
      return;
    }
    uni.setStorageSync('zjz_pay_realname', {
      ...(uni.getStorageSync('zjz_pay_realname') || {}),
      mobile: real,
    });
    uni.navigateTo({ url: '/pages/zjz/pay/confirm' });
  }
</script>

<style lang="scss" scoped>
  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    background: #fff;
    box-sizing: border-box;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
  }
  .back {
    display: block;
    padding: 100rpx 24rpx 24rpx;
    font-size: 56rpx;
    color: #333;
    line-height: 1;
  }
  .banner {
    height: 360rpx;
    background: linear-gradient(160deg, #4a90d9 0%, #2f6fc4 60%, #2563b8 100%);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
  }
  .logo {
    width: 120rpx;
    height: 120rpx;
    border-radius: 50%;
    background: #fff;
    color: #2563b8;
    font-size: 48rpx;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .bank-name {
    margin-top: 20rpx;
    color: #fff;
    font-size: 32rpx;
    letter-spacing: 2rpx;
  }
  .field {
    display: flex;
    align-items: center;
    gap: 40rpx;
    padding: 40rpx 32rpx;
  }
  .label {
    font-size: 30rpx;
    color: #333;
  }
  .value {
    flex: 1;
    font-size: 30rpx;
    color: #333;
    letter-spacing: 2rpx;
  }
  .divider {
    margin: 0 32rpx;
    height: 1rpx;
    background: #f0f0f0;
  }
  .btn {
    margin: 48rpx 32rpx;
    height: 88rpx;
    line-height: 88rpx;
    text-align: center;
    background: #4a90d9;
    color: #fff;
    border-radius: 8rpx;
    font-size: 32rpx;
  }
</style>
