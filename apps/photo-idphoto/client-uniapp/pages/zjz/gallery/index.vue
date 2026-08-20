<template>
  <view class="page">
    <view class="header" :style="{ paddingTop: statusBarH + 'px' }">
      <view class="header-inner">
        <text class="title">我的相册</text>
        <text class="badge">{{ list.length }} 张</text>
      </view>
    </view>

    <view v-if="!list.length" class="empty">
      <image class="empty-img" src="/static/zjz/empty-gallery-illustration.png" mode="aspectFit" />
      <text class="empty-tip">空空如也，快去拍一张吧！</text>
      <view class="cta" @tap="goHome">马上制作证件照</view>
    </view>

    <scroll-view v-else scroll-y class="scroll" :show-scrollbar="false">
      <view class="grid">
        <view
          v-for="(item, i) in list"
          :key="item.id || i"
          class="cell"
          @tap="preview(item)"
        >
          <view class="thumb-wrap" :style="{ backgroundColor: item.bg || '#fff' }">
            <image v-if="item.url" class="thumb" :src="item.url" mode="aspectFill" />
            <view v-else class="silhouette" />
            <view v-if="isVip" class="vip-mark"><text>V</text></view>
            <view class="label">
              <text>{{ item.name || '证件照' }}</text>
            </view>
          </view>
        </view>
      </view>
      <view class="safe" />
    </scroll-view>
  </view>
</template>

<script setup>
  import { ref, onMounted } from 'vue';
  import { onShow } from '@dcloudio/uni-app';
  import { zjzPhoto } from '@/sheep/api/zjz';
  import { getPhotoToken, getPhotoUser } from '@/sheep/request/photo';

  const statusBarH = ref(20);
  const list = ref([]);
  const isVip = ref(false);

  onMounted(() => {
    try {
      statusBarH.value = uni.getSystemInfoSync().statusBarHeight || 20;
    } catch (e) { /* ignore */ }
  });

  onShow(async () => {
    const u = getPhotoUser();
    isVip.value = !!u?.isVip;
    if (!getPhotoToken()) {
      const local = uni.getStorageSync('zjz_gallery') || [];
      list.value = local.length ? local : [];
      return;
    }
    try {
      const rows = await zjzPhoto.records();
      list.value = Array.isArray(rows) && rows.length ? rows : uni.getStorageSync('zjz_gallery') || [];
    } catch {
      list.value = uni.getStorageSync('zjz_gallery') || [];
    }
  });

  function goHome() {
    uni.switchTab({ url: '/pages/zjz/home/index' });
  }
  function preview(item) {
    if (item.url) {
      uni.previewImage({ urls: [item.url] });
      return;
    }
    uni.showToast({ title: item.name || '证件照', icon: 'none' });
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
  .header {
    background: $card;
    border-bottom: 1rpx solid $border;
  }
  .header-inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 24rpx 32rpx;
  }
  .title {
    font-size: 32rpx;
    font-weight: 700;
    color: $text;
  }
  .badge {
    font-size: 20rpx;
    color: $muted;
    background: #f3f4f6;
    padding: 6rpx 16rpx;
    border-radius: 999rpx;
  }
  .scroll {
    flex: 1;
    min-height: 0;
    height: 0;
  }
  .grid {
    display: flex;
    flex-wrap: wrap;
    padding: 12rpx;
    gap: 8rpx;
  }
  .cell {
    width: calc(33.333% - 6rpx);
  }
  .thumb-wrap {
    position: relative;
    width: 100%;
    padding-top: 133%;
    border-radius: 16rpx;
    overflow: hidden;
    border: 1rpx solid rgba(229, 231, 235, 0.6);
  }
  .thumb {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }
  .silhouette {
    position: absolute;
    left: 50%;
    top: 42%;
    transform: translate(-50%, -50%);
    width: 64rpx;
    height: 84rpx;
    border-radius: 40rpx 40rpx 8rpx 8rpx;
    background: rgba(0, 0, 0, 0.06);
  }
  .vip-mark {
    position: absolute;
    top: 8rpx;
    right: 8rpx;
    width: 28rpx;
    height: 28rpx;
    border-radius: 6rpx;
    background: linear-gradient(135deg, #fbbf24, #d97706);
    color: #fff;
    font-size: 16rpx;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .label {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    padding: 24rpx 12rpx 12rpx;
    background: linear-gradient(to top, rgba(0, 0, 0, 0.4), transparent);
    font-size: 18rpx;
    color: #fff;
    font-weight: 500;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .empty {
    padding: 120rpx 40rpx 0;
    display: flex;
    flex-direction: column;
    align-items: center;
  }
  .empty-img {
    width: 360rpx;
    height: 286rpx;
  }
  .empty-tip {
    margin-top: 18rpx;
    color: $muted;
    font-size: 28rpx;
    font-weight: 500;
  }
  .cta {
    margin-top: 44rpx;
    width: 520rpx;
    height: 88rpx;
    line-height: 88rpx;
    text-align: center;
    background: $primary;
    color: #fff;
    border-radius: 28rpx;
    font-size: 30rpx;
    font-weight: 700;
    box-shadow: $shadow-primary;
  }
  .safe {
    height: calc(24rpx + env(safe-area-inset-bottom));
  }
</style>
