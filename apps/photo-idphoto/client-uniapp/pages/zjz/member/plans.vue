<template>
  <view class="page">
    <view class="nav" :style="{ paddingTop: statusBarH + 'px' }">
      <text class="back" @tap="back">‹</text>
      <text class="nav-title"><text class="ri-vip-crown-2-line" /> VIP会员</text>
      <view class="nav-r" />
    </view>

    <scroll-view scroll-y class="scroll" :show-scrollbar="false">
      <view class="vip-hero">
        <view class="vip-head">
          <view class="vip-ico ri-vip-crown-2-line" />
          <view>
            <text class="vip-name">VIP会员</text>
            <text class="vip-desc">尊享全部高级功能</text>
          </view>
        </view>
        <view class="vip-stats">
          <view class="vs">
            <text class="vs-num">600万+</text>
            <text class="vs-label">累计用户</text>
          </view>
          <view class="vs">
            <text class="vs-num">99.8%</text>
            <text class="vs-label">通过率</text>
          </view>
          <view class="vs">
            <text class="vs-num">10s</text>
            <text class="vs-label">出片速度</text>
          </view>
        </view>
      </view>

      <view class="section">
        <text class="sec-title">选择套餐</text>
        <view
          v-for="p in plans"
          :key="p.id"
          class="plan"
          :class="{ on: selected === p.id }"
          @tap="selected = p.id"
        >
          <text v-if="p.popular || p.badge" class="popular">{{ p.badge || '最受欢迎' }}</text>
          <view class="radio" :class="{ on: selected === p.id }">
            <text v-if="selected === p.id">✓</text>
          </view>
          <view class="plan-body">
            <view class="plan-top">
              <text class="plan-name">{{ p.name || p.title }}</text>
              <text class="plan-day">{{ p.perDay || p.tip }}</text>
            </view>
            <view class="feats">
              <text v-for="f in p.features || []" :key="f" class="feat">{{ f }}</text>
            </view>
          </view>
          <view class="price">
            <text class="yen">¥</text>
            <text class="num">{{ p.price }}</text>
            <text class="unit">{{ p.unit || '' }}</text>
          </view>
        </view>
      </view>

      <view class="section">
        <text class="sec-title">会员权益</text>
        <view class="benefits">
          <view v-for="b in benefits" :key="b.title" class="benefit">
            <view class="b-ico"><text :class="b.icon" /></view>
            <text class="b-title">{{ b.title }}</text>
            <text class="b-desc">{{ b.desc }}</text>
          </view>
        </view>
      </view>

      <view class="section">
        <text class="sec-title">常见问题</text>
        <view v-for="f in faqs" :key="f.q" class="faq">
          <text class="faq-q">{{ f.q }}</text>
          <text class="faq-a">{{ f.a }}</text>
        </view>
      </view>
      <view class="safe" />
    </scroll-view>

    <view class="footer">
      <view class="pay-line">
        <text class="pay-label">应付金额</text>
        <view class="pay-price">
          <text class="yen">¥</text>
          <text class="num">{{ current?.price }}</text>
          <text class="unit">{{ current?.unit }}</text>
        </view>
      </view>
      <view class="cta" @tap="pay">
        <!-- #ifdef H5 -->
        <text class="ri-alipay-fill" />支付宝开通VIP
        <!-- #endif -->
        <!-- #ifndef H5 -->
        <text class="ri-vip-crown-2-line" />立即开通VIP
        <!-- #endif -->
      </view>
      <text class="agree-tip"
        >开通即表示同意<text class="link" @tap="openAgree">《VIP会员服务协议》</text></text
      >
    </view>
  </view>
</template>

<script setup>
  import { ref, computed, onMounted } from 'vue';
  import { onShow } from '@dcloudio/uni-app';
  import { zjzMember, zjzOrder, refreshVipToStorage } from '@/sheep/api/zjz';
  import { getPhotoToken } from '@/sheep/request/photo';

  const statusBarH = ref(20);
  const fallback = [
    {
      id: 'week',
      name: '周卡',
      price: '6.9',
      unit: '/周',
      perDay: '0.99元/天',
      features: ['10张/天', '5种背景色'],
      popular: false,
    },
    {
      id: 'month',
      name: '月卡',
      price: '16.9',
      unit: '/月',
      perDay: '0.56元/天',
      features: ['无限制作', '全部背景色', '高清下载'],
      popular: true,
      badge: '最受欢迎',
    },
    {
      id: 'year',
      name: '年卡',
      price: '88',
      unit: '/年',
      perDay: '0.24元/天',
      features: ['无限制作', '全部背景色', '高清下载', '专属模板'],
      popular: false,
    },
  ];
  const plans = ref(fallback);
  const selected = ref('month');
  const benefits = [
    { icon: 'ri-loop-left-line', title: '无限制作', desc: '不限次数制作证件照' },
    { icon: 'ri-download-2-line', title: '高清下载', desc: '300dpi高清原图导出' },
    { icon: 'ri-palette-line', title: '全部背景', desc: '白蓝红渐变等全部底色' },
    { icon: 'ri-magic-line', title: '智能美颜', desc: 'AI自然美颜不失真' },
    { icon: 'ri-shield-check-line', title: '合规保障', desc: '100%符合官方标准' },
    { icon: 'ri-flashlight-line', title: '极速出片', desc: '10秒内完成全部处理' },
  ];
  const faqs = [
    { q: 'VIP可以退款吗？', a: '购买后7天内未使用可申请全额退款。' },
    { q: 'VIP到期后照片还能用吗？', a: '已下载的照片永久有效，但无法再制作新照片。' },
    { q: '可以多人共享VIP吗？', a: 'VIP仅限当前账号使用，不可转让。' },
  ];
  const showSuccess = ref(false);

  const current = computed(() => plans.value.find((p) => p.id === selected.value) || plans.value[0]);

  onMounted(() => {
    try {
      statusBarH.value = uni.getSystemInfoSync().statusBarHeight || 20;
    } catch (e) { /* ignore */ }
    loadPlans();
  });

  async function loadPlans() {
    try {
      const list = await zjzMember.plans();
      if (Array.isArray(list) && list.length) {
        plans.value = list.map((p) => ({
          id: p.id || p.code,
          name: p.name || p.title,
          title: p.title || p.name,
          price: String(p.price).replace(/^¥/, ''),
          unit: p.unit || '',
          tip: p.tip || p.perDay || '',
          perDay: p.perDay || p.tip || '',
          features: p.features || [],
          popular: !!p.popular,
          badge: p.badge || (p.popular ? '最受欢迎' : ''),
        }));
        selected.value = plans.value.find((p) => p.popular)?.id || plans.value[0].id;
      }
    } catch (e) {
      console.warn('plans fallback', e);
    }
  }

  onShow(() => {
    if (uni.getStorageSync('zjz_pay_success')) {
      uni.removeStorageSync('zjz_pay_success');
      showSuccess.value = true;
      uni.showModal({
        title: '开通成功',
        content: '所有功能会员特权已开启，快去使用吧！',
        showCancel: false,
        success: () => uni.switchTab({ url: '/pages/zjz/user/index' }),
      });
    }
  });

  function back() {
    uni.navigateBack({ fail: () => uni.switchTab({ url: '/pages/zjz/home/index' }) });
  }
  function openAgree() {
    uni.navigateTo({ url: '/pages/zjz/content/agreement?type=member' });
  }
  async function pay() {
    if (!getPhotoToken()) {
      uni.navigateTo({ url: '/pages/zjz/auth/login' });
      return;
    }
    try {
      // #ifdef H5
      await payWithAlipay();
      return;
      // #endif
      const order = await zjzOrder.create(selected.value);
      uni.setStorageSync('zjz_pending_order', {
        id: order.id,
        orderNo: order.orderNo,
        amount: order.amount,
        planCode: order.planCode,
        planName: order.planName,
      });
      uni.navigateTo({ url: '/pages/zjz/pay/banks' });
    } catch (e) {
      console.error(e);
    }
  }

  async function payWithAlipay() {
    const order = await zjzOrder.create(selected.value, 'alipay');
    uni.setStorageSync('zjz_pending_order', {
      id: order.id,
      orderNo: order.orderNo,
      amount: order.amount,
      planCode: order.planCode,
      planName: order.planName,
    });
    const paid = await zjzOrder.pay(order.id, { channel: 'alipay' });
    if (paid?.status === 'paid') {
      uni.setStorageSync('zjz_pay_success', 1);
      await refreshVipToStorage().catch(() => null);
      uni.showModal({
        title: '开通成功',
        content: '所有功能会员特权已开启，快去使用吧！',
        showCancel: false,
        success: () => uni.switchTab({ url: '/pages/zjz/user/index' }),
      });
      return;
    }
    if (paid?.payURL) {
      window.location.href = paid.payURL;
      return;
    }
    uni.showToast({ title: '无法发起支付宝支付', icon: 'none' });
  }
</script>

<style lang="scss" scoped>
  @import '../common/theme.scss';

  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    background: $bg;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    box-sizing: border-box;
    padding-bottom: calc(220rpx + env(safe-area-inset-bottom));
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
  .scroll {
    flex: 1;
    min-height: 0;
    height: 0;
  }
  .vip-hero {
    margin: 32rpx;
    padding: 40rpx;
    border-radius: $radius;
    background: $vip;
    position: relative;
    overflow: hidden;
  }
  .vip-head {
    display: flex;
    align-items: center;
    gap: 20rpx;
    margin-bottom: 28rpx;
  }
  .vip-ico {
    width: 64rpx;
    height: 64rpx;
    border-radius: 50%;
    background: rgba(212, 175, 55, 0.2);
    color: $vip-fg;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 32rpx;
  }
  .vip-name {
    display: block;
    font-size: 28rpx;
    font-weight: 700;
    color: $vip-fg;
  }
  .vip-desc {
    display: block;
    font-size: 20rpx;
    color: rgba(212, 175, 55, 0.5);
    margin-top: 4rpx;
  }
  .vip-stats {
    display: flex;
    gap: 16rpx;
  }
  .vs {
    flex: 1;
    background: $vip-light;
    border-radius: 20rpx;
    padding: 20rpx 0;
    text-align: center;
  }
  .vs-num {
    display: block;
    font-size: 36rpx;
    font-weight: 700;
    color: $vip-fg;
  }
  .vs-label {
    display: block;
    margin-top: 4rpx;
    font-size: 20rpx;
    color: rgba(212, 175, 55, 0.5);
  }

  .section {
    padding: 0 32rpx 32rpx;
  }
  .sec-title {
    display: block;
    font-size: 28rpx;
    font-weight: 700;
    color: $text;
    margin-bottom: 20rpx;
  }
  .plan {
    position: relative;
    display: flex;
    align-items: center;
    gap: 20rpx;
    padding: 32rpx;
    background: $card;
    border: 2rpx solid $border;
    border-radius: $radius;
    margin-bottom: 20rpx;
    &.on {
      border-color: $primary;
      box-shadow: 0 0 0 2rpx rgba(79, 70, 229, 0.15);
    }
  }
  .popular {
    position: absolute;
    top: -16rpx;
    right: 24rpx;
    background: $primary;
    color: #fff;
    font-size: 18rpx;
    padding: 4rpx 14rpx;
    border-radius: 999rpx;
  }
  .radio {
    width: 40rpx;
    height: 40rpx;
    border-radius: 50%;
    border: 3rpx solid rgba(107, 114, 128, 0.3);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 22rpx;
    color: #fff;
    flex-shrink: 0;
    &.on {
      border-color: $primary;
      background: $primary;
    }
  }
  .plan-body {
    flex: 1;
    min-width: 0;
  }
  .plan-top {
    display: flex;
    align-items: center;
    gap: 12rpx;
  }
  .plan-name {
    font-size: 28rpx;
    font-weight: 700;
    color: $text;
  }
  .plan-day {
    font-size: 20rpx;
    color: $muted;
  }
  .feats {
    display: flex;
    flex-wrap: wrap;
    gap: 8rpx;
    margin-top: 12rpx;
  }
  .feat {
    font-size: 18rpx;
    color: $muted;
    background: #f3f4f6;
    padding: 4rpx 12rpx;
    border-radius: 8rpx;
  }
  .price {
    text-align: right;
    color: $primary;
    flex-shrink: 0;
  }
  .yen {
    font-size: 24rpx;
    font-weight: 700;
  }
  .num {
    font-size: 40rpx;
    font-weight: 700;
  }
  .unit {
    font-size: 20rpx;
    color: $muted;
  }

  .benefits {
    display: flex;
    flex-wrap: wrap;
    gap: 16rpx;
  }
  .benefit {
    width: calc(33.333% - 12rpx);
    box-sizing: border-box;
    background: $card;
    border: 1rpx solid $border;
    border-radius: 20rpx;
    padding: 24rpx 12rpx;
    text-align: center;
  }
  .b-ico {
    width: 72rpx;
    height: 72rpx;
    margin: 0 auto 12rpx;
    border-radius: 50%;
    background: rgba(79, 70, 229, 0.1);
    color: $primary;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 32rpx;
  }
  .b-title {
    display: block;
    font-size: 22rpx;
    font-weight: 600;
    color: $text;
    margin-bottom: 6rpx;
  }
  .b-desc {
    display: block;
    font-size: 18rpx;
    color: $muted;
    line-height: 1.3;
  }
  .faq {
    background: $card;
    border-radius: $radius;
    padding: 24rpx;
    margin-bottom: 16rpx;
  }
  .faq-q {
    display: block;
    font-size: 28rpx;
    font-weight: 600;
    color: $text;
    margin-bottom: 8rpx;
  }
  .faq-a {
    display: block;
    font-size: 24rpx;
    color: $muted;
  }

  .footer {
    position: fixed;
    left: 0;
    right: 0;
    bottom: 0;
    background: $card;
    border-top: 1rpx solid $border;
    padding: 20rpx 32rpx calc(20rpx + env(safe-area-inset-bottom));
    z-index: 20;
  }
  .pay-line {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 16rpx;
  }
  .pay-label {
    font-size: 26rpx;
    color: $muted;
  }
  .pay-price {
    color: $primary;
    .num {
      font-size: 40rpx;
    }
  }
  .cta {
    height: 88rpx;
    line-height: 88rpx;
    text-align: center;
    background: $primary;
    color: #fff;
    border-radius: 22rpx;
    font-size: 30rpx;
    font-weight: 600;
  }
  .agree-tip {
    display: block;
    text-align: center;
    margin-top: 16rpx;
    font-size: 20rpx;
    color: $muted;
  }
  .link {
    color: $primary;
  }
  .safe {
    height: 40rpx;
  }
</style>
