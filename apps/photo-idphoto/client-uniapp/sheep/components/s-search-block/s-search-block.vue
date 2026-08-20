<template>
  <view class="mm-search" v-if="!navbar && data.showButton">
    <view class="mm-search-inner" :style="{ borderRadius: (data.borderRadius || 20) + 'rpx' }">
      <image
        v-if="data.searchIcon"
        class="mm-search-icon"
        :src="sheep.$url.cdn(data.searchIcon)"
        mode="aspectFit"
      />
      <view v-else class="mm-search-icon-font _icon-search" />
      <input
        class="mm-search-input"
        type="text"
        confirm-type="search"
        :placeholder="data.placeholder || '输入搜索关键词'"
        placeholder-class="mm-ph"
        v-model="state.searchVal"
        @confirm="doSearch"
      />
      <button
        class="ss-reset-button mm-search-btn"
        :style="{ background: data.buttonColor || '#ff5600' }"
        @tap.stop="doSearch"
      >
        {{ data.buttonText || '搜索' }}
      </button>
    </view>
  </view>
  <view
    v-else
    class="search-content ss-flex ss-col-center ss-row-between"
    @tap="click"
    :style="[
      {
        borderRadius: radius + 'px',
        background: elBackground,
        height: height + 'px',
        width: width,
      },
    ]"
    :class="[{ 'border-content': navbar }]"
  >
    <view class="ss-flex ss-col-center" v-if="navbar">
      <view class="search-icon _icon-search ss-m-l-10" :style="[{ color: props.iconColor }]"></view>
      <view class="search-input ss-flex-1 ss-line-1" :style="[{ color: fontColor, width: width }]">
        {{ placeholder }}
      </view>
    </view>
    <uni-search-bar
      v-if="!navbar"
      class="ss-flex-1"
      :radius="data.borderRadius"
      :placeholder="data.placeholder"
      cancelButton="none"
      clearButton="none"
      @confirm="onSearch"
      v-model="state.searchVal"
    />
    <view class="keyword-link ss-flex">
      <view v-for="(item, index) in data.keywords" :key="index">
        <view
          class="ss-m-r-16"
          :style="[{ color: item.color }]"
          @tap.stop="sheep.$router.go('/pages/goods/list', { keyword: item.text })"
          >{{ item.text }}</view
        >
      </view>
    </view>

    <view v-if="data.keywords && data.keywords.length && navbar" class="ss-flex">
      <button
        class="ss-reset-button keyword-btn"
        v-for="(item, index) in data.keywords"
        :key="index"
        :style="[{ color: item.color, marginRight: '10rpx' }]"
      >
        {{ item.text }}
      </button>
    </view>
  </view>
</template>

<script setup>
  import { reactive } from 'vue';
  import sheep from '@/sheep';

  const state = reactive({
    searchVal: '',
  });

  const emits = defineEmits(['click']);

  const props = defineProps({
    data: {
      type: Object,
      default: () => ({}),
    },
    elBackground: {
      type: String,
      default: '',
    },
    height: {
      type: Number,
      default: 36,
    },
    iconColor: {
      type: String,
      default: '#b0b3bf',
    },
    fontColor: {
      type: String,
      default: '#b0b3bf',
    },
    placeholder: {
      type: String,
      default: '这是一个搜索框',
    },
    radius: {
      type: Number,
      default: 10,
    },
    width: {
      type: String,
      default: '100%',
    },
    navbar: {
      type: Boolean,
      default: true,
    },
  });

  const click = () => {
    emits('click');
  };

  function doSearch() {
    const keyword = (state.searchVal || '').trim();
    sheep.$router.go('/pages/goods/list', keyword ? { keyword } : {});
  }

  function onSearch(e) {
    if (e.value) {
      sheep.$router.go('/pages/goods/list', { keyword: e.value });
      setTimeout(() => {
        state.searchVal = '';
      }, 100);
    }
  }
</script>

<style lang="scss" scoped>
  .mm-search {
    width: 100%;
  }
  .mm-search-inner {
    display: flex;
    align-items: center;
    height: 72rpx;
    background: #f5f5f5;
    padding: 0 8rpx 0 20rpx;
    overflow: hidden;
  }
  .mm-search-icon {
    width: 32rpx;
    height: 32rpx;
    margin-right: 12rpx;
    flex-shrink: 0;
  }
  .mm-search-icon-font {
    font-size: 32rpx;
    color: #b0b3bf;
    margin-right: 12rpx;
  }
  .mm-search-input {
    flex: 1;
    min-width: 0;
    height: 72rpx;
    font-size: 28rpx;
    color: #333;
  }
  .mm-ph {
    color: #b0b3bf;
  }
  .mm-search-btn {
    flex-shrink: 0;
    height: 56rpx;
    line-height: 56rpx;
    padding: 0 28rpx;
    border-radius: 12rpx;
    color: #fff;
    font-size: 28rpx;
    font-weight: 600;
  }

  .border-content {
    border: 2rpx solid #eee;
  }

  .search-content {
    flex: 1;
    position: relative;

    .search-icon {
      font-size: 38rpx;
      margin-right: 20rpx;
    }

    .keyword-link {
      position: absolute;
      right: 16rpx;
      top: 18rpx;
    }

    .search-input {
      font-size: 28rpx;
    }
  }
</style>
