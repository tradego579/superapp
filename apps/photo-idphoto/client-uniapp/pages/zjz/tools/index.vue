<template>
  <view class="page">
    <view class="header" :style="{ paddingTop: statusBarH + 'px' }">
      <view class="header-copy">
        <text class="title">实用工具</text>
        <text class="subtitle">让证件照处理更简单</text>
      </view>
    </view>

    <scroll-view scroll-y class="scroll" :show-scrollbar="false">
      <view v-for="cat in categories" :key="cat.title" class="section">
        <text class="sec-title">{{ cat.title }}</text>
        <view class="grid">
          <view
            v-for="t in cat.tools"
            :key="t.id"
            class="tool-card"
            @tap="onTool(t)"
          >
            <view class="tool-top">
              <view class="ico" :style="{ background: t.bg, color: t.color }">
                <text :class="t.icon" />
              </view>
              <text v-if="t.tag" class="tag" :class="{ vip: t.tag === 'VIP' }">{{ t.tag }}</text>
            </view>
            <text class="name">{{ t.name }}</text>
            <text class="desc">{{ t.desc }}</text>
          </view>
        </view>
      </view>

      <view class="safe" />
    </scroll-view>
  </view>
</template>

<script setup>
  import { ref, onMounted } from 'vue';
  import { getPhotoUser } from '@/sheep/request/photo';

  const statusBarH = ref(20);
  const categories = [
    {
      title: '照片编辑',
      tools: [
        { id: 'bg-change', name: '换背景', desc: '一键更换证件照底色', icon: 'ri-palette-line', color: '#ef4770', bg: '#fff0f4', tag: '热门', path: '/pages/zjz/tools/recolor' },
        { id: 'crop', name: '智能裁剪', desc: '按规格自动裁切', icon: 'ri-crop-2-line', color: '#e49a15', bg: '#fff8e9', path: '/pages/zjz/tools/resize' },
        { id: 'beauty', name: '自然美颜', desc: '肤色与光影智能优化', icon: 'ri-magic-line', color: '#dc4d9a', bg: '#fff0f8', path: '/pages/zjz/spec/list' },
        { id: 'face-detect', name: '合规检测', desc: '识别人脸与拍摄问题', icon: 'ri-scan-2-line', color: '#6759e8', bg: '#f1efff', path: '/pages/zjz/spec/list' },
      ],
    },
    {
      title: '批量处理',
      tools: [
        { id: 'batch-download', name: '批量下载', desc: '一次保存多张照片', icon: 'ri-download-2-line', color: '#3d83df', bg: '#edf5ff', path: '/pages/zjz/gallery/index' },
        { id: 'batch-layout', name: '排版打印', desc: '自动生成六寸排版', icon: 'ri-printer-line', color: '#18a57c', bg: '#eafbf5', path: '/pages/zjz/spec/list' },
        { id: 'batch-resize', name: '修改像素', desc: '精确调整图片尺寸', icon: 'ri-aspect-ratio-line', color: '#e5812b', bg: '#fff4e9', path: '/pages/zjz/tools/resize' },
        { id: 'batch-export', name: '修改大小', desc: '精确控制文件 KB', icon: 'ri-file-reduce-line', color: '#248fc4', bg: '#eaf8ff', path: '/pages/zjz/tools/compress' },
      ],
    },
    {
      title: '高级工具',
      tools: [
        { id: 'ai-enhance', name: '画质增强', desc: 'AI 超分辨率增强', icon: 'ri-hd-line', color: '#15966f', bg: '#eafbf5', tag: 'VIP', path: '/pages/zjz/member/plans' },
        { id: 'contrast', name: '光影校正', desc: '自动修正亮度对比度', icon: 'ri-contrast-2-line', color: '#68748a', bg: '#f2f4f8', path: '/pages/zjz/spec/list' },
        { id: 'remove-bg', name: '透明背景', desc: '导出 PNG 透明底', icon: 'ri-image-edit-line', color: '#6657e4', bg: '#f1efff', tag: 'VIP', path: '/pages/zjz/member/plans' },
        { id: 'compress', name: '智能压缩', desc: '清晰度优先压缩', icon: 'ri-file-zip-line', color: '#5147ee', bg: '#efefff', path: '/pages/zjz/tools/compress' },
      ],
    },
  ];

  onMounted(() => {
    try {
      statusBarH.value = uni.getSystemInfoSync().statusBarHeight || 20;
    } catch (e) { /* ignore */ }
  });

  function onTool(t) {
    if (t.tag === 'VIP') {
      const u = getPhotoUser();
      if (!u?.isVip) {
        uni.navigateTo({ url: '/pages/zjz/member/plans' });
        return;
      }
    }
    if (t.path?.includes('gallery')) {
      uni.switchTab({ url: t.path });
      return;
    }
    if (t.path) uni.navigateTo({ url: t.path });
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
    padding: 22rpx 30rpx 28rpx;
  }
  .header-copy { display: flex; flex-direction: column; gap: 7rpx; }
  .title {
    display: block;
    font-size: 36rpx;
    font-weight: 800;
    color: $text;
  }
  .subtitle { color: $muted; font-size: 22rpx; }
  .scroll {
    flex: 1;
    min-height: 0;
    height: 0;
  }
  .section {
    padding: 40rpx 32rpx 8rpx;
  }
  .sec-title {
    display: block;
    font-size: 28rpx;
    font-weight: 700;
    color: $text;
    margin-bottom: 24rpx;
    padding-left: 8rpx;
  }
  .grid {
    display: flex;
    flex-wrap: wrap;
    gap: 20rpx;
  }
  .tool-card {
    width: calc(50% - 10rpx);
    box-sizing: border-box;
    @include card-surface;
    padding: 28rpx;
  }
  .tool-top {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 16rpx;
  }
  .ico {
    width: 72rpx;
    height: 72rpx;
    border-radius: 20rpx;
    display: flex;
    align-items: center;
    justify-content: center;
    text { font-size: 38rpx; }
  }
  .tag {
    font-size: 18rpx;
    padding: 4rpx 10rpx;
    border-radius: 8rpx;
    background: rgba(79, 70, 229, 0.1);
    color: $primary;
    &.vip {
      background: $vip;
      color: $vip-fg;
    }
  }
  .name {
    display: block;
    font-size: 28rpx;
    font-weight: 600;
    color: $text;
    margin-bottom: 6rpx;
  }
  .desc {
    display: block;
    font-size: 20rpx;
    color: $muted;
  }
  .safe {
    height: calc(40rpx + env(safe-area-inset-bottom));
  }
</style>
