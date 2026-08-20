<template>
  <view class="page">
    <view class="vip-card">
      <view class="vip-top">
        <view class="vip-left">
          <text class="crown ri-vip-crown-2-line" />
          <text class="vip-name">{{ isVip ? (sub?.planName || '月卡VIP') : '未开通' }}</text>
        </view>
        <text class="status" :class="{ on: isVip }">{{ isVip ? '生效中' : '未激活' }}</text>
      </view>

      <template v-if="isVip && sub">
        <view class="row"><text class="k">到期时间</text><text class="v">{{ sub.expireAt || sub.expire || '-' }}</text></view>
        <view class="row">
          <text class="k">自动续费</text>
          <switch :checked="autoRenew" color="#D4AF37" @change="onRenewChange" />
        </view>
        <view class="row"><text class="k">下次扣费</text><text class="v">¥{{ sub.renewAmount || '16.9' }}</text></view>
      </template>
      <text v-else class="tip">开通VIP享受无限制作和高清下载</text>

      <view class="cta" :class="{ light: isVip }" @tap="goPlans">
        {{ isVip ? '续费 / 升级套餐' : '开通VIP' }} ›
      </view>
    </view>

    <view class="section">
      <text class="sec-title">订阅设置</text>
      <view class="card">
        <view class="menu-row">
          <text class="m-ico ri-notification-3-line" />
          <text class="m-label">到期提醒</text>
          <switch :checked="remind" color="#4F46E5" @change="onRemindChange" />
        </view>
        <view class="menu-row border" @tap="goBanks">
          <text class="m-ico ri-bank-card-line" />
          <text class="m-label">支付方式</text>
          <text class="m-extra">银行卡 ›</text>
        </view>
        <view
          v-if="sub && sub.status !== 'cancelled'"
          class="menu-row border danger"
          @tap="cancel"
        >
          <text class="m-ico ri-error-warning-line" />
          <text class="m-label">取消订阅</text>
          <text class="chev">›</text>
        </view>
      </view>
    </view>

    <view class="section">
      <text class="sec-title">订阅记录</text>
      <view v-if="!orders.length" class="card empty">暂无订阅记录</view>
      <view v-else class="card">
        <view v-for="(o, i) in orders" :key="o.id" class="order" :class="{ border: i > 0 }">
          <view class="order-top">
            <text class="order-name">{{ o.plan }}</text>
            <text class="order-status" :class="{ on: o.status === 'active' }">{{
              o.status === 'active' ? '生效中' : '已过期'
            }}</text>
          </view>
          <view class="order-meta">
            <text>{{ o.date }}</text>
            <text class="amt">{{ o.amount }}</text>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup>
  import { ref, computed, onMounted } from 'vue';
  import { zjzMember, zjzOrder, refreshVipToStorage } from '@/sheep/api/zjz';
  import { getPhotoUser } from '@/sheep/request/photo';

  const sub = ref(null);
  const autoRenew = ref(true);
  const remind = ref(true);
  const orders = ref([]);

  const isVip = computed(() => !!getPhotoUser()?.isVip || sub.value?.status === 'active' || sub.value?.status === 'trial');

  onMounted(async () => {
    try {
      const [subscription, orderList] = await Promise.all([
        zjzMember.subscription().catch(() => null),
        zjzOrder.list().catch(() => []),
      ]);
      sub.value = subscription;
      if (sub.value) {
        autoRenew.value = sub.value.status !== 'cancelled';
      }
      if (Array.isArray(orderList) && orderList.length) {
        orders.value = orderList;
      }
    } catch (e) {
      console.error(e);
    }
  });

  function goPlans() {
    uni.navigateTo({ url: '/pages/zjz/member/plans' });
  }
  function goBanks() {
    uni.navigateTo({ url: '/pages/zjz/pay/banks' });
  }
  function onRenewChange(e) {
    autoRenew.value = e.detail.value;
    if (!e.detail.value) {
      uni.showToast({ title: '可在下方取消订阅', icon: 'none' });
    }
  }
  function onRemindChange(e) {
    remind.value = e.detail.value;
  }
  function cancel() {
    uni.showModal({
      title: '取消订阅',
      content: '取消后到期将不再自动续费，确认取消？',
      success: async (res) => {
        if (!res.confirm) return;
        try {
          await zjzMember.cancel();
          await refreshVipToStorage();
          sub.value = { ...(sub.value || {}), status: 'cancelled' };
          autoRenew.value = false;
          uni.showToast({ title: '已取消订阅', icon: 'none' });
        } catch (e) {
          console.error(e);
        }
      },
    });
  }
</script>

<style lang="scss" scoped>
  @import '../common/theme.scss';

  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    background: $bg;
    padding: 32rpx;
    box-sizing: border-box;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
  }
  .vip-card {
    background: $vip;
    border-radius: $radius;
    padding: 40rpx;
    margin-bottom: 32rpx;
  }
  .vip-top {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 28rpx;
  }
  .vip-left {
    display: flex;
    align-items: center;
    gap: 12rpx;
  }
  .crown {
    font-size: 36rpx;
    color: $vip-fg;
  }
  .vip-name {
    font-size: 28rpx;
    font-weight: 700;
    color: $vip-fg;
  }
  .status {
    font-size: 20rpx;
    padding: 6rpx 16rpx;
    border-radius: 999rpx;
    background: rgba(255, 255, 255, 0.1);
    color: rgba(255, 255, 255, 0.5);
    &.on {
      background: rgba(52, 199, 89, 0.2);
      color: $success;
    }
  }
  .row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 14rpx 0;
  }
  .k {
    font-size: 24rpx;
    color: rgba(212, 175, 55, 0.6);
  }
  .v {
    font-size: 28rpx;
    color: $vip-fg;
    font-weight: 500;
  }
  .tip {
    display: block;
    font-size: 24rpx;
    color: rgba(212, 175, 55, 0.5);
    margin-bottom: 16rpx;
  }
  .cta {
    margin-top: 24rpx;
    height: 80rpx;
    line-height: 80rpx;
    text-align: center;
    border-radius: 20rpx;
    background: $vip-fg;
    color: $vip;
    font-size: 28rpx;
    font-weight: 600;
    &.light {
      background: $vip-light;
      color: $vip-fg;
      border: 1rpx solid rgba(212, 175, 55, 0.2);
    }
  }
  .section {
    margin-bottom: 32rpx;
  }
  .sec-title {
    display: block;
    font-size: 28rpx;
    font-weight: 700;
    color: $text;
    margin-bottom: 16rpx;
  }
  .card {
    background: $card;
    border-radius: $radius;
    overflow: hidden;
  }
  .menu-row {
    display: flex;
    align-items: center;
    gap: 20rpx;
    padding: 28rpx 32rpx;
    &.border {
      border-top: 1rpx solid $border;
    }
    &.danger .m-label {
      color: $danger;
    }
  }
  .m-ico {
    font-size: 28rpx;
  }
  .m-label {
    flex: 1;
    font-size: 28rpx;
    color: $text;
  }
  .m-extra {
    font-size: 26rpx;
    color: $muted;
  }
  .chev {
    color: $light;
    font-size: 32rpx;
  }
  .empty {
    padding: 40rpx;
    text-align: center;
    color: $muted;
    font-size: 26rpx;
  }
  .order {
    padding: 28rpx 32rpx;
    &.border {
      border-top: 1rpx solid $border;
    }
  }
  .order-top {
    display: flex;
    justify-content: space-between;
    margin-bottom: 8rpx;
  }
  .order-name {
    font-size: 28rpx;
    font-weight: 600;
    color: $text;
  }
  .order-status {
    font-size: 22rpx;
    color: $muted;
    &.on {
      color: $success;
    }
  }
  .order-meta {
    display: flex;
    justify-content: space-between;
    font-size: 24rpx;
    color: $muted;
  }
  .amt {
    color: $text;
    font-weight: 600;
  }
</style>
