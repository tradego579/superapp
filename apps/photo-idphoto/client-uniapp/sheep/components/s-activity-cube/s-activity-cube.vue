<template>
  <view class="activity-cube" :style="wrapStyle">
    <view class="cube-left" :style="{ borderRadius: radius + 'rpx' }" @tap="go(data.left?.url)">
      <image class="cube-img" :src="resolveSrc(data.left?.src)" mode="aspectFill" />
    </view>
    <view class="cube-right" :style="{ gap: gap + 'rpx' }">
      <view
        v-for="(item, idx) in rightList"
        :key="idx"
        class="cube-right-item"
        :style="{ borderRadius: radius + 'rpx' }"
        @tap="go(item.url)"
      >
        <image class="cube-img" :src="resolveSrc(item.src)" mode="aspectFill" />
      </view>
    </view>
  </view>
</template>

<script setup>
  import { computed } from 'vue';
  import sheep from '@/sheep';

  const props = defineProps({
    data: { type: Object, default: () => ({}) },
    styles: { type: Object, default: () => ({}) },
  });

  const rightList = computed(() => props.data?.right || []);
  const gap = computed(() => Number(props.data?.gap ?? 12));
  const radius = computed(() => Number(props.data?.borderRadius ?? 12) * 2);
  const wrapStyle = computed(() => ({ gap: gap.value + 'rpx' }));

  function resolveSrc(src = '') {
    if (!src) return '';
    if (src.startsWith('/static') || src.startsWith('static/')) {
      return sheep.$url.static(src.startsWith('/') ? src : `/${src}`);
    }
    return sheep.$url.cdn(src);
  }

  function go(url) {
    if (!url) {
      uni.showToast({ title: '未配置跳转链接', icon: 'none' });
      return;
    }
    sheep.$router.go(url);
  }
</script>

<style lang="scss" scoped>
  .activity-cube {
    display: flex;
    flex-direction: row;
    height: 320rpx;
  }
  .cube-left {
    flex: 1;
    overflow: hidden;
    background: #f5f5f5;
  }
  .cube-right {
    flex: 1;
    display: flex;
    flex-direction: column;
  }
  .cube-right-item {
    flex: 1;
    overflow: hidden;
    background: #f5f5f5;
  }
  .cube-img {
    width: 100%;
    height: 100%;
    display: block;
  }
</style>
