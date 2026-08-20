<template>
  <view class="splash" @tap="enter">
    <view class="ambient ambient-a" />
    <view class="ambient ambient-b" />

    <view class="content">
      <view class="focus-stage">
        <view class="orbit orbit-a" />
        <view class="orbit orbit-b" />
        <view class="logo-halo" />
        <image class="logo" src="/static/zjz/brand-logo-transparent.svg" mode="aspectFit" />
        <view class="scan-window"><view class="scan-beam" /></view>
        <view class="focus-dot dot-a" />
        <view class="focus-dot dot-b" />
        <view class="focus-dot dot-c" />
      </view>

      <view class="copy">
        <text class="eyebrow">AI ID PHOTO STUDIO</text>
        <text class="title">智能证件照</text>
        <text class="slogan">一张生活照，生成标准证件照</text>
      </view>
    </view>

    <view class="footer">
      <view class="secure"><text class="secure-icon ri-shield-check-line" /><text>本地加密 · 隐私安全处理</text></view>
      <view class="progress"><view class="progress-fill" /></view>
      <text class="skip">轻触屏幕立即进入</text>
    </view>
  </view>
</template>

<script setup>
  import { onMounted, onUnmounted } from 'vue';

  let timer = null;
  let entered = false;

  function enter() {
    if (entered) return;
    entered = true;
    clearTimeout(timer);
    uni.setStorageSync('zjz_splash_seen', 1);
    uni.switchTab({ url: '/pages/zjz/home/index' });
  }

  onMounted(() => {
    timer = setTimeout(enter, 3200);
  });

  onUnmounted(() => clearTimeout(timer));
</script>

<style lang="scss" scoped>
  .splash {
    position: relative;
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    overflow: hidden;
    background: linear-gradient(160deg, #fbfcff 0%, #f3f5ff 52%, #f9f7ff 100%);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    box-sizing: border-box;
    color: #10162a;
  }
  .ambient {
    position: absolute;
    border-radius: 50%;
    filter: blur(12rpx);
    opacity: 0;
    animation: ambient-in 1.2s ease-out forwards;
  }
  .ambient-a { width: 620rpx; height: 620rpx; top: -240rpx; right: -260rpx; background: rgba(92, 82, 255, .12); }
  .ambient-b { width: 480rpx; height: 480rpx; bottom: -190rpx; left: -220rpx; background: rgba(96, 165, 250, .1); animation-delay: .15s; }
  .content { position: relative; z-index: 2; display: flex; flex-direction: column; align-items: center; transform: translateY(-42rpx); }
  .focus-stage { position: relative; width: 360rpx; height: 360rpx; display: flex; align-items: center; justify-content: center; }
  .logo { width: 270rpx; height: 270rpx; opacity: 0; transform: scale(.68); animation: reveal-logo .72s cubic-bezier(.2,.8,.2,1) .18s forwards; filter: drop-shadow(0 26rpx 34rpx rgba(70, 61, 220, .18)); }
  .logo-halo { position: absolute; width: 218rpx; height: 218rpx; border-radius: 50%; background: rgba(81,71,238,.11); filter: blur(34rpx); animation: pulse 1.8s ease-in-out .4s infinite; }
  .orbit { position: absolute; border: 1rpx solid rgba(81,71,238,.14); border-radius: 50%; opacity: 0; animation: orbit-in .8s ease-out .1s forwards, spin 8s linear 1s infinite; }
  .orbit::after { content: ''; position: absolute; width: 10rpx; height: 10rpx; border-radius: 50%; background: #7168ff; box-shadow: 0 0 18rpx rgba(81,71,238,.5); }
  .orbit-a { width: 330rpx; height: 330rpx; }
  .orbit-a::after { top: 34rpx; right: 52rpx; }
  .orbit-b { width: 286rpx; height: 286rpx; animation-direction: normal, reverse; }
  .orbit-b::after { bottom: 18rpx; left: 82rpx; width: 7rpx; height: 7rpx; background: #7ca7ff; }
  .scan-window { position: absolute; width: 222rpx; height: 218rpx; overflow: hidden; border-radius: 46rpx; pointer-events: none; }
  .scan-beam { position: absolute; left: 8%; width: 84%; height: 3rpx; top: 12%; opacity: 0; background: linear-gradient(90deg, transparent, #78a9ff, transparent); box-shadow: 0 0 16rpx #78a9ff; animation: scan 1.05s ease-in-out .62s forwards; }
  .focus-dot { position: absolute; width: 8rpx; height: 8rpx; border-radius: 50%; background: #fff; border: 4rpx solid #6c63ff; opacity: 0; animation: dot-in .35s ease-out forwards; }
  .dot-a { top: 68rpx; left: 54rpx; animation-delay: .6s; }
  .dot-b { right: 44rpx; top: 164rpx; animation-delay: .74s; }
  .dot-c { bottom: 58rpx; left: 100rpx; animation-delay: .88s; }
  .copy { margin-top: 34rpx; display: flex; flex-direction: column; align-items: center; }
  .eyebrow { color: #655bff; font-size: 19rpx; font-weight: 700; letter-spacing: 5rpx; opacity: 0; animation: copy-in .55s ease-out .7s forwards; }
  .title { margin-top: 20rpx; font-size: 54rpx; line-height: 1.2; font-weight: 800; letter-spacing: 3rpx; opacity: 0; animation: copy-in .6s ease-out .82s forwards; }
  .slogan { margin-top: 18rpx; font-size: 27rpx; color: #737b91; opacity: 0; animation: copy-in .6s ease-out .96s forwards; }
  .footer { position: absolute; z-index: 2; bottom: calc(56rpx + env(safe-area-inset-bottom)); width: 440rpx; display: flex; flex-direction: column; align-items: center; opacity: 0; animation: copy-in .5s ease-out 1.2s forwards; }
  .secure { display: flex; align-items: center; gap: 9rpx; color: #798196; font-size: 21rpx; }
  .secure-icon { color: #24b47e; font-size: 25rpx; }
  .progress { width: 300rpx; height: 6rpx; margin-top: 24rpx; overflow: hidden; border-radius: 99rpx; background: rgba(81,71,238,.1); }
  .progress-fill { width: 0; height: 100%; border-radius: inherit; background: linear-gradient(90deg, #766dff, #4940e7); animation: progress 3s cubic-bezier(.2,.7,.2,1) .12s forwards; }
  .skip { margin-top: 18rpx; color: #a1a7b7; font-size: 19rpx; }
  @keyframes reveal-logo { to { opacity: 1; transform: scale(1); } }
  @keyframes scan { 0% { top: 12%; opacity: 0; } 18% { opacity: 1; } 82% { opacity: 1; } 100% { top: 86%; opacity: 0; } }
  @keyframes orbit-in { from { opacity: 0; transform: scale(.7) rotate(-24deg); } to { opacity: 1; transform: scale(1) rotate(0); } }
  @keyframes spin { to { transform: rotate(360deg); } }
  @keyframes pulse { 50% { transform: scale(1.16); opacity: .55; } }
  @keyframes dot-in { from { opacity: 0; transform: scale(0); } to { opacity: 1; transform: scale(1); } }
  @keyframes copy-in { from { opacity: 0; transform: translateY(18rpx); } to { opacity: 1; transform: translateY(0); } }
  @keyframes progress { to { width: 100%; } }
  @keyframes ambient-in { from { opacity: 0; transform: scale(.8); } to { opacity: 1; transform: scale(1); } }
  @media (prefers-reduced-motion: reduce) {
    .splash * { animation-duration: .01ms !important; animation-delay: 0ms !important; }
  }
</style>
