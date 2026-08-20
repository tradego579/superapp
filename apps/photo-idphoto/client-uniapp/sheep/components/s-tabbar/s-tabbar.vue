<template>
  <view class="u-page__item" v-if="tabbar?.list.length > 0">
    <su-tabbar
      :value="path"
      :fixed="true"
      :placeholder="true"
      :safeAreaInsetBottom="true"
      :inactiveColor="tabbar.inactiveColor"
      :activeColor="tabbar.activeColor"
      :midTabBar="tabbar.mode === 2"
      :customStyle="tabbarStyle"
    >
      <su-tabbar-item
        v-for="(item, index) in tabbar.list"
        :key="item.text"
        :text="item.text"
        :name="item.url"
        :layout="tabbar.layout"
        :isCenter="getTabbarCenter(index)"
        :centerImage="sheep.$url.cdn(item.inactiveIcon)"
        @tap="sheep.$router.go(item.url)"
      >
        <template v-slot:active-icon>
          <image  v-if="tabbar.layout !== 2" class="u-page__item__slot-icon" :src="sheep.$url.cdn(item.activeIcon)"></image>
        </template>
        <template v-slot:inactive-icon>
          <image  v-if="tabbar.layout !== 2" class="u-page__item__slot-icon" :src="sheep.$url.cdn(item.inactiveIcon)"></image>
        </template>
      </su-tabbar-item>
    </su-tabbar>
  </view>
</template>

<script setup>
  import { computed, unref } from 'vue';
  import sheep from '@/sheep';

  const props = defineProps({
    path: String,
    default: '',
    // 覆盖全局底部导航配置（如店铺主页使用店铺装修的导航）
    config: {
      type: Object,
      default: null,
    },
  });

  const tabbar = computed(() => {
    if (props.config && Array.isArray(props.config.list) && props.config.list.length) {
      return props.config;
    }
    return sheep.$store('app').template.basic?.tabbar;
  });

  const tabbarStyle = computed(() => {
    const backgroundStyle = tabbar.value?.background || { type: 'color', bgColor: '#ffffff' };
    if (backgroundStyle.type == 'color') return { background: backgroundStyle.bgColor };
    if (backgroundStyle.type == 'image')
      return {
        background: `url(${sheep.$url.cdn(
          backgroundStyle.bgImage,
        )}) no-repeat top center / 100% auto`,
      };
  });

  const getTabbarCenter = (index) => {
    if (unref(tabbar).mode !== 2) return false;
    return unref(tabbar).list % 2 > 0
      ? Math.ceil(unref(tabbar).list.length / 2) === index + 1
      : false;
  };

</script>

<style lang="scss">
  .u-page {
    padding: 0;

    &__item {
      &__title {
        color: var(--textSize);
        background-color: #fff;
        padding: 15px;
        font-size: 15px;

        &__slot-title {
          color: var(--textSize);
          font-size: 14px;
        }
      }

      &__slot-icon {
        width: 25px;
        height: 25px;
      }
    }
  }
</style>
