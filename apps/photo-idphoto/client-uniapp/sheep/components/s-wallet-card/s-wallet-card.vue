<template>
  <view class="wallet-wrap">
  <view class="ss-wallet-menu-wrap ss-flex ss-col-center">
    <view
      class="menu-item ss-flex-1 ss-flex-col ss-row-center ss-col-center"
      @tap="sheep.$router.go('/pages/user/wallet/money')"
    >
      <view class="value-box ss-flex ss-col-bottom">
        <view class="value-text ss-line-1">{{ userInfo.money }}</view>
        <view class="unit-text ss-m-l-6">元</view>
      </view>
      <view class="menu-title ss-m-t-28">账户余额</view>
    </view>
    <!-- <view class="menu-item ss-flex-1 ss-flex-col ss-row-center ss-col-center"
			@tap="sheep.$router.go('/pages/user/wallet/commission')">
			<view class="value-box ss-flex ss-col-bottom">
				<view class="value-text">{{ userInfo?.commission || '0.00' }}</view>
				<view class="unit-text ss-m-l-6">元</view>
			</view>
			<view class="menu-title ss-m-t-28">佣金</view>
		</view> -->
    <view
      class="menu-item ss-flex-1 ss-flex-col ss-row-center ss-col-center"
      @tap="sheep.$router.go('/pages/user/wallet/score')"
    >
      <view class="value-box ss-flex ss-col-bottom">
        <view class="value-text">{{ userInfo.score }}</view>
        <view class="unit-text ss-m-l-6">个</view>
      </view>
      <view class="menu-title ss-m-t-28">积分</view>
    </view>
    <view
      class="menu-item ss-flex-1 ss-flex-col ss-row-center ss-col-center"
      @tap="
        sheep.$router.go('/pages/coupon/list', {
          type: 'geted',
        })
      "
    >
      <view class="value-box ss-flex ss-col-bottom">
        <view class="value-text">{{ numData.coupons_num }}</view>
        <view class="unit-text ss-m-l-6">张</view>
      </view>
      <view class="menu-title ss-m-t-28">优惠券</view>
    </view>
    <view
      class="menu-item ss-flex-col ss-row-center ss-col-center menu-wallet"
      @tap="sheep.$router.go('/pages/asset/index')"
    >
      <image
        class="item-icon"
        :src="sheep.$url.static('/static/img/shop/user/wallet_icon.png')"
        mode="aspectFit"
      >
      </image>
      <view class="menu-title ss-m-t-30">我的资产</view>
    </view>
  </view>
  <view class="mm-quick ss-flex ss-row-around ss-m-t-20">
    <view class="mm-item" @tap="sheep.$router.go('/pages/wholesale/index')">批发区</view>
    <view class="mm-item" @tap="sheep.$router.go('/pages/consign/index')">我的寄售</view>
    <view class="mm-item" @tap="sheep.$router.go('/pages/promote/index')">推广收益</view>
  </view>
  </view>
</template>

<script setup>
  /**
   * 装修组件 - 订单菜单组
   */
  import { computed, ref } from 'vue';
  import sheep from '@/sheep';

  const userInfo = computed(() => sheep.$store('user').userInfo);
  const numData = computed(() => sheep.$store('user').numData);
</script>

<style lang="scss" scoped>
  .ss-wallet-menu-wrap {
    .menu-wallet {
      width: 144rpx;
    }
    .menu-item {
      height: 160rpx;

      .menu-title {
        font-size: 24rpx;
        line-height: 24rpx;
        color: #333333;
      }

      .item-icon {
        width: 44rpx;
        height: 44rpx;
      }

      .value-box {
        height: 50rpx;
        text-align: center;

        .value-text {
          font-size: 28rpx;
          color: #000000;
          line-height: 28rpx;
          vertical-align: text-bottom;
          font-family: OPPOSANS;
        }

        .unit-text {
          font-size: 24rpx;
          color: #343434;
          line-height: 24rpx;
        }
      }
    }
  }
  .mm-quick {
    width: 100%;
    padding: 8rpx 12rpx 4rpx;
  }
  .mm-item {
    flex: 1;
    text-align: center;
    font-size: 24rpx;
    color: #0f172a;
    background: #f8fafc;
    margin: 0 8rpx;
    padding: 16rpx 0;
    border-radius: 12rpx;
  }
</style>
