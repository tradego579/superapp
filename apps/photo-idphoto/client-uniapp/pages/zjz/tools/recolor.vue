<template>
  <view class="page">
    <view class="preview card" @tap="pick">
      <image v-if="result || src" :src="result || src" mode="aspectFit" class="img" />
      <text v-else class="placeholder">点击选择证件照</text>
    </view>
    <view class="colors">
      <view
        v-for="c in colors"
        :key="c.name"
        class="color"
        :class="{ on: c.value === bg }"
        :style="{ background: c.value }"
        @tap="bg = c.value"
      />
      <text class="tip">当前：{{ colors.find((i) => i.value === bg)?.name }}</text>
    </view>
    <view class="btn" @tap="apply">换底色</view>
    <view v-if="result" class="btn save" @tap="save">保存到相册</view>
  </view>
</template>

<script setup>
  import { ref } from 'vue';
  import { photoFullUrl, photoSaveToAlbum } from '@/sheep/request/photo';
  import { zjzTools, zjzUpload } from '@/sheep/api/zjz';

  const src = ref('');
  const originalKey = ref('');
  const result = ref('');
  const bg = ref('#4A90E2');
  const colors = [
    { name: '蓝底', value: '#4A90E2' },
    { name: '白底', value: '#FFFFFF' },
    { name: '红底', value: '#D94A4A' },
  ];

  function pick() {
    uni.chooseImage({
      count: 1,
      success: async (res) => {
        const path = res.tempFilePaths[0];
        if (!path) return;
        src.value = path;
        result.value = '';
        originalKey.value = '';
        uni.showLoading({ title: '上传中…', mask: true });
        try {
          const up = await zjzUpload.file(path);
          originalKey.value = up.key || '';
        } catch (e) {
          /* toast 由请求层处理 */
        } finally {
          uni.hideLoading();
        }
      },
    });
  }
  async function apply() {
    if (!src.value) {
      pick();
      return;
    }
    if (!originalKey.value) {
      uni.showToast({ title: '图片上传失败，请重新选择', icon: 'none' });
      return;
    }
    try {
      const data = await zjzTools.recolor({ originalKey: originalKey.value, background: bg.value });
      result.value = photoFullUrl(data?.image_url);
    } catch (e) {
      /* toast 由请求层处理 */
    }
  }
  function save() {
    photoSaveToAlbum(result.value);
  }
</script>

<style lang="scss" scoped>
  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    padding: 24rpx;
    background: #f5f6f8;
    box-sizing: border-box;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
  }
  .preview {
    height: 560rpx;
    background: #fff;
    border-radius: 16rpx;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .img {
    width: 100%;
    height: 100%;
  }
  .placeholder {
    color: #999;
  }
  .colors {
    margin-top: 32rpx;
    display: flex;
    align-items: center;
    gap: 20rpx;
  }
  .color {
    width: 64rpx;
    height: 64rpx;
    border-radius: 50%;
    border: 4rpx solid transparent;
    box-shadow: 0 0 0 1rpx #ddd;
  }
  .color.on {
    border-color: #4F46E5;
  }
  .tip {
    margin-left: 8rpx;
    color: #666;
    font-size: 26rpx;
  }
  .btn {
    margin-top: 48rpx;
    height: 88rpx;
    line-height: 88rpx;
    text-align: center;
    background: #4F46E5;
    color: #fff;
    border-radius: 16rpx;
  }
  .btn.save {
    margin-top: 24rpx;
    background: #fff;
    color: #4F46E5;
    border: 2rpx solid #4F46E5;
    box-sizing: border-box;
  }
</style>
