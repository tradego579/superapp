<template>
  <view
    class="image-block"
    :style="wrapStyle"
    @tap="onTap"
  >
    <su-image :src="imgSrc" mode="widthFix"></su-image>
  </view>
</template>

<script setup>
  import { computed } from 'vue';
  import sheep from '@/sheep';

  const props = defineProps({
    data: {
      type: Object,
      default: () => ({}),
    },
    styles: {
      type: Object,
      default: () => ({}),
    },
  });

  const imgSrc = computed(() => {
    const src = props.data?.src || '';
    if (!src) return '';
    if (src.startsWith('/static') || src.startsWith('static/')) {
      return sheep.$url.static(src.startsWith('/') ? src : `/${src}`);
    }
    return sheep.$url.cdn(src);
  });

  const wrapStyle = computed(() => {
    const r = Number(props.data?.borderRadius || 0);
    if (!r) return {};
    return { borderRadius: r * 2 + 'rpx', overflow: 'hidden' };
  });

  function onTap() {
    const url = props.data?.url;
    if (!url) {
      uni.showToast({ title: '未配置跳转链接', icon: 'none' });
      return;
    }
    sheep.$router.go(url);
  }
</script>

<style lang="scss" scoped>
  .image-block {
    width: 100%;
  }
</style>
