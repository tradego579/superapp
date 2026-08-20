<template>
  <view class="page">
    <view class="amount">¥ {{ amount }}</view>
    <text class="tip">请尽快完成支付</text>

    <view class="card">
      <view class="row"><text class="k">付款金额</text><text class="v">¥{{ amount }}</text></view>
      <view class="row"><text class="k">订单号</text><text class="v">{{ orderNo }}</text></view>
      <view class="row"
        ><text class="k">商品信息</text><text class="v">【最美电子证件照】{{ planName }}</text></view
      >
      <view class="row"><text class="k">下单时间</text><text class="v">{{ createdAt }}</text></view>
    </view>

    <view class="agree" @tap="agreed = !agreed">
      <view class="check" :class="{ on: agreed }" />
      <text class="txt"
        ><text class="link">《银行卡关联协议》</text><text class="link">《银联无卡自助消费业务授权协议》</text
        >为了保障您的权益，请您在点击按钮之前，务必审慎阅读、充分理解各协议内容。</text
      >
    </view>

    <view class="btn" @tap="confirm">确定</view>
  </view>
</template>

<script setup>
  import { ref } from 'vue';
  import { onLoad } from '@dcloudio/uni-app';
  import { zjzOrder, zjzPay, refreshVipToStorage } from '@/sheep/api/zjz';
  import { setPhotoSession, getPhotoUser } from '@/sheep/request/photo';

  const agreed = ref(true);
  const amount = ref('0.01');
  const orderNo = ref('');
  const planName = ref('三天试用');
  const createdAt = ref('');
  const orderId = ref(0);

  onLoad(() => {
    const o = uni.getStorageSync('zjz_pending_order') || {};
    orderId.value = o.id;
    orderNo.value = o.orderNo || '';
    amount.value = String(o.amount ?? '0.01');
    planName.value = o.planName || '会员套餐';
    createdAt.value = new Date().toISOString().slice(0, 19).replace('T', ' ');
  });

  async function confirm() {
    if (!agreed.value) {
      uni.showToast({ title: '请先同意协议', icon: 'none' });
      return;
    }
    try {
      const bank = uni.getStorageSync('zjz_pay_bank') || {};
      // 实名/卡号/预留手机号（后端沙箱会忽略，字段对齐宝付文档）
      const rn = uni.getStorageSync('zjz_pay_realname') || {};
      const realnameFields = {
        name: rn.name,
        idNo: rn.idNo,
        cardNo: rn.cardNo,
        mobile: rn.mobile,
      };
      let protocolNo = uni.getStorageSync('zjz_protocol_no');
      if (!protocolNo) {
        const pre = await zjzPay.prebind({ bankCode: bank.id, ...realnameFields });
        const conf = await zjzPay.confirm({
          uniqueCode: pre.uniqueCode,
          smsCode: '123456',
          bankCode: bank.id,
          ...realnameFields,
        });
        protocolNo = conf.protocolNo;
        uni.setStorageSync('zjz_protocol_no', protocolNo);
      }
      if (!orderId.value) {
        uni.showToast({ title: '订单丢失，请重新下单', icon: 'none' });
        return;
      }
      const paid = await zjzOrder.pay(orderId.value, {
        protocolNo,
        bankCode: bank.id,
      });
      const u = getPhotoUser() || {};
      setPhotoSession({
        user: { ...u, isVip: true, expire: paid.expire || '' },
      });
      await refreshVipToStorage();
      uni.removeStorageSync('zjz_pending_order');
      uni.setStorageSync('zjz_pay_success', 1);
      uni.navigateBack({
        delta: 5,
        fail: () => uni.reLaunch({ url: '/pages/zjz/member/plans' }),
      });
    } catch (e) {
      console.error(e);
    }
  }
</script>

<style lang="scss" scoped>
  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    background: #f7f7f7;
    padding: 48rpx 32rpx;
    box-sizing: border-box;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
  }
  .amount {
    text-align: center;
    font-size: 64rpx;
    font-weight: 700;
    color: #111;
  }
  .tip {
    display: block;
    text-align: center;
    margin-top: 12rpx;
    color: #999;
    font-size: 26rpx;
  }
  .card {
    margin-top: 48rpx;
    background: #fff;
    border-radius: 16rpx;
    padding: 8rpx 28rpx;
  }
  .row {
    display: flex;
    justify-content: space-between;
    gap: 24rpx;
    padding: 28rpx 0;
    border-bottom: 1rpx solid #f3f3f3;
    font-size: 26rpx;
  }
  .row:last-child {
    border-bottom: none;
  }
  .k {
    color: #999;
    flex-shrink: 0;
  }
  .v {
    color: #222;
    text-align: right;
    word-break: break-all;
  }
  .agree {
    margin-top: 32rpx;
    display: flex;
    gap: 12rpx;
  }
  .check {
    width: 32rpx;
    height: 32rpx;
    border-radius: 50%;
    border: 2rpx solid #ff8a3d;
    margin-top: 4rpx;
    flex-shrink: 0;
  }
  .check.on {
    background: #ff8a3d;
  }
  .txt {
    font-size: 22rpx;
    color: #333;
    line-height: 1.55;
  }
  .link {
    color: #4F46E5;
  }
  .btn {
    margin: 64rpx 24rpx 0;
    height: 88rpx;
    line-height: 88rpx;
    text-align: center;
    background: #ee8243;
    color: #fff;
    border-radius: 999rpx;
    font-size: 32rpx;
  }
</style>
