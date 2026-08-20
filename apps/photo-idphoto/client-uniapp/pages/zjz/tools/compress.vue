<template>
  <view class="page">
    <view class="preview card" @tap="pick">
      <image v-if="result || src" :src="result || src" mode="aspectFit" class="img" />
      <text v-else class="placeholder">点击选择图片</text>
    </view>
    <view class="card field">
      <text>目标大小 (KB)</text>
      <input type="number" v-model="kb" placeholder="如 50" />
    </view>
    <view class="btn" @tap="apply">压缩</view>
    <view v-if="result" class="btn save" @tap="save">保存到相册（{{ sizeKb }}KB）</view>
  </view>
</template>

<script setup>
  import { ref } from 'vue';
  import { photoFullUrl, photoSaveToAlbum } from '@/sheep/request/photo';
  import { zjzTools, zjzUpload } from '@/sheep/api/zjz';
  const src = ref('');
  const originalKey = ref('');
  const result = ref('');
  const sizeKb = ref('');
  const kb = ref('50');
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
    const targetKb = parseInt(kb.value, 10);
    if (!targetKb || targetKb <= 0) {
      uni.showToast({ title: '请输入目标大小', icon: 'none' });
      return;
    }
    if (!originalKey.value) {
      uni.showToast({ title: '图片上传失败，请重新选择', icon: 'none' });
      return;
    }
    try {
      const data = await zjzTools.compressKb({ originalKey: originalKey.value, targetKb });
      result.value = photoFullUrl(data?.image_url);
      sizeKb.value = data?.size_kb ?? '';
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
  .field {
    margin-top: 24rpx;
    background: #fff;
    border-radius: 16rpx;
    padding: 28rpx;
    display: flex;
    justify-content: space-between;
    align-items: center;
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
