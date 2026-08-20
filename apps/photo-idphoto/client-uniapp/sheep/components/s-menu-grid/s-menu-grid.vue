<template>
  <uni-grid :showBorder="Boolean(data.border)" :column="data.col || 5">
    <uni-grid-item
      v-for="(item, index) in data.list"
      :key="index"
      @tap="sheep.$router.go(item.url)"
    >
      <view class="grid-item-box ss-flex ss-flex-col ss-row-center ss-col-center">
        <view class="img-box" :class="{ circular: data.circular }">
          <view
            class="tag-box"
            v-if="item.badge?.show"
            :style="[{ background: item.badge.bgColor, color: item.badge.color }]"
          >
            {{ item.badge.text }}
          </view>
          <image
            class="menu-image"
            :class="{ circular: data.circular }"
            :style="iconStyle"
            :src="sheep.$url.cdn(item.src)"
            mode="aspectFill"
          />
        </view>

        <view class="title-box ss-flex ss-flex-col ss-row-center ss-col-center">
          <view class="grid-text" :style="[{ color: item.title?.color || '#333' }]">
            {{ item.title?.text }}
          </view>
          <view
            v-if="item.tip?.text"
            class="grid-tip"
            :style="[{ color: item.tip?.color || '#999' }]"
          >
            {{ item.tip.text }}
          </view>
        </view>
      </view>
    </uni-grid-item>
  </uni-grid>
</template>

<script setup>
  import { computed } from 'vue';
  import sheep from '@/sheep';

  const props = defineProps({
    data: {
      type: Object,
      default() {},
    },
  });

  const iconStyle = computed(() => {
    const size = Number(props.data?.iconSize || (props.data?.circular ? 88 : 48));
    return {
      width: size + 'rpx',
      height: size + 'rpx',
    };
  });
</script>

<style lang="scss" scoped>
  .menu-image {
    width: 48rpx;
    height: 48rpx;
  }
  .menu-image.circular {
    border-radius: 50%;
  }
  .grid-item-box {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    padding: 16rpx 0 12rpx;
    .img-box {
      position: relative;
      &.circular {
        border-radius: 50%;
        overflow: hidden;
      }
      .tag-box {
        position: absolute;
        z-index: 2;
        top: 0;
        right: 0;
        font-size: 2em;
        line-height: 1;
        padding: 0.4em 0.6em 0.3em;
        transform: scale(0.4) translateX(0.5em) translatey(-0.6em);
        transform-origin: 100% 0;
        border-radius: 200rpx;
        white-space: nowrap;
      }
    }

    .title-box {
      margin-top: 10rpx;
      .grid-text {
        font-size: 24rpx;
        white-space: nowrap;
      }
      .grid-tip {
        font-size: 22rpx;
        white-space: nowrap;
        text-align: center;
      }
    }
  }
</style>
