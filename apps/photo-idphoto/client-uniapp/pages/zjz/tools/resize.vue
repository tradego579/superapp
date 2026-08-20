<template>
  <view class="page">
    <view class="preview card" @tap="pick">
      <image v-if="result || src" :src="result || src" mode="aspectFit" class="img" />
      <text v-else class="placeholder">点击选择图片</text>
    </view>
    <view class="card">
      <view class="row"><text>宽度 px</text><input type="number" v-model="w" /></view>
      <view class="row"><text>高度 px</text><input type="number" v-model="h" /></view>
    </view>
    <view class="btn" @tap="apply">调整尺寸</view>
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
  const w = ref('295');
  const h = ref('413');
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
    if (!src.value) return pick();
    const width = parseInt(w.value, 10);
    const height = parseInt(h.value, 10);
    if (!width || !height) {
      uni.showToast({ title: '请输入宽高', icon: 'none' });
      return;
    }
    if (!originalKey.value) {
      uni.showToast({ title: '图片上传失败，请重新选择', icon: 'none' });
      return;
    }
    try {
      const data = await zjzTools.resizePx({ originalKey: originalKey.value, width, height, keepRatio: false });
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
    height: 480rpx;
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
  .card {
    margin-top: 24rpx;
    background: #fff;
    border-radius: 16rpx;
    padding: 0 28rpx;
  }
  .row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    height: 96rpx;
    border-bottom: 1rpx solid #f2f2f2;
  }
  .row:last-child {
    border-bottom: none;
  }
  input {
    text-align: right;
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
