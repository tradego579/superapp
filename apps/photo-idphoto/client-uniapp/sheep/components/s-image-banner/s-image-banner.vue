<template>
  <view class="banner-wrap" :style="wrapStyle">
    <su-swiper
      :list="imgList"
      :dotStyle="dotMap[data.indicator]"
      imageMode="widthFix"
      dotCur="bg-mask-40"
      :seizeHeight="300"
      :autoplay="data.autoplay"
      :interval="Number(data.interval || 5) * 1000"
    />
  </view>
</template>

<script setup>
  import { computed } from 'vue';
  import sheep from '@/sheep';

  const dotMap = {
    1: 'long',
    2: 'tag',
  };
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

  const imgList = computed(() =>
    (props.data.list || []).map((item) => ({
      ...item,
      src: sheep.$url.cdn(item.src),
      poster: sheep.$url.cdn(item.poster),
    })),
  );

  const wrapStyle = computed(() => {
    const r = Number(props.data?.borderRadius || 0);
    if (!r) return {};
    return { borderRadius: r * 2 + 'rpx', overflow: 'hidden' };
  });
</script>

<style>
  .banner-wrap {
    width: 100%;
  }
</style>
