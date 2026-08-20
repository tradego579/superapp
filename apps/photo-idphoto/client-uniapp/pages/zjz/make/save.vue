<template>
  <view class="page">
    <view class="nav">
      <view class="back" @tap="back">‹</view>
      <text class="title">电子照保存</text>
      <view class="back" style="opacity: 0">‹</view>
    </view>

    <view class="card">
      <view class="sec-title">自定义</view>
      <view class="preview-row">
        <view class="single" :style="{ background: photo.bg || '#2E8CF0' }">
          <image class="single-img" :src="previewSrc" mode="aspectFill" :style="{ filter: photo.filter || 'none' }" />
        </view>
        <view class="layout-preview">
          <view
            v-for="n in layoutCount"
            :key="n"
            class="lp-cell"
            :style="{ background: photo.bg || '#2E8CF0' }"
          >
            <image class="lp-img" :src="photo.image" mode="aspectFill" :style="{ filter: photo.filter || 'none' }" />
          </view>
        </view>
      </view>

      <view class="size-row">
        <view class="size-item">
          <text class="v">{{ spec.print || '25x35mm' }}</text>
          <text class="k">冲印尺寸</text>
        </view>
        <view class="size-item">
          <text class="v">{{ hdSize }}</text>
          <text class="k">高清尺寸</text>
        </view>
        <view class="size-item">
          <text class="v">300DPI</text>
          <text class="k">分辨率</text>
        </view>
      </view>

      <view class="info">
        <view class="row">
          <text class="k">普通尺寸:</text>
          <text class="v">{{ normalSize }}</text>
        </view>
        <view class="row">
          <text class="k">文件大小:</text>
          <text class="v">150-300KB</text>
        </view>
        <view class="row">
          <text class="k">文件格式:</text>
          <text class="v">PNG</text>
        </view>
      </view>
    </view>

    <view class="card">
      <view class="sec-title">{{ spec.name || '一寸照' }}</view>
      <view class="item">
        <view class="radio on" />
        <text class="item-name">高清电子照片</text>
        <text class="item-count">x1</text>
      </view>
      <view class="item">
        <view class="gift">赠</view>
        <text class="item-name">普清电子照片</text>
        <text class="item-count">x1</text>
      </view>
      <view class="item">
        <view class="gift">赠</view>
        <text class="item-name">电子照片4张排版</text>
        <text class="item-count">x1</text>
      </view>
      <view class="item">
        <view class="gift">赠</view>
        <text class="item-name">电子照片8张排版</text>
        <text class="item-count">x1</text>
      </view>
    </view>

    <view class="btns">
      <view class="btn once" @tap="save(false)">单次保存 <text class="tag">电子版</text></view>
      <view class="btn vip" @tap="save(true)">会员不限次数保存</view>
    </view>
  </view>
</template>

<script setup>
  import { ref, computed } from 'vue';
  import { onLoad } from '@dcloudio/uni-app';
  import { getPhotoUser, photoFullUrl } from '@/sheep/request/photo';
  import { zjzPhoto, zjzUpload, refreshVipToStorage } from '@/sheep/api/zjz';

  const spec = ref({});
  const photo = ref({ image: '/static/zjz/sample-1inch.png' });
  const originalKey = ref('');
  const previewUrl = ref('');

  // 真实生成结果优先，未取得前用现有图占位
  const previewSrc = computed(() => previewUrl.value || photo.value.image);
  // 是否为用户真实照片（非 /static/ 示例图）
  const isRealPhoto = computed(() => !!photo.value.image && !photo.value.image.startsWith('/static/'));

  const normalSize = computed(() =>
    spec.value.widthPx ? `${spec.value.widthPx}x${spec.value.heightPx}px` : spec.value.px || '295x413px'
  );
  const hdSize = computed(() => {
    const w = spec.value.widthPx || 295;
    const h = spec.value.heightPx || 413;
    return `${w * 8}x${h * 8}px`;
  });
  const layoutCount = computed(() => {
    if (photo.value.layout === '6张排版') return 6;
    if (photo.value.layout === '8张排版') return 8;
    return 8;
  });

  onLoad(() => {
    spec.value = uni.getStorageSync('zjz_make_spec') || {};
    const p = uni.getStorageSync('zjz_make_photo') || {};
    photo.value = { image: '/static/zjz/sample-1inch.png', ...p };
    if (isRealPhoto.value) prepare();
  });

  // 上传原图 + 质量检测（半自动模式：不通过仅提示，仍允许继续）
  async function prepare() {
    uni.showLoading({ title: '上传中…', mask: true });
    try {
      const up = await zjzUpload.file(photo.value.image);
      originalKey.value = up.key || '';
      uni.hideLoading();
      const qc = await zjzPhoto.qualityCheck(originalKey.value).catch(() => null);
      if (qc && !qc.pass) {
        const reason = qc.reasons?.[0];
        const msg = typeof reason === 'string' ? reason : reason?.message;
        uni.showToast({ title: msg || '照片质量欠佳，仍可继续制作', icon: 'none' });
      }
    } catch (e) {
      uni.hideLoading();
      uni.showModal({
        title: '上传失败',
        content: '照片上传失败，是否重试？',
        success: (r) => r.confirm && prepare(),
      });
    }
  }

  function back() {
    uni.navigateBack();
  }

  async function save() {
    let isVip = !!getPhotoUser()?.isVip;
    if (!isVip) {
      const me = await refreshVipToStorage().catch(() => null);
      isVip = !!me?.isVip || !!getPhotoUser()?.isVip;
    }
    // 真实照片但未上传成功：先重试上传
    if (isRealPhoto.value && !originalKey.value) {
      await prepare();
      if (!originalKey.value) return;
    }
    // 处理超 10s 给出提示（请求仍在继续）
    const slowTimer = setTimeout(() => {
      uni.showToast({ title: 'AI 处理较慢，请耐心等待', icon: 'none' });
    }, 10000);
    try {
      const data = await zjzPhoto.generate({
        original_key: originalKey.value || undefined,
        spec_code: spec.value.code || '',
        background_color: photo.value.bg || '',
        hd: isVip,
        beautify: !!photo.value.beautify,
        custom_w: spec.value.widthPx || undefined,
        custom_h: spec.value.heightPx || undefined,
      });
      clearTimeout(slowTimer);
      const p = data?.preview_url || data?.image_url;
      if (p) previewUrl.value = photoFullUrl(p);
      if (!isVip) {
        // 非 VIP：拿到带水印结果，引导开通会员保存高清无水印
        uni.showModal({
          title: '预览已生成（含水印）',
          content: '开通会员即可保存高清无水印证件照',
          confirmText: '开通会员',
          cancelText: '再看看',
          success: (r) => {
            if (r.confirm) uni.navigateTo({ url: '/pages/zjz/member/plans' });
          },
        });
        return;
      }
      uni.showToast({ title: '已保存到图库', icon: 'none' });
      setTimeout(() => {
        uni.switchTab({ url: '/pages/zjz/gallery/index' });
      }, 600);
    } catch (e) {
      clearTimeout(slowTimer);
      if (e?.code === 503) {
        uni.showToast({ title: 'AI 处理暂不可用，请稍后重试', icon: 'none' });
      }
      console.warn('save failed', e);
    }
  }
</script>

<style lang="scss" scoped>
  .page {
    height: 100vh;
    height: 100dvh;
    min-height: 100vh;
    background: #f5f6f8;
    padding-bottom: 60rpx;
    box-sizing: border-box;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
  }
  .nav {
    display: flex;
    align-items: center;
    justify-content: space-between;
    background: #4F46E5;
    padding: 24rpx 32rpx;
    .back {
      font-size: 48rpx;
      color: #fff;
    }
    .title {
      font-size: 32rpx;
      color: #fff;
      font-weight: 600;
    }
  }
  .card {
    background: #fff;
    border-radius: 20rpx;
    margin: 24rpx;
    padding: 28rpx;
  }
  .sec-title {
    font-size: 30rpx;
    font-weight: 700;
    color: #1a1a1a;
    border-left: 8rpx solid #4F46E5;
    padding-left: 16rpx;
    margin-bottom: 24rpx;
  }
  .preview-row {
    display: flex;
    gap: 24rpx;
    margin-bottom: 32rpx;
    .single {
      width: 220rpx;
      height: 300rpx;
      border-radius: 12rpx;
      overflow: hidden;
      display: flex;
      align-items: flex-end;
      justify-content: center;
      .single-img {
        width: 96%;
        height: 96%;
      }
    }
    .layout-preview {
      flex: 1;
      display: flex;
      flex-wrap: wrap;
      gap: 10rpx;
      align-content: flex-start;
      background: #f5f6f8;
      border-radius: 12rpx;
      padding: 16rpx;
      .lp-cell {
        width: 22%;
        aspect-ratio: 3 / 4;
        border-radius: 8rpx;
        overflow: hidden;
        display: flex;
        align-items: flex-end;
        justify-content: center;
        .lp-img {
          width: 94%;
          height: 94%;
        }
      }
    }
  }
  .size-row {
    display: flex;
    justify-content: space-between;
    margin-bottom: 24rpx;
    .size-item {
      display: flex;
      flex-direction: column;
      gap: 12rpx;
      .v {
        font-size: 32rpx;
        font-weight: 600;
        color: #1a1a1a;
      }
      .k {
        font-size: 24rpx;
        color: #999;
      }
    }
  }
  .info {
    background: #f7f8fa;
    border-radius: 12rpx;
    padding: 20rpx 24rpx;
    .row {
      display: flex;
      justify-content: space-between;
      padding: 12rpx 0;
      .k {
        font-size: 26rpx;
        color: #666;
      }
      .v {
        font-size: 26rpx;
        color: #1a1a1a;
        font-weight: 600;
      }
    }
  }
  .item {
    display: flex;
    align-items: center;
    gap: 20rpx;
    padding: 24rpx 0;
    border-bottom: 2rpx solid #f5f6f8;
    &:last-child {
      border-bottom: none;
    }
    .radio {
      width: 36rpx;
      height: 36rpx;
      border-radius: 50%;
      border: 4rpx solid #ddd;
      &.on {
        border: 10rpx solid #4F46E5;
      }
    }
    .gift {
      font-size: 20rpx;
      color: #fff;
      background: #e64545;
      border-radius: 8rpx;
      padding: 4rpx 10rpx;
    }
    .item-name {
      flex: 1;
      font-size: 28rpx;
      color: #1a1a1a;
    }
    .item-count {
      font-size: 28rpx;
      color: #333;
    }
  }
  .btns {
    padding: 0 24rpx;
    .btn {
      height: 96rpx;
      border-radius: 48rpx;
      display: flex;
      align-items: center;
      justify-content: center;
      font-size: 32rpx;
      font-weight: 600;
      margin-bottom: 24rpx;
      &.once {
        background: #fff;
        color: #4F46E5;
        border: 2rpx solid #4F46E5;
        .tag {
          font-size: 22rpx;
          color: #fff;
          background: linear-gradient(90deg, #b06cf7, #e04df7);
          border-radius: 20rpx;
          padding: 4rpx 14rpx;
          margin-left: 12rpx;
        }
      }
      &.vip {
        background: #4F46E5;
        color: #fff;
      }
    }
  }
</style>
