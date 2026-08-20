<template>
  <view class="page">
    <view class="sticky">
      <view class="search-wrap">
        <text class="search-ico">🔍</text>
        <input
          class="input"
          v-model="keyword"
          placeholder="搜索规格名称..."
          confirm-type="search"
          @confirm="onSearch"
        />
      </view>

      <scroll-view scroll-x class="tabs" :show-scrollbar="false">
        <view class="tabs-inner">
          <view
            v-for="c in categories"
            :key="c.value"
            class="tab"
            :class="{ on: activeCategory === c.value }"
            @tap="activeCategory = c.value"
          >
            {{ c.label }}
          </view>
        </view>
      </scroll-view>

      <view class="bg-filter">
        <text class="filter-label">背景色：</text>
        <view
          v-for="c in bgFilters"
          :key="c.value"
          class="bg-chip"
          :class="{ on: selectedBg === c.value }"
          @tap="selectedBg = c.value"
        >
          <view v-if="c.color" class="dot" :class="c.value" :style="{ background: c.color }" />
          <text>{{ c.label }}</text>
        </view>
      </view>
    </view>

    <scroll-view scroll-y class="scroll" :show-scrollbar="false">
      <view class="body">
        <text class="count">共 {{ filtered.length }} 个规格</text>
        <view class="grid">
          <view
            v-for="spec in filtered"
            :key="spec.id || spec.code || spec.name"
            class="card"
            :class="{ on: selectedId === (spec.id || spec.code || spec.name) }"
            @tap="selectSpec(spec)"
          >
            <view v-if="selectedId === (spec.id || spec.code || spec.name)" class="check">✓</view>
            <text v-if="spec.popular || spec.hot" class="hot">热门</text>
            <view class="preview" :class="[spec.bgColor || 'white', { wide: isMarriageSpec(spec) }]">
              <image class="spec-photo" :src="templateForSpec(spec)" mode="aspectFill" />
            </view>
            <text class="name">{{ spec.name }}</text>
            <view class="meta">
              <text>{{ spec.size || spec.print }}</text>
              <text class="std">{{ spec.standard || '国标' }}</text>
            </view>
          </view>
        </view>
        <view v-if="!filtered.length" class="empty">
          <image class="empty-ico" src="/static/zjz/empty-gallery.png" mode="aspectFit" />
          <text>未找到匹配的规格</text>
        </view>
      </view>
      <view class="safe" />
    </scroll-view>

    <view class="footer">
      <view class="btn outline" @tap="goCamera"><image src="/static/zjz/tab/home_active.png" mode="aspectFit" />拍照</view>
      <view class="btn primary" :class="{ disabled: !selectedId }" @tap="goAlbum"><image src="/static/zjz/tab/gallery_active.png" mode="aspectFit" />从相册选择</view>
    </view>
  </view>
</template>

<script setup>
  import { ref, computed, watch } from 'vue';
  import { onLoad } from '@dcloudio/uni-app';
  import { goMake } from '../common/mock.js';
  import { zjzSpec } from '@/sheep/api/zjz';

  const categories = [
    { value: 'all', label: '全部' },
    { value: 'common', label: '常用' },
    { value: 'travel', label: '出行' },
    { value: 'id', label: '证件' },
    { value: 'life', label: '生活' },
    { value: 'work', label: '职场' },
  ];
  const bgFilters = [
    { value: 'all', label: '全部' },
    { value: 'white', label: '白底', color: '#fff' },
    { value: 'blue', label: '蓝底', color: '#3b82f6' },
    { value: 'red', label: '红底', color: '#ef4444' },
  ];

  const fallbackSpecs = [
    { id: '1inch-w', name: '一寸白底', size: '25×35mm', px: '295×413px', bgColor: 'white', category: 'common', standard: '国标', popular: true, code: '1-inch' },
    { id: '1inch-b', name: '一寸蓝底', size: '25×35mm', px: '295×413px', bgColor: 'blue', category: 'common', standard: '国标', code: '1-inch' },
    { id: '1inch-r', name: '一寸红底', size: '25×35mm', px: '295×413px', bgColor: 'red', category: 'common', standard: '国标', code: '1-inch' },
    { id: '2inch-w', name: '二寸白底', size: '35×49mm', px: '413×579px', bgColor: 'white', category: 'common', standard: '国标', popular: true, code: '2-inch' },
    { id: '2inch-b', name: '二寸蓝底', size: '35×49mm', px: '413×579px', bgColor: 'blue', category: 'common', standard: '国标', code: '2-inch' },
    { id: 'passport', name: '护照照片', size: '33×48mm', px: '390×567px', bgColor: 'white', category: 'travel', standard: '国际', popular: true },
    { id: 'visa-us', name: '美国签证', size: '51×51mm', px: '600×600px', bgColor: 'white', category: 'travel', standard: '美国' },
    { id: 'visa-jp', name: '日本签证', size: '35×45mm', px: '413×531px', bgColor: 'white', category: 'travel', standard: '日本' },
    { id: 'driving', name: '驾驶证照片', size: '22×32mm', px: '260×378px', bgColor: 'white', category: 'id', standard: '国标' },
    { id: 'id-front', name: '身份证人像', size: '26×32mm', px: '358×441px', bgColor: 'white', category: 'id', standard: '国标', popular: true },
    { id: 'social', name: '社保照片', size: '26×32mm', px: '358×441px', bgColor: 'blue', category: 'life', standard: '国标' },
    { id: 'student', name: '学生证照片', size: '25×35mm', px: '295×413px', bgColor: 'blue', category: 'life', standard: '通用' },
    { id: 'resume-w', name: '简历照白底', size: '25×35mm', px: '295×413px', bgColor: 'white', category: 'work', standard: '通用' },
    { id: 'resume-b', name: '简历照蓝底', size: '25×35mm', px: '295×413px', bgColor: 'blue', category: 'work', standard: '通用', popular: true },
    { id: 'marriage', name: '结婚登记照', size: '60×40mm', px: '626×413px', bgColor: 'red', category: 'life', standard: '国标' },
  ];

  const keyword = ref('');
  const activeCategory = ref('all');
  const selectedBg = ref('all');
  const selectedId = ref(null);
  const selectedSpec = ref(null);
  const list = ref(fallbackSpecs);

  async function loadSpecs() {
    const params = { page: 1, page_size: 80 };
    if (activeCategory.value !== 'all') params.category = activeCategory.value;
    if (keyword.value.trim()) params.keyword = keyword.value.trim();
    try {
      const res = await zjzSpec.list(params);
      if (res?.list?.length) {
        list.value = res.list.map((s) => ({
          ...s,
          id: s.code || s.id,
          size: s.size || (s.print || '').replace(/x/gi, '×'),
          bgColor: s.bgColor || guessBg(s.name),
          category: s.category || 'common',
          standard: s.standard || '国标',
          popular: !!(s.popular ?? s.hot),
        }));
        return;
      }
    } catch (e) {
      console.warn('spec list fallback', e);
    }
    list.value = fallbackSpecs;
  }

  function guessBg(name = '') {
    if (name.includes('红')) return 'red';
    if (name.includes('蓝')) return 'blue';
    return 'white';
  }

  function isMarriageSpec(spec = {}) {
    return spec.id === 'marriage' || /结婚|登记照/.test(spec.name || '');
  }
  function templateForSpec(spec = {}) {
    if (isMarriageSpec(spec)) return '/static/zjz/template-marriage-red.jpg';
    if (spec.bgColor === 'blue') return '/static/zjz/template-id-blue.jpg';
    if (spec.bgColor === 'red') return '/static/zjz/template-id-red.jpg';
    return '/static/zjz/template-id-white.jpg';
  }

  onLoad((q) => {
    if (q?.tab) {
      const name = decodeURIComponent(q.tab);
      if (/护照|签证|出国/.test(name)) activeCategory.value = 'travel';
      else if (/求职|简历|考试/.test(name)) activeCategory.value = 'work';
      else if (/身份|驾驶|证件/.test(name)) activeCategory.value = 'id';
      else if (/社保|学生|婚姻/.test(name)) activeCategory.value = 'life';
    }
    loadSpecs();
  });

  watch([activeCategory], () => loadSpecs());

  const filtered = computed(() => {
    return list.value.filter((s) => {
      const matchCat = activeCategory.value === 'all' || s.category === activeCategory.value || (activeCategory.value === 'common' && (s.popular || s.hot || s.category === 'common'));
      const matchBg = selectedBg.value === 'all' || s.bgColor === selectedBg.value;
      const matchKw = !keyword.value.trim() || (s.name || '').includes(keyword.value.trim());
      return matchCat && matchBg && matchKw;
    });
  });

  function onSearch() {
    loadSpecs();
  }
  function selectSpec(spec) {
    selectedId.value = spec.id || spec.code || spec.name;
    selectedSpec.value = spec;
  }
  function goCamera() {
    if (!selectedSpec.value) {
      uni.showToast({ title: '请先选择规格', icon: 'none' });
      return;
    }
    goMake(selectedSpec.value);
  }
  function goAlbum() {
    if (!selectedSpec.value) {
      uni.showToast({ title: '请先选择规格', icon: 'none' });
      return;
    }
    goMake(selectedSpec.value);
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
    box-sizing: border-box;
    padding-bottom: calc(140rpx + env(safe-area-inset-bottom));
  }
  .sticky {
    background: $card;
    border-bottom: 1rpx solid $border;
    padding: 16rpx 0 20rpx;
  }
  .search-wrap {
    margin: 0 32rpx 20rpx;
    height: 72rpx;
    background: #f4f5fa;
    border-radius: 22rpx;
    display: flex;
    align-items: center;
    padding: 0 24rpx;
    gap: 12rpx;
  }
  .search-ico {
    font-size: 28rpx;
    line-height: 1;
    opacity: 0.45;
  }
  .input {
    flex: 1;
    font-size: 28rpx;
    height: 100%;
  }
  .tabs {
    white-space: nowrap;
    margin-bottom: 16rpx;
  }
  .tabs-inner {
    display: inline-flex;
    gap: 8rpx;
    padding: 0 32rpx;
    background: #f3f4f6;
    margin: 0 32rpx;
    border-radius: 16rpx;
    padding: 6rpx;
  }
  .tab {
    display: inline-block;
    padding: 12rpx 24rpx;
    font-size: 24rpx;
    color: $muted;
    border-radius: 12rpx;
    &.on {
      background: $card;
      color: $text;
      font-weight: 600;
      box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04);
    }
  }
  .bg-filter {
    display: flex;
    align-items: center;
    gap: 12rpx;
    padding: 0 32rpx;
    flex-wrap: wrap;
  }
  .filter-label {
    font-size: 24rpx;
    color: $muted;
  }
  .bg-chip {
    display: flex;
    align-items: center;
    gap: 8rpx;
    padding: 8rpx 16rpx;
    border-radius: 12rpx;
    border: 1rpx solid $border;
    font-size: 22rpx;
    color: $muted;
    &.on {
      border-color: $primary;
      background: rgba(79, 70, 229, 0.1);
      color: $primary;
    }
  }
  .dot {
    width: 24rpx;
    height: 24rpx;
    border-radius: 50%;
    border: 1rpx solid #e5e7eb;
    &.white {
      background: #fff;
    }
  }

  .scroll {
    flex: 1;
    min-height: 0;
    height: 0;
  }
  .body {
    padding: 24rpx 32rpx;
  }
  .count {
    display: block;
    font-size: 22rpx;
    color: $muted;
    margin-bottom: 20rpx;
  }
  .grid {
    display: flex;
    flex-wrap: wrap;
    gap: 20rpx;
  }
  .card {
    position: relative;
    width: calc(50% - 10rpx);
    box-sizing: border-box;
    background: $card;
    border: 2rpx solid $border;
    border-radius: $radius;
    padding: 24rpx;
    box-shadow: $shadow-sm;
    &.on {
      border-color: $primary;
      box-shadow: 0 0 0 2rpx rgba(79, 70, 229, 0.2);
    }
  }
  .check {
    position: absolute;
    top: 16rpx;
    right: 16rpx;
    width: 40rpx;
    height: 40rpx;
    border-radius: 50%;
    background: $primary;
    color: #fff;
    font-size: 22rpx;
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 2;
  }
  .hot {
    position: absolute;
    top: 16rpx;
    left: 16rpx;
    font-size: 18rpx;
    color: $primary;
    background: rgba(79, 70, 229, 0.1);
    padding: 4rpx 10rpx;
    border-radius: 8rpx;
    z-index: 2;
  }
  .preview {
    width: 112rpx;
    height: 144rpx;
    margin: 16rpx auto 20rpx;
    border-radius: 12rpx;
    border: 2rpx solid #e5e7eb;
    display: flex;
    align-items: center;
    justify-content: center;
    &.blue {
      background: #3b82f6;
      border-color: #2563eb;
    }
    &.red {
      background: #ef4444;
      border-color: #dc2626;
    }
    &.white {
      background: #fff;
    }
    &.wide {
      width: 176rpx;
      height: 118rpx;
      margin-top: 29rpx;
      margin-bottom: 33rpx;
    }
  }
  .spec-photo { width: 100%; height: 100%; border-radius: 10rpx; }
  .name {
    display: block;
    font-size: 28rpx;
    font-weight: 600;
    color: $text;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .meta {
    display: flex;
    justify-content: space-between;
    margin-top: 8rpx;
    font-size: 20rpx;
    color: $muted;
  }
  .empty {
    padding: 120rpx 0;
    text-align: center;
    color: $muted;
    font-size: 28rpx;
  }
  .empty-ico {
    display: block; width: 220rpx; height: 160rpx; opacity: .5; margin: 0 auto 16rpx;
  }

  .footer {
    position: fixed;
    left: 0;
    right: 0;
    bottom: 0;
    background: $card;
    border-top: 1rpx solid $border;
    padding: 24rpx 32rpx calc(24rpx + env(safe-area-inset-bottom));
    display: flex;
    gap: 20rpx;
    z-index: 20;
  }
  .btn {
    height: 88rpx;
    line-height: 88rpx;
    text-align: center;
    border-radius: 26rpx;
    font-size: 28rpx;
    font-weight: 600;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 12rpx;
    image { width: 32rpx; height: 32rpx; }
    &.outline {
      flex: 1;
      border: 2rpx solid $border;
      color: $text;
      background: $card;
    }
    &.primary {
      flex: 2;
      background: $primary;
      color: #fff;
      box-shadow: $shadow-primary;
      image { filter: brightness(0) invert(1); }
      &.disabled {
        opacity: 0.45;
      }
    }
  }
  .safe {
    height: 40rpx;
  }
</style>
