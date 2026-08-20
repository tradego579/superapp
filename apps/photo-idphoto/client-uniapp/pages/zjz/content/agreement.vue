<template>
  <view class="page">
    <text class="title">{{ title }}</text>
    <text class="body">{{ body }}</text>
  </view>
</template>

<script setup>
  import { ref } from 'vue';
  import { onLoad } from '@dcloudio/uni-app';
  import { zjzContent } from '@/sheep/api/zjz';

  const title = ref('协议');
  const body = ref('');

  const map = {
    user: { title: '用户协议', body: '欢迎使用最美电子证件照。' },
    privacy: { title: '隐私政策', body: '我们仅在必要范围内处理您的信息。' },
    collect: { title: '个人信息收集清单', body: '可能收集：手机号、设备信息、相册选中图片、支付订单信息。' },
    share: { title: '第三方信息共享清单', body: '可能共享给：短信、支付渠道、一键登录服务商。' },
    member: { title: '会员服务协议', body: '会员权益含无水印导出、美颜、换装等，可随时取消订阅。' },
  };

  onLoad(async (q) => {
    const type = q?.type || 'user';
    const conf = map[type] || map.user;
    title.value = conf.title;
    body.value = conf.body;
    uni.setNavigationBarTitle({ title: conf.title });
    try {
      const data = await zjzContent.agreement(type);
      if (data?.title) title.value = data.title;
      if (data?.body) body.value = data.body;
      uni.setNavigationBarTitle({ title: title.value });
    } catch (e) {
      console.warn('agreement fallback', e);
    }
  });
</script>

<style lang="scss" scoped>
  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    background: #fff;
    padding: 32rpx;
    box-sizing: border-box;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
  }
  .title {
    display: block;
    font-size: 36rpx;
    font-weight: 700;
    margin-bottom: 24rpx;
  }
  .body {
    font-size: 28rpx;
    color: #444;
    line-height: 1.7;
  }
</style>
