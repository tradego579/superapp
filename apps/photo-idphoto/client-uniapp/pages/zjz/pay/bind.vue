<template>
  <view class="page">
    <view class="top">
      <text class="back" @tap="back">‹</text>
      <view class="brand">
        <view class="circle">建</view>
        <text class="bank">{{ bankName }}</text>
      </view>
    </view>

    <view class="card">
      <view class="card-row">
        <view>
          <text class="card-name">龙卡通</text>
          <input class="card-no" v-model="cardNo" type="number" placeholder="请输入银行卡号" />
        </view>
        <view class="check on" />
      </view>
    </view>

    <view class="agreements">
      <view class="item" @tap="a1 = !a1">
        <view class="box" :class="{ on: a1 }" />
        <text
          >我同意建行将姓名、卡号、手机号、证件信息提供给支付机构用于开通快捷支付服务</text
        >
      </view>
      <view class="item" @tap="a2 = !a2">
        <view class="box" :class="{ on: a2 }" />
        <text
          >成功签约快捷支付后，将授权建设银行按照支付机构的交易指令（包含但不限于<text class="hl"
            >支付机构APP内支付、转账、自动扣款、自动还款等</text
          >）从当前签约银行账户扣划资金</text
        >
      </view>
    </view>

    <view class="btn" :class="{ disabled: !(a1 && a2) }" @tap="bind">立即绑定</view>
  </view>
</template>

<script setup>
  import { ref } from 'vue';
  import { onLoad } from '@dcloudio/uni-app';

  const bankName = ref('中国建设银行');
  const cardNo = ref('');
  const a1 = ref(false);
  const a2 = ref(false);

  onLoad((q) => {
    if (q?.bank) bankName.value = decodeURIComponent(q.bank);
  });

  function back() {
    uni.navigateBack();
  }
  function bind() {
    if (!(a1.value && a2.value)) return;
    if (!cardNo.value) {
      uni.showToast({ title: '请输入银行卡号', icon: 'none' });
      return;
    }
    // 记录卡号，confirm 页随绑卡接口一并提交（对齐宝付字段）
    uni.setStorageSync('zjz_pay_realname', {
      ...(uni.getStorageSync('zjz_pay_realname') || {}),
      cardNo: cardNo.value,
    });
    uni.navigateTo({
      url: `/pages/zjz/pay/phone?bank=${encodeURIComponent(bankName.value)}`,
    });
  }
</script>

<style lang="scss" scoped>
  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    background: #f5f6f8;
    box-sizing: border-box;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
  }
  .top {
    height: 280rpx;
    background: linear-gradient(180deg, #1f5fbf, #2f78e0);
    position: relative;
    padding-top: 88rpx;
  }
  .back {
    position: absolute;
    left: 24rpx;
    top: 100rpx;
    color: #fff;
    font-size: 56rpx;
  }
  .brand {
    display: flex;
    flex-direction: column;
    align-items: center;
    color: #fff;
  }
  .circle {
    width: 88rpx;
    height: 88rpx;
    border-radius: 50%;
    background: #fff;
    color: #1f5fbf;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 36rpx;
    font-weight: 700;
  }
  .bank {
    margin-top: 12rpx;
    font-size: 30rpx;
  }
  .card {
    margin: -40rpx 24rpx 0;
    background: #fff;
    border-radius: 16rpx;
    padding: 32rpx;
    position: relative;
    z-index: 2;
  }
  .card-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .card-name {
    display: block;
    font-size: 30rpx;
    font-weight: 600;
  }
  .card-no {
    display: block;
    margin-top: 12rpx;
    color: #666;
    font-size: 28rpx;
    width: 420rpx;
  }
  .check {
    width: 40rpx;
    height: 40rpx;
    border-radius: 50%;
    border: 2rpx solid #ccc;
  }
  .check.on {
    background: #4F46E5;
    border-color: #4F46E5;
  }
  .agreements {
    padding: 32rpx 24rpx;
  }
  .item {
    display: flex;
    gap: 16rpx;
    margin-bottom: 24rpx;
    font-size: 24rpx;
    color: #444;
    line-height: 1.5;
  }
  .box {
    width: 32rpx;
    height: 32rpx;
    border: 2rpx solid #ccc;
    border-radius: 6rpx;
    flex-shrink: 0;
    margin-top: 4rpx;
  }
  .box.on {
    background: #4F46E5;
    border-color: #4F46E5;
  }
  .hl {
    color: #f08a2a;
  }
  .btn {
    margin: 24rpx 32rpx;
    height: 88rpx;
    line-height: 88rpx;
    text-align: center;
    background: #4F46E5;
    color: #fff;
    border-radius: 12rpx;
    font-size: 30rpx;
  }
  .btn.disabled {
    background: #c8c9cc;
  }
</style>
