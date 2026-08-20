<template>
  <view class="page">
    <!-- 头部 -->
    <view class="hero" :style="{ paddingTop: statusBarH + 24 + 'px' }">
      <view class="blob a" />
      <view class="blob b" />
      <view class="hero-row">
        <template v-if="loggedIn">
          <view class="avatar">
            <text class="avatar-ico ri-camera-line" />
          </view>
          <view class="info">
            <view class="name-row">
              <text class="name">{{ user.name }}</text>
              <text v-if="user.isVip" class="vip-badge"><text class="ri-vip-crown-2-line" /> VIP</text>
            </view>
            <text class="phone">{{ user.phone || ('ID:' + user.id) }}</text>
          </view>
          <view class="gear" @tap="goTools"><text class="ri-settings-3-line" /></view>
        </template>
        <template v-else>
          <view class="avatar">
            <text class="avatar-ico dim ri-user-3-line" />
          </view>
          <view class="info">
            <text class="name">未登录</text>
            <text class="phone">登录后享受更多服务</text>
          </view>
          <view class="login-btn" @tap="goLogin">去登录</view>
        </template>
      </view>

      <view v-if="loggedIn" class="stats">
        <view class="stat">
          <text class="stat-num">{{ user.isVip ? '∞' : '12' }}</text>
          <text class="stat-label">制作次数</text>
        </view>
        <view class="stat">
          <text class="stat-num">8</text>
          <text class="stat-label">已下载</text>
        </view>
        <view class="stat">
          <text class="stat-num">{{ user.isVip ? '∞' : '1' }}</text>
          <text class="stat-label">剩余次数</text>
        </view>
      </view>
    </view>

    <scroll-view scroll-y class="scroll" :show-scrollbar="false">
      <!-- VIP 入口 -->
      <view v-if="loggedIn && !user.isVip" class="vip-entry" @tap="goPlans">
        <view class="vip-left">
          <text class="vip-crown ri-vip-crown-2-line" />
          <view>
            <text class="vip-title">开通VIP会员</text>
            <text class="vip-sub">无限制作 · 高清下载</text>
          </view>
        </view>
        <text class="chev gold">›</text>
      </view>

      <!-- 最近制作 -->
      <view v-if="loggedIn" class="block">
        <view class="block-hd">
          <text class="block-title">最近制作</text>
          <view class="more" @tap="goGallery">
            <text>全部</text>
            <text class="chev">›</text>
          </view>
        </view>
        <scroll-view scroll-x class="recent-scroll" :show-scrollbar="false">
          <view class="recent-list">
            <view v-for="p in recentPhotos" :key="p.id" class="recent-item">
              <view class="recent-thumb" :style="{ backgroundColor: p.bg }">
                <view class="sil" />
              </view>
              <text class="recent-name">{{ p.name }}</text>
            </view>
          </view>
        </scroll-view>
      </view>

      <!-- 菜单 -->
      <view class="block menus">
        <view v-for="sec in menuSections" :key="sec.section" class="menu-sec">
          <text class="sec-label">{{ sec.section }}</text>
          <view class="menu-card">
            <view
              v-for="(item, idx) in sec.items"
              :key="item.id"
              class="menu-row"
              :class="{ border: idx > 0 }"
              @tap="onMenu(item)"
            >
              <view class="menu-ico"><text :class="['menu-glyph', item.icon]" /></view>
              <text class="menu-label">{{ item.label }}</text>
              <text v-if="item.badge" class="menu-badge">{{ item.badge }}</text>
              <text class="chev">›</text>
            </view>
          </view>
        </view>
      </view>

      <view v-if="loggedIn" class="logout" @tap="logout">退出登录</view>
      <text class="ver">智能证件照 v2.1.0</text>
      <view class="safe" />
    </scroll-view>
  </view>
</template>

<script setup>
  import { reactive, ref, computed } from 'vue';
  import { onShow } from '@dcloudio/uni-app';
  import { getPhotoUser, getPhotoToken, clearPhotoSession } from '@/sheep/request/photo';
  import { refreshVipToStorage } from '@/sheep/api/zjz';

  const statusBarH = ref(20);
  try {
    statusBarH.value = uni.getSystemInfoSync().statusBarHeight || 20;
  } catch (e) { /* ignore */ }

  const user = reactive({
    name: '未登录',
    id: '--------',
    phone: '',
    isVip: false,
    expire: '',
  });
  const loggedIn = ref(false);

  const recentPhotos = [
    { id: '1', name: '一寸白底', bg: '#FFFFFF' },
    { id: '2', name: '护照照片', bg: '#FFFFFF' },
    { id: '3', name: '二寸蓝底', bg: '#438EDB' },
    { id: '4', name: '驾照照片', bg: '#FFFFFF' },
  ];

  const menuSections = computed(() => [
    {
      section: '照片管理',
      items: [
        { id: 'photos', label: '我的照片', icon: 'ri-image-line', action: 'gallery', badge: '12张' },
        { id: 'downloads', label: '下载记录', icon: 'ri-download-2-line', action: 'gallery' },
        { id: 'history', label: '制作历史', icon: 'ri-history-line', action: 'gallery' },
      ],
    },
    {
      section: '会员服务',
      items: [
        {
          id: 'vip',
          label: 'VIP会员',
          icon: 'ri-vip-crown-2-line',
          action: 'plans',
          badge: user.isVip ? '已开通' : '未开通',
        },
        { id: 'subscription', label: '订阅管理', icon: 'ri-bank-card-line', path: '/pages/zjz/member/subscription' },
      ],
    },
    {
      section: '帮助与支持',
      items: [
        { id: 'settings', label: '设置', icon: 'ri-settings-3-line', action: 'tools' },
        { id: 'help', label: '帮助与反馈', icon: 'ri-customer-service-2-line', path: '/pages/zjz/content/agreement?type=user' },
        { id: 'privacy', label: '隐私政策', icon: 'ri-shield-check-line', path: '/pages/zjz/content/agreement?type=privacy' },
        { id: 'about', label: '关于我们', icon: 'ri-information-line', path: '/pages/zjz/content/agreement?type=user' },
        { id: 'feedback', label: '意见反馈', icon: 'ri-feedback-line', path: '/pages/zjz/content/agreement?type=user' },
      ],
    },
  ]);

  onShow(async () => {
    if (getPhotoToken()) {
      await refreshVipToStorage().catch(() => null);
    }
    const u = getPhotoUser();
    loggedIn.value = !!getPhotoToken() && !!u;
    if (u) {
      user.name = u.name || '用户';
      user.id = u.id || '--------';
      user.phone = u.mobile ? String(u.mobile).replace(/(\d{3})\d{4}(\d{4})/, '$1****$2') : '';
      user.isVip = !!u.isVip;
      user.expire = u.expire || '';
    } else {
      user.name = '未登录';
      user.id = '--------';
      user.phone = '';
      user.isVip = false;
    }
  });

  function goLogin() {
    uni.navigateTo({ url: '/pages/zjz/auth/login' });
  }
  function goPlans() {
    uni.navigateTo({ url: '/pages/zjz/member/plans' });
  }
  function goGallery() {
    uni.switchTab({ url: '/pages/zjz/gallery/index' });
  }
  function goTools() {
    uni.switchTab({ url: '/pages/zjz/tools/index' });
  }
  function onMenu(item) {
    if (item.action === 'gallery') return goGallery();
    if (item.action === 'plans') return goPlans();
    if (item.action === 'tools') return goTools();
    if (item.path) {
      uni.navigateTo({ url: item.path });
      return;
    }
  }
  function logout() {
    clearPhotoSession();
    loggedIn.value = false;
    user.name = '未登录';
    user.isVip = false;
    uni.showToast({ title: '已退出', icon: 'none' });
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
  }
  .hero {
    position: relative;
    overflow: hidden;
    background: $bg;
    padding: 0 32rpx 34rpx;
    border-bottom: 1rpx solid rgba(233, 235, 243, 0.85);
  }
  .blob {
    display: none;
  }
  .hero-row {
    position: relative;
    display: flex;
    align-items: center;
    gap: 24rpx;
  }
  .avatar {
    width: 128rpx;
    height: 128rpx;
    border-radius: 34rpx;
    background: $primary-soft;
    border: 2rpx solid rgba(81, 71, 238, 0.12);
    display: flex;
    align-items: center;
    justify-content: center;
    color: $primary;
  }
  .avatar-ico {
    font-size: 58rpx;
    &.dim {
      opacity: 0.6;
    }
  }
  .info {
    flex: 1;
    min-width: 0;
  }
  .name-row {
    display: flex;
    align-items: center;
    gap: 12rpx;
    margin-bottom: 6rpx;
  }
  .name {
    font-size: 34rpx;
    font-weight: 700;
    color: $text;
  }
  .vip-badge {
    font-size: 18rpx;
    padding: 4rpx 12rpx;
    border-radius: 8rpx;
    background: $vip;
    color: $vip-fg;
  }
  .phone {
    display: block;
    font-size: 22rpx;
    color: $muted;
  }
  .gear {
    width: 64rpx;
    height: 64rpx;
    border-radius: 50%;
    background: $card;
    display: flex;
    align-items: center;
    justify-content: center;
    color: $muted;
    font-size: 28rpx;
    border: 1rpx solid $border;
    box-shadow: $shadow-sm;
  }
  .login-btn {
    padding: 12rpx 28rpx;
    border-radius: 999rpx;
    background: $primary;
    color: #fff;
    font-size: 26rpx;
    font-weight: 600;
    box-shadow: 0 8rpx 20rpx rgba(81, 71, 238, 0.2);
  }
  .stats {
    position: relative;
    display: flex;
    gap: 20rpx;
    margin-top: 36rpx;
  }
  .stat {
    flex: 1;
    background: $card;
    border: 1rpx solid $border;
    border-radius: 20rpx;
    padding: 20rpx 0;
    text-align: center;
  }
  .stat-num {
    display: block;
    color: $text;
    font-size: 34rpx;
    font-weight: 700;
  }
  .stat-label {
    display: block;
    margin-top: 4rpx;
    color: $muted;
    font-size: 20rpx;
  }

  .scroll {
    flex: 1;
    min-height: 0;
    height: 0;
    margin-top: 0;
  }
  .vip-entry {
    margin: 0 32rpx 24rpx;
    padding: 28rpx;
    border-radius: $radius;
    background: $vip;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .vip-left {
    display: flex;
    align-items: center;
    gap: 20rpx;
  }
  .vip-crown {
    font-size: 36rpx;
    color: $vip-fg;
  }
  .vip-title {
    display: block;
    font-size: 28rpx;
    font-weight: 600;
    color: $vip-fg;
  }
  .vip-sub {
    display: block;
    margin-top: 4rpx;
    font-size: 20rpx;
    color: rgba(212, 175, 55, 0.5);
  }
  .chev {
    color: $light;
    font-size: 32rpx;
    &.gold {
      color: rgba(212, 175, 55, 0.6);
    }
  }

  .block {
    padding: 0 32rpx 24rpx;
  }
  .block-hd {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20rpx;
  }
  .block-title {
    font-size: 28rpx;
    font-weight: 700;
    color: $text;
  }
  .more {
    display: flex;
    align-items: center;
    gap: 4rpx;
    font-size: 24rpx;
    color: $primary;
  }
  .recent-scroll {
    white-space: nowrap;
  }
  .recent-list {
    display: inline-flex;
    gap: 24rpx;
  }
  .recent-item {
    width: 128rpx;
  }
  .recent-thumb {
    width: 128rpx;
    height: 176rpx;
    border-radius: 16rpx;
    border: 1rpx solid $border;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .sil {
    width: 64rpx;
    height: 80rpx;
    border-radius: 40rpx 40rpx 8rpx 8rpx;
    background: rgba(0, 0, 0, 0.06);
  }
  .recent-name {
    display: block;
    margin-top: 8rpx;
    font-size: 20rpx;
    color: $muted;
    text-align: center;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .menu-sec {
    margin-bottom: 24rpx;
  }
  .sec-label {
    display: block;
    font-size: 22rpx;
    color: $muted;
    margin-bottom: 12rpx;
    padding-left: 8rpx;
  }
  .menu-card {
    background: $card;
    border-radius: $radius;
    overflow: hidden;
  }
  .menu-row {
    display: flex;
    align-items: center;
    gap: 24rpx;
    padding: 28rpx 32rpx;
    &.border {
      border-top: 1rpx solid $border;
    }
  }
  .menu-ico {
    width: 64rpx;
    height: 64rpx;
    border-radius: 16rpx;
    background: rgba(79, 70, 229, 0.1);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 28rpx;
    color: $primary;
  }
  .menu-label {
    flex: 1;
    font-size: 28rpx;
    color: $text;
  }
  .menu-badge {
    font-size: 20rpx;
    color: $muted;
    background: #f3f4f6;
    padding: 4rpx 12rpx;
    border-radius: 8rpx;
    margin-right: 8rpx;
  }

  .logout {
    margin: 8rpx 32rpx 24rpx;
    padding: 28rpx;
    text-align: center;
    border-radius: $radius;
    border: 1rpx solid rgba(255, 59, 48, 0.2);
    color: $danger;
    font-size: 28rpx;
    font-weight: 500;
    background: $card;
  }
  .ver {
    display: block;
    text-align: center;
    font-size: 20rpx;
    color: $muted;
    padding-bottom: 16rpx;
  }
  .safe {
    height: calc(24rpx + env(safe-area-inset-bottom));
  }
</style>
