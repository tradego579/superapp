<template>
  <view class="page">
    <view class="header" :style="{ paddingTop: statusBarH + 'px' }">
      <view class="header-inner">
        <text class="brand">智能证件照</text>
        <view class="header-actions">
          <view class="vip-btn" @tap="goVip">
            <text class="vip-crown ri-vip-crown-line" />
            <text>开通VIP</text>
          </view>
          <view class="divider" />
          <text class="works-link" @tap="goGallery">我的作品</text>
        </view>
      </view>
    </view>

    <scroll-view scroll-y class="scroll" :show-scrollbar="false">
      <view class="hero">
        <view class="hero-copy">
          <text class="eyebrow">AI 智能制作</text>
          <text class="hero-title">一张生活照，</text>
          <text class="hero-title accent">生成标准证件照</text>
          <text class="hero-desc">自动抠图 · 智能校正光影</text>
          <text class="hero-desc">合规检测 · 多尺寸高清出图</text>
        </view>
        <view class="hero-visual">
          <image src="/static/zjz/hero-life-to-id.jpg" mode="aspectFill" />
          <view class="ai-pill"></view>
        </view>
      </view>
      <view class="hero-dots"><view /><view class="on" /><view /></view>

      <view class="actions">
        <view class="btn-primary" @tap="goStart">
          <image src="/static/zjz/tab/gallery_active.png" mode="aspectFit" />
          <text>上传照片开始制作</text>
        </view>
        <view class="btn-secondary" @tap="goCamera">
          <image src="/static/zjz/tab/home_active.png" mode="aspectFit" />
          <text>使用相机拍摄</text>
        </view>
      </view>

      <view class="trust-row">
        <view v-for="item in trusts" :key="item.text" class="trust-item">
          <view class="trust-icon"><image :src="item.icon" mode="aspectFit" /></view>
          <text>{{ item.text }}</text>
        </view>
      </view>

      <view class="section">
        <view class="section-hd">
          <text class="section-title">按用途选择</text>
          <view class="more" @tap="goSpec"><text>全部用途</text><text>›</text></view>
        </view>
        <scroll-view scroll-x class="purpose-scroll" :show-scrollbar="false" @scroll="onPurposeScroll">
          <view class="purpose-list">
            <view v-for="(item, index) in usageScenarios" :key="item.id" class="purpose-card" @tap="onPurpose(item)">
              <view class="purpose-icon" :class="'tone-' + (index % 3)">
                <text :class="purposeIconMap[item.id] || 'ri-file-user-line'" />
              </view>
              <text class="purpose-title">{{ item.name }}</text>
              <text class="purpose-sub">{{ item.desc }}</text>
            </view>
          </view>
        </scroll-view>
        <view class="carousel-dots">
          <view v-for="i in 4" :key="i" :class="{ on: i - 1 === purposeDot }" />
        </view>
      </view>

      <view class="section specs-section">
        <view class="section-hd">
          <text class="section-title">常用规格</text>
          <view class="more" @tap="goSpec"><text>更多规格</text><text>›</text></view>
        </view>
        <view class="specs-grid">
          <view v-for="spec in commonSpecs" :key="spec.id" class="spec-card" @tap="onSpec(spec)">
            <view class="spec-hd"><text class="spec-name">{{ spec.name }}</text><text>›</text></view>
            <text class="spec-dim">{{ spec.size }} | {{ spec.px }}</text>
            <view class="color-row">
              <text>常用背景色</text>
              <view class="color-dots"><view v-for="(c, i) in spec.colors" :key="i" :style="{ backgroundColor: c }" :class="{ white: c === '#FFFFFF' }" /></view>
            </view>
          </view>
        </view>
      </view>
      <view class="safe-bottom" />
    </scroll-view>

    <view v-if="showPerm" class="mask" @tap.stop>
      <view class="perm-dialog" @tap.stop>
        <image src="/static/zjz/app-icon.png" mode="aspectFit" />
        <text class="perm-title">允许访问你的照片？</text>
        <text class="perm-desc">仅用于选择并制作证件照。照片将加密处理，临时文件会在 24 小时内清理。</text>
        <view class="perm-primary" @tap="allowAll">允许访问全部照片</view>
        <view class="perm-secondary" @tap="allowPartial">选择部分照片</view>
        <text class="perm-deny" @tap="denyPerm">暂不允许</text>
      </view>
    </view>
  </view>
</template>

<script setup>
  import { ref, onMounted } from 'vue';
  import { usageScenarios as fallbackUsage, commonSpecs as fallbackSpecs, goMake } from '../common/mock.js';
  import { zjzSpec, zjzContent } from '@/sheep/api/zjz';


  const statusBarH = ref(20);
  const showPerm = ref(false);
  const purposeDot = ref(0);
  const usageScenarios = ref(fallbackUsage);
  const commonSpecs = ref(fallbackSpecs);
  const purposeIconMap = {
    resume: 'ri-briefcase-4-line',
    exam: 'ri-file-list-3-line',
    passport: 'ri-passport-line',
    student: 'ri-graduation-cap-line',
    idcard: 'ri-id-card-line',
    social: 'ri-shield-check-line',
    marriage: 'ri-heart-2-line',
    vehicle: 'ri-car-line',
  };
  const trusts = [
    { text: '自动合规检测', icon: '/static/zjz/tab/tools_active.png' },
    { text: '原图加密', icon: '/static/zjz/tab/gallery_active.png' },
    { text: '24小时清理', icon: '/static/zjz/tab/home_active.png' },
  ];

  onMounted(async () => {
    try { statusBarH.value = uni.getSystemInfoSync().statusBarHeight || 20; } catch (e) { /* noop */ }
    if (!uni.getStorageSync('zjz_perm_asked')) showPerm.value = true;
    try {
      const [specs, scenarios] = await Promise.all([
        zjzSpec.list({ hot: '1', page_size: 8 }).catch(() => null),
        zjzContent.scenarios().catch(() => null),
      ]);
      if (Array.isArray(scenarios) && scenarios.length) {
        usageScenarios.value = scenarios.map((s) => ({
          id: s.id || s.code,
          name: s.name,
          desc: s.desc || '',
          icon: s.icon || '',
          bg: s.bg || '',
          color: s.color || '',
        }));
      }
      const list = specs?.list || [];
      // 首页常用卡优先取一寸/二寸/公务员/教资
      const prefer = ['1-inch', '2-inch', 'civil', 'teacher'];
      const rank = (code) => { const i = prefer.indexOf(code); return i < 0 ? 999 : i; };
      const sorted = [...list].sort((a, b) => rank(a.code) - rank(b.code));
      const picked = sorted.filter((s) => !/-w$|-b$|-r$/.test(s.code || '')).slice(0, 4);
      if (picked.length) {
        commonSpecs.value = picked.map((s) => ({
          id: s.code || s.id,
          code: s.code,
          name: (s.name || '').replace(/照$/, '').replace(/(白|蓝|红)底$/, ''),
          size: s.size || s.print || '',
          px: s.px || '',
          colors: s.colors?.length ? s.colors : s.bg_colors?.length ? s.bg_colors : ['#FFFFFF', '#448AFF', '#E53935', '#98A2B3'],
        }));
      }
      await zjzContent.banners().catch(() => null);
    } catch (e) { console.warn('home api fallback mock', e); }
  });

  function closePerm() { showPerm.value = false; uni.setStorageSync('zjz_perm_asked', 1); }
  function allowPartial() { closePerm(); }
  function allowAll() { closePerm(); }
  function denyPerm() { closePerm(); }
  function onPurposeScroll(e) { purposeDot.value = Math.min(Math.round((e.detail?.scrollLeft || 0) / 152), 3); }
  function goVip() { uni.navigateTo({ url: '/pages/zjz/member/plans' }); }
  function goGallery() { uni.switchTab({ url: '/pages/zjz/gallery/index' }); }
  function goSpec() { uni.navigateTo({ url: '/pages/zjz/spec/list' }); }
  function goStart() { goSpec(); }
  function goCamera() { goMake(commonSpecs.value[0] || { code: '1-inch', name: '一寸' }); }
  function onPurpose(item) { uni.navigateTo({ url: `/pages/zjz/spec/list?tab=${encodeURIComponent(item.name)}` }); }
  function onSpec(spec) { goMake({ code: spec.code || spec.id, name: spec.name, print: spec.size, px: spec.px }); }
</script>

<style lang="scss" scoped>
  @import '../common/theme.scss';
  .page { height: 100vh; height: 100dvh; min-height: 100vh; background: $bg; display: flex; flex-direction: column; overflow: hidden; }
  .header { background: rgba(255,255,255,.96); border-bottom: 1rpx solid rgba(233,235,243,.8); flex-shrink: 0; }
  .header-inner { height: 92rpx; padding: 0 28rpx; display: flex; align-items: center; justify-content: space-between; }
  .brand { font-size: 34rpx; font-weight: 800; letter-spacing: -1rpx; color: $text; }
  .header-actions { display: flex; align-items: center; gap: 22rpx; font-size: 25rpx; }
  .vip-btn { display: flex; align-items: center; gap: 8rpx; color: #ed8900; font-weight: 650; line-height: 1; }
  .vip-crown { width: 32rpx; height: 32rpx; display: flex; align-items: center; justify-content: center; font-size: 31rpx; color: #f59e0b; }
  .divider { width: 1rpx; height: 30rpx; background: $border; }
  .works-link { color: $muted; }
  .scroll { flex: 1; min-height: 0; height: 0; }
  .hero { padding: 42rpx 28rpx 8rpx; display: flex; align-items: center; gap: 18rpx; }
  .hero-copy { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .eyebrow { align-self: flex-start; color: $primary; background: $primary-soft; border-radius: 999rpx; padding: 8rpx 14rpx; font-size: 19rpx; font-weight: 700; margin-bottom: 16rpx; }
  .hero-title { color: $text; font-size: 35rpx; line-height: 1.27; font-weight: 800; letter-spacing: -1rpx; white-space: nowrap; }
  .hero-title.accent { color: $primary; margin-bottom: 19rpx; }
  .hero-desc { color: $muted; font-size: 22rpx; line-height: 1.75; white-space: nowrap; }
  .hero-visual { width: 260rpx; height: 190rpx; border-radius: 28rpx; overflow: hidden; position: relative; background: #e8efff; box-shadow: $shadow; }
  .hero-visual image { width: 100%; height: 100%; }
  .ai-pill { position: absolute; right: 12rpx; top: 12rpx; border-radius: 999rpx; padding: 5rpx 12rpx; color: #fff; background: rgba(81,71,238,.9); font-size: 17rpx; font-weight: 800; }
  .hero-dots, .carousel-dots { display: flex; justify-content: center; gap: 10rpx; padding: 12rpx 0 22rpx; view { width: 12rpx; height: 12rpx; border-radius: 99rpx; background: #d8dce7; } view.on { width: 38rpx; background: $primary; } }
  .actions { padding: 0 28rpx; display: flex; flex-direction: column; gap: 18rpx; }
  .btn-primary { @include primary-button; gap: 15rpx; image { width: 38rpx; height: 38rpx; filter: brightness(0) invert(1); } }
  .btn-secondary { height: 86rpx; border-radius: 28rpx; border: 2rpx solid rgba(81,71,238,.32); background: #fff; color: $primary; display: flex; align-items: center; justify-content: center; gap: 14rpx; font-size: 29rpx; font-weight: 650; image { width: 36rpx; height: 36rpx; } }
  .trust-row { margin: 34rpx 28rpx 42rpx; display: flex; align-items: center; justify-content: space-between; }
  .trust-item { display: flex; align-items: center; gap: 9rpx; color: $muted; font-size: 20rpx; }
  .trust-icon image { width: 28rpx; height: 28rpx; }
  .section { margin-bottom: 42rpx; }
  .section-hd { padding: 0 28rpx 22rpx; display: flex; align-items: center; justify-content: space-between; }
  .section-title { font-size: 31rpx; font-weight: 800; color: $text; }
  .more { display: flex; align-items: center; gap: 10rpx; color: $light; font-size: 23rpx; }
  .purpose-scroll { width: 100%; }
  .purpose-list { display: flex; gap: 18rpx; padding: 0 28rpx 10rpx; width: max-content; }
  .purpose-card { width: 272rpx; padding: 25rpx 24rpx 27rpx; @include card-surface; display: flex; flex-direction: column; }
  .purpose-icon { width: 72rpx; height: 72rpx; border-radius: 24rpx; background: #f0efff; color: $primary; display: flex; align-items: center; justify-content: center; margin-bottom: 20rpx; text { font-size: 40rpx; } }
  .purpose-icon.tone-1 { background: #edf5ff; } .purpose-icon.tone-2 { background: #eafbf4; }
  .purpose-title { font-size: 27rpx; color: $text; font-weight: 750; }
  .purpose-sub { margin-top: 8rpx; color: $light; font-size: 20rpx; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .carousel-dots { padding: 18rpx 0 0; }
  .specs-section { padding-bottom: 10rpx; }
  .specs-grid { padding: 0 28rpx; display: grid; grid-template-columns: 1fr 1fr; gap: 18rpx; }
  .spec-card { @include card-surface; padding: 26rpx 24rpx; }
  .spec-hd { display: flex; justify-content: space-between; align-items: center; color: $light; }
  .spec-name { color: $text; font-size: 28rpx; font-weight: 750; }
  .spec-dim { display: block; margin-top: 13rpx; color: $light; font-size: 19rpx; white-space: nowrap; }
  .color-row { margin-top: 23rpx; display: flex; align-items: center; justify-content: space-between; color: $light; font-size: 20rpx; }
  .color-dots { display: flex; gap: 8rpx; view { width: 26rpx; height: 26rpx; border-radius: 50%; } view.white { border: 1rpx solid $border; } }
  .safe-bottom { height: calc(28rpx + env(safe-area-inset-bottom)); }
  .mask { position: fixed; inset: 0; z-index: 100; background: rgba(17,22,39,.52); display: flex; align-items: flex-end; padding: 28rpx; }
  .perm-dialog { width: 100%; border-radius: 36rpx; background: #fff; padding: 40rpx 34rpx calc(32rpx + env(safe-area-inset-bottom)); display: flex; flex-direction: column; align-items: center; image { width: 88rpx; height: 88rpx; border-radius: 24rpx; margin-bottom: 22rpx; } }
  .perm-title { font-size: 32rpx; font-weight: 800; color: $text; }
  .perm-desc { margin: 16rpx 0 30rpx; color: $muted; font-size: 23rpx; line-height: 1.65; text-align: center; }
  .perm-primary { @include primary-button; width: 100%; height: 88rpx; }
  .perm-secondary { width: 100%; height: 80rpx; display: flex; align-items: center; justify-content: center; margin-top: 12rpx; color: $primary; font-weight: 650; }
  .perm-deny { margin-top: 5rpx; color: $light; font-size: 23rpx; }
</style>
