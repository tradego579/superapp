<template>
  <view class="page">
    <view class="nav" :style="{ paddingTop: statusBarH + 'px' }">
      <text class="back" @tap="back">‹</text>
      <text class="nav-title">支付结果</text>
      <view class="nav-r" />
    </view>

    <view class="body">
      <view class="ico" :class="status">
        <text v-if="status === 'paid'" class="ri-checkbox-circle-fill" />
        <text v-else-if="status === 'failed'" class="ri-close-circle-fill" />
        <text v-else class="ri-loader-4-line spin" />
      </view>
      <text class="title">{{ title }}</text>
      <text class="desc">{{ desc }}</text>
      <view v-if="orderNo" class="meta">订单号 {{ orderNo }}</view>
      <view class="cta" @tap="primaryAction">{{ cta }}</view>
      <text v-if="status === 'pending'" class="link" @tap="poll">我已支付，刷新状态</text>
    </view>
  </view>
</template>

<script setup>
  import { ref, computed, onUnmounted } from 'vue';
  import { onLoad } from '@dcloudio/uni-app';
  import { zjzOrder, refreshVipToStorage } from '@/sheep/api/zjz';
  import { getPhotoToken } from '@/sheep/request/photo';

  const statusBarH = ref(20);
  const status = ref('pending');
  const orderNo = ref('');
  const orderId = ref('');
  const tries = ref(0);
  let timer = null;

  const title = computed(() => {
    if (status.value === 'paid') return '开通成功';
    if (status.value === 'failed') return '未完成支付';
    return '正在确认支付';
  });
  const desc = computed(() => {
    if (status.value === 'paid') return '会员特权已开启，可以去制作证件照了';
    if (status.value === 'failed') return '未查询到成功付款，可返回重新开通';
    return '支付成功后会自动开通 VIP，请稍候';
  });
  const cta = computed(() => {
    if (status.value === 'paid') return '去使用';
    if (status.value === 'failed') return '重新开通';
    return '返回首页';
  });

  onLoad((q) => {
    try {
      statusBarH.value = uni.getSystemInfoSync().statusBarHeight || 20;
    } catch (e) { /* ignore */ }
    const pending = uni.getStorageSync('zjz_pending_order') || {};
    orderNo.value = (q && q.orderNo) || pending.orderNo || '';
    orderId.value = pending.id || orderNo.value;
    if (!getPhotoToken()) {
      uni.redirectTo({ url: '/pages/zjz/auth/login' });
      return;
    }
    poll();
  });

  onUnmounted(() => {
    if (timer) clearTimeout(timer);
  });

  async function poll() {
    if (!orderId.value && !orderNo.value) {
      status.value = 'failed';
      return;
    }
    tries.value += 1;
    try {
      const key = orderNo.value || orderId.value;
      const data = await zjzOrder.sync(key);
      if (data?.status === 'paid' || data?.isVip) {
        status.value = 'paid';
        uni.setStorageSync('zjz_pay_success', 1);
        uni.removeStorageSync('zjz_pending_order');
        await refreshVipToStorage().catch(() => null);
        return;
      }
    } catch (e) {
      console.warn('pay result', e);
    }
    if (tries.value >= 12) {
      status.value = 'failed';
      return;
    }
    timer = setTimeout(poll, 1500);
  }

  function back() {
    uni.switchTab({ url: '/pages/zjz/user/index' });
  }

  function primaryAction() {
    if (status.value === 'paid') {
      uni.switchTab({ url: '/pages/zjz/home/index' });
      return;
    }
    if (status.value === 'failed') {
      uni.redirectTo({ url: '/pages/zjz/member/plans' });
      return;
    }
    uni.switchTab({ url: '/pages/zjz/home/index' });
  }
</script>

<style lang="scss" scoped>
  @import '../common/theme.scss';

  .page {
    min-height: 100vh;
    background: $bg;
  }
  .nav {
    background: $card;
    border-bottom: 1rpx solid $border;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16rpx 24rpx 20rpx;
  }
  .back {
    width: 56rpx;
    font-size: 48rpx;
    color: $text;
    line-height: 1;
  }
  .nav-title {
    font-size: 32rpx;
    font-weight: 700;
    color: $text;
  }
  .nav-r {
    width: 56rpx;
  }
  .body {
    padding: 120rpx 48rpx 0;
    text-align: center;
  }
  .ico {
    width: 120rpx;
    height: 120rpx;
    margin: 0 auto 28rpx;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 72rpx;
    background: $primary-soft;
    color: $primary;
    &.paid {
      background: #e8f8ee;
      color: $success;
    }
    &.failed {
      background: #ffecec;
      color: $danger;
    }
  }
  .spin {
    animation: spin 1s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  .title {
    display: block;
    font-size: 40rpx;
    font-weight: 700;
    color: $text;
  }
  .desc {
    display: block;
    margin-top: 16rpx;
    font-size: 26rpx;
    color: $muted;
    line-height: 1.5;
  }
  .meta {
    margin-top: 24rpx;
    font-size: 22rpx;
    color: $light;
  }
  .cta {
    margin-top: 64rpx;
    height: 88rpx;
    line-height: 88rpx;
    background: $primary;
    color: #fff;
    border-radius: 22rpx;
    font-size: 30rpx;
    font-weight: 600;
  }
  .link {
    display: block;
    margin-top: 28rpx;
    font-size: 24rpx;
    color: $primary;
  }
</style>
