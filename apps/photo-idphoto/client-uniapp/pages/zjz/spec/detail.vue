<template>
  <view class="page">
    <view class="nav"><view class="nav-btn ri-arrow-left-s-line" @tap="back" /><text>规格详情</text><view class="nav-btn ghost" /></view>
    <scroll-view scroll-y class="content">
      <view class="hero-card">
        <image class="hero-photo" :src="templateSrc" mode="aspectFill" />
        <view class="hero-info">
          <text class="eyebrow">证件照规格</text>
          <text class="title">{{ spec.name || '一寸证件照' }}</text>
          <text class="sub">适用于报名、档案及日常证件办理</text>
          <view class="tag"><text class="ri-shield-check-line" />自动合规检测</view>
        </view>
      </view>

      <view class="metrics">
        <view class="metric"><text class="metric-value">{{ spec.print || '25x35mm' }}</text><text class="metric-label">冲印尺寸</text></view>
        <view class="metric"><text class="metric-value">{{ normalSize }}</text><text class="metric-label">像素尺寸</text></view>
        <view class="metric"><text class="metric-value">150-300KB</text><text class="metric-label">文件大小</text></view>
      </view>

      <view class="section-card">
        <view class="section-head"><view><text class="section-title">选择背景色</text><text class="section-desc">拍摄后仍可随时更换</text></view><text class="selected-name">{{ bgColors[bgIndex].name }}</text></view>
        <scroll-view scroll-x class="color-scroll" :show-scrollbar="false">
          <view class="color-list">
            <view v-for="(c, i) in bgColors" :key="c.name" class="color-option" :class="{ on: i === bgIndex }" @tap="bgIndex = i">
              <view class="color-dot" :style="{ background: c.value }"><text v-if="i === bgIndex" class="ri-check-line" /></view>
              <text>{{ c.name }}</text>
            </view>
          </view>
        </scroll-view>
      </view>

      <view class="section-title standalone">拍摄标准</view>
      <view class="examples">
        <view class="example-card good">
          <view class="image-wrap"><image class="example-image" :src="templateSrc" mode="aspectFill" /><view class="badge"><text class="ri-check-line" />合格示范</view></view>
          <text class="example-copy">人像居中，双眼水平，背景纯净</text>
        </view>
        <view class="example-card bad">
          <view class="image-wrap"><image class="example-image" src="/static/zjz/template-id-bad-example.jpg" mode="aspectFill" /><view class="badge"><text class="ri-close-line" />常见错误</view></view>
          <text class="example-copy">头部倾斜，背景杂乱，光线不均</text>
        </view>
      </view>

      <view class="tips-card">
        <view class="tips-icon ri-lightbulb-flash-line" />
        <view class="tips-body"><text class="section-title">拍摄建议</text><text>正对镜头，保持自然表情</text><text>光线均匀，避免面部阴影</text><text>深色服装与浅色背景更清晰</text></view>
      </view>
      <view class="scroll-space" />
    </scroll-view>
    <view class="bottom-action"><view class="cta" @tap="goShoot"><text class="ri-camera-3-line" />立即拍照</view></view>
  </view>
</template>

<script setup>
  import { computed, ref } from 'vue';
  import { onLoad } from '@dcloudio/uni-app';
  const spec = ref({});
  const bgIndex = ref(1);
  const bgColors = [
    { name: '标准蓝', value: '#2E8CF0' }, { name: '纯白', value: '#FFFFFF' }, { name: '标准红', value: '#E64545' },
    { name: '浅蓝', value: '#75B7EB' }, { name: '深蓝', value: '#294864' }, { name: '酒红', value: '#842D3A' }, { name: '浅灰', value: '#AAB6C0' },
  ];
  const normalSize = computed(() => spec.value.widthPx ? `${spec.value.widthPx}×${spec.value.heightPx}px` : (spec.value.px || '295×413px').replace('x', '×'));
  const templateSrc = computed(() => {
    if (/结婚|登记照/.test(spec.value.name || '')) return '/static/zjz/template-marriage-red.jpg';
    if ([0, 3, 4, 6].includes(bgIndex.value)) return '/static/zjz/template-id-blue.jpg';
    if ([2, 5].includes(bgIndex.value)) return '/static/zjz/template-id-red.jpg';
    return '/static/zjz/template-id-white.jpg';
  });
  onLoad(() => {
    spec.value = uni.getStorageSync('zjz_make_spec') || {};
    const name = spec.value.name || '';
    if (name.includes('红') || /结婚|登记照/.test(name)) bgIndex.value = 2;
    else if (name.includes('蓝')) bgIndex.value = 0;
  });
  const back = () => uni.navigateBack();
  function goShoot() {
    uni.setStorageSync('zjz_make_photo', { ...(uni.getStorageSync('zjz_make_photo') || {}), bg: bgColors[bgIndex.value].value });
    uni.navigateTo({ url: '/pages/zjz/make/camera' });
  }
</script>

<style lang="scss" scoped>
  .page { height: 100vh; height: 100dvh; min-height: 100vh; display: flex; flex-direction: column; overflow-x: hidden; overflow-y: auto; -webkit-overflow-scrolling: touch; box-sizing: border-box; background: #f5f7fb; color: #141a2c; }
  .nav { flex: none; height: 96rpx; padding: env(safe-area-inset-top) 28rpx 0; display: flex; align-items: center; justify-content: space-between; font-size: 31rpx; font-weight: 700; background: rgba(255,255,255,.94); }
  .nav-btn { width: 68rpx; height: 68rpx; display: flex; align-items: center; justify-content: center; border-radius: 50%; background: #f1f3f8; font-size: 40rpx; } .ghost { opacity: 0; }
  .content { flex: 1; min-height: 0; box-sizing: border-box; }
  .hero-card { margin: 24rpx 28rpx 20rpx; padding: 24rpx; display: flex; gap: 28rpx; align-items: center; border-radius: 32rpx; background: #fff; box-shadow: 0 14rpx 40rpx rgba(37,45,75,.07); }
  .hero-photo { width: 176rpx; height: 232rpx; flex: none; border-radius: 22rpx; background: #eef1f6; }
  .hero-info { min-width: 0; display: flex; flex-direction: column; align-items: flex-start; }
  .eyebrow { font-size: 21rpx; color: #5b52ed; font-weight: 700; } .title { margin-top: 10rpx; font-size: 42rpx; line-height: 1.2; font-weight: 800; } .sub { margin-top: 12rpx; color: #7c8497; font-size: 23rpx; line-height: 1.5; }
  .tag { margin-top: 18rpx; display: flex; align-items: center; gap: 8rpx; padding: 9rpx 14rpx; border-radius: 10rpx; background: #eefcf5; color: #07975f; font-size: 20rpx; }
  .metrics { margin: 0 28rpx 20rpx; padding: 25rpx 10rpx; border-radius: 28rpx; background: #fff; display: grid; grid-template-columns: repeat(3,1fr); }
  .metric { min-width: 0; padding: 0 10rpx; display: flex; flex-direction: column; align-items: center; border-right: 1rpx solid #edf0f5; } .metric:last-child { border: 0; }
  .metric-value { width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; text-align: center; font-size: 25rpx; font-weight: 750; } .metric-label { margin-top: 8rpx; font-size: 20rpx; color: #98a0b2; }
  .section-card { margin: 0 28rpx 26rpx; padding: 28rpx 0 20rpx; border-radius: 28rpx; background: #fff; }
  .section-head { padding: 0 26rpx 22rpx; display: flex; align-items: center; justify-content: space-between; } .section-head > view { display: flex; flex-direction: column; }
  .section-title { font-size: 29rpx; font-weight: 800; } .section-desc { margin-top: 5rpx; color: #a0a7b6; font-size: 20rpx; } .selected-name { color: #5b52ed; font-size: 22rpx; }
  .color-scroll { width: 100%; white-space: nowrap; } .color-list { display: inline-flex; gap: 22rpx; padding: 0 26rpx 6rpx; }
  .color-option { display: flex; flex-direction: column; align-items: center; gap: 9rpx; color: #7e8697; font-size: 19rpx; } .color-option.on { color: #4038db; font-weight: 700; }
  .color-dot { width: 62rpx; height: 62rpx; box-sizing: border-box; border: 2rpx solid #e2e5eb; border-radius: 50%; display: flex; align-items: center; justify-content: center; color: #fff; font-size: 28rpx; } .color-option.on .color-dot { border: 5rpx solid #5b52ed; box-shadow: 0 0 0 5rpx #eeedff; }
  .standalone { margin: 0 28rpx 18rpx; }
  .examples { margin: 0 28rpx 26rpx; display: grid; grid-template-columns: 1fr 1fr; gap: 18rpx; }
  .example-card { min-width: 0; overflow: hidden; border-radius: 26rpx; background: #fff; box-shadow: 0 10rpx 30rpx rgba(31,38,66,.06); }
  .image-wrap { position: relative; height: 330rpx; overflow: hidden; } .example-image { width: 100%; height: 100%; background: #eef1f5; }
  .badge { position: absolute; left: 14rpx; top: 14rpx; display: flex; align-items: center; gap: 6rpx; padding: 8rpx 12rpx; border-radius: 999rpx; color: #fff; font-size: 19rpx; font-weight: 700; backdrop-filter: blur(8px); } .good .badge { background: rgba(15,165,98,.9); } .bad .badge { background: rgba(225,63,68,.9); }
  .example-copy { display: block; padding: 17rpx 18rpx 19rpx; color: #747d90; font-size: 20rpx; line-height: 1.5; white-space: normal; }
  .tips-card { margin: 0 28rpx; padding: 26rpx; display: flex; gap: 22rpx; border-radius: 28rpx; background: #f0efff; }
  .tips-icon { width: 66rpx; height: 66rpx; flex: none; border-radius: 20rpx; display: flex; align-items: center; justify-content: center; background: #fff; color: #5b52ed; font-size: 34rpx; }
  .tips-body { display: flex; flex-direction: column; gap: 9rpx; color: #626a7e; font-size: 22rpx; } .tips-body .section-title { margin-bottom: 3rpx; color: #282e42; }
  .scroll-space { height: 150rpx; }
  .bottom-action { flex: none; padding: 18rpx 28rpx calc(18rpx + env(safe-area-inset-bottom)); background: rgba(255,255,255,.96); box-shadow: 0 -12rpx 30rpx rgba(38,43,64,.07); }
  .cta { height: 94rpx; display: flex; align-items: center; justify-content: center; gap: 12rpx; border-radius: 28rpx; background: #5148e9; color: #fff; font-size: 30rpx; font-weight: 750; box-shadow: 0 14rpx 28rpx rgba(81,72,233,.24); }
</style>
