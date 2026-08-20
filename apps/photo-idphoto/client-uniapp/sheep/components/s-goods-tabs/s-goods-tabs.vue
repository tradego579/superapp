<template>
  <view class="goods-tabs">
    <scroll-view scroll-x class="tabs-scroll" :show-scrollbar="false">
      <view class="tabs-row">
        <view
          v-for="(tab, idx) in tabs"
          :key="idx"
          class="tab-item"
          :class="{ active: idx === active }"
          @tap="switchTab(idx)"
        >
          <view class="tab-title">{{ tab.title }}</view>
          <view class="tab-sub" :class="{ 'sub-pill': idx === active }">{{ tab.subtitle }}</view>
        </view>
      </view>
    </scroll-view>

    <view class="goods-wrap" v-if="goodsList.length">
      <view class="goods-col">
        <channel-goods-card
          v-for="item in leftList"
          :key="'l' + item.id"
          :data="item"
          @click="goDetail"
        />
      </view>
      <view class="goods-col">
        <channel-goods-card
          v-for="item in rightList"
          :key="'r' + item.id"
          :data="item"
          @click="goDetail"
        />
      </view>
    </view>
    <view v-else class="empty">暂无商品</view>
  </view>
</template>

<script setup>
  import { computed, onMounted, ref, watch } from 'vue';
  import sheep from '@/sheep';
  import channelGoodsCard from '@/pages/index/components/channel-goods-card.vue';

  const props = defineProps({
    data: { type: Object, default: () => ({}) },
    styles: { type: Object, default: () => ({}) },
  });

  const active = ref(0);
  const goodsList = ref([]);

  const tabs = computed(() => props.data?.tabs || []);
  const leftList = computed(() => goodsList.value.filter((_, i) => i % 2 === 0));
  const rightList = computed(() => goodsList.value.filter((_, i) => i % 2 === 1));

  async function loadGoods() {
    const tab = tabs.value[active.value] || {};
    const pageSize = props.data?.pageSize || 10;
    const params = {
      page: 1,
      list_rows: pageSize,
    };
    if (tab.category_id) params.category_id = tab.category_id;
    if (tab.keyword) params.keyword = tab.keyword;
    try {
      const { data } = await sheep.$api.goods.list(params);
      const list = data?.list || data?.data || data || [];
      goodsList.value = Array.isArray(list) ? list : [];
    } catch (e) {
      goodsList.value = [];
    }
  }

  function switchTab(idx) {
    if (active.value === idx) return;
    active.value = idx;
    loadGoods();
  }

  function goDetail(item) {
    if (!item?.id) return;
    sheep.$router.go('/pages/goods/index', { id: item.id });
  }

  onMounted(loadGoods);
  watch(() => props.data?.tabs, loadGoods, { deep: true });
</script>

<style lang="scss" scoped>
  .goods-tabs {
    padding-bottom: 24rpx;
  }
  .tabs-scroll {
    white-space: nowrap;
    padding: 8rpx 16rpx 16rpx;
  }
  .tabs-row {
    display: inline-flex;
    flex-direction: row;
  }
  .tab-item {
    display: inline-flex;
    flex-direction: column;
    align-items: center;
    padding: 8rpx 22rpx;
    min-width: 120rpx;
  }
  .tab-title {
    font-size: 30rpx;
    color: #333;
    font-weight: 500;
  }
  .tab-item.active .tab-title {
    color: #ff5600;
    font-weight: 700;
  }
  .tab-sub {
    margin-top: 6rpx;
    font-size: 20rpx;
    color: #999;
    line-height: 1.4;
  }
  .tab-sub.sub-pill {
    color: #fff;
    background: #ff5600;
    border-radius: 20rpx;
    padding: 2rpx 12rpx;
  }
  .goods-wrap {
    display: flex;
    flex-direction: row;
    padding: 0 20rpx;
    gap: 16rpx;
  }
  .goods-col {
    flex: 1;
    min-width: 0;
  }
  .empty {
    text-align: center;
    color: #999;
    font-size: 26rpx;
    padding: 48rpx 0;
  }
</style>
