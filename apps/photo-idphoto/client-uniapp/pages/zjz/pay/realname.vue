<template>
  <view class="page">
    <view class="sheet">
      <view class="head">
        <text class="title">输入姓名和身份证号，以开通快捷支付</text>
        <text class="close" @tap="back">✕</text>
      </view>
      <view class="field">
        <text class="label">真实姓名</text>
        <input v-model="name" placeholder="请输入您的真实姓名" />
      </view>
      <view class="field">
        <text class="label">身份证号</text>
        <input v-model="idNo" placeholder="请输入您的身份证号" />
      </view>
      <view class="btn" @tap="next">同意协议并下一步</view>
      <text class="tip"
        ><text class="link">《一键绑卡协议》</text>
        为了保障您的权益，请您在点击按钮之前，务必审慎阅读、充分理解各协议内容。</text
      >
    </view>
  </view>
</template>

<script setup>
  import { ref } from 'vue';
  import { onLoad } from '@dcloudio/uni-app';

  const name = ref('');
  const idNo = ref('');
  const bankId = ref('ccb');
  const bankName = ref('中国建设银行');

  onLoad((q) => {
    if (q?.id) bankId.value = q.id;
    if (q?.bank) bankName.value = decodeURIComponent(q.bank);
  });

  function back() {
    uni.navigateBack();
  }
  function next() {
    if (!name.value || !idNo.value) {
      uni.showToast({ title: '请完善实名信息', icon: 'none' });
      return;
    }
    // 记录实名信息，confirm 页随绑卡接口一并提交（对齐宝付字段）
    uni.setStorageSync('zjz_pay_realname', {
      ...(uni.getStorageSync('zjz_pay_realname') || {}),
      name: name.value,
      idNo: idNo.value,
      bankId: bankId.value,
      bankName: bankName.value,
    });
    uni.navigateTo({
      url: `/pages/zjz/pay/bind?bank=${encodeURIComponent(bankName.value)}&id=${bankId.value}`,
    });
  }
</script>

<style lang="scss" scoped>
  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    background: rgba(0, 0, 0, 0.45);
    display: flex;
    align-items: flex-end;
    overflow: hidden;
    box-sizing: border-box;
  }
  .sheet {
    width: 100%;
    background: #fff;
    border-radius: 24rpx 24rpx 0 0;
    padding: 32rpx 32rpx calc(32rpx + env(safe-area-inset-bottom));
  }
  .head {
    display: flex;
    justify-content: space-between;
    gap: 16rpx;
    margin-bottom: 24rpx;
  }
  .title {
    font-size: 30rpx;
    font-weight: 600;
    line-height: 1.4;
    flex: 1;
  }
  .close {
    color: #999;
    font-size: 32rpx;
  }
  .field {
    display: flex;
    align-items: center;
    height: 96rpx;
    border-bottom: 1rpx solid #eee;
  }
  .label {
    width: 160rpx;
    color: #666;
    font-size: 28rpx;
  }
  input {
    flex: 1;
    font-size: 28rpx;
  }
  .btn {
    margin-top: 40rpx;
    height: 88rpx;
    line-height: 88rpx;
    text-align: center;
    background: #4F46E5;
    color: #fff;
    border-radius: 12rpx;
    font-size: 30rpx;
  }
  .tip {
    display: block;
    margin-top: 20rpx;
    font-size: 22rpx;
    color: #888;
    line-height: 1.5;
  }
  .link {
    color: #4F46E5;
  }
</style>
