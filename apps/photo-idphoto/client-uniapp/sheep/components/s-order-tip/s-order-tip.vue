<template>
  <view v-if="enabled && list.length" class="order-tip-wrap">
    <view class="order-tip-pill">
      <swiper class="order-tip-swiper" vertical autoplay circular :interval="2800" :duration="500">
        <swiper-item v-for="(item, idx) in list" :key="idx">
          <view class="order-tip-text ss-line-1">{{ item }}</view>
        </swiper-item>
      </swiper>
    </view>
  </view>
</template>

<script setup>
  import { computed } from 'vue';

  const props = defineProps({
    data: { type: Object, default: () => ({}) },
  });

  const enabled = computed(() => props.data?.enabled !== false);
  const list = computed(() => {
    const raw = props.data?.list || [];
    return raw.map((x) => (typeof x === 'string' ? x : x?.text || '')).filter(Boolean);
  });
</script>

<style lang="scss" scoped>
  .order-tip-wrap {
    padding: 0 24rpx 12rpx;
  }
  .order-tip-pill {
    display: inline-flex;
    max-width: 70%;
    height: 48rpx;
    padding: 0 20rpx;
    border-radius: 24rpx;
    background: rgba(0, 0, 0, 0.55);
  }
  .order-tip-swiper {
    height: 48rpx;
    width: 360rpx;
  }
  .order-tip-text {
    height: 48rpx;
    line-height: 48rpx;
    font-size: 22rpx;
    color: #fff;
  }
</style>
