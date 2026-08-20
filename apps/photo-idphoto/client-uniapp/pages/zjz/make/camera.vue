<template>
  <view class="page">
    <view class="topbar">
      <view class="round-btn ri-close-line" @tap="back" />
      <view class="spec-pill">{{ spec.name || '标准证件照' }}</view>
      <view class="round-btn ri-question-line" @tap="showHelp" />
    </view>

    <view class="camera-shell">
      <!-- #ifdef H5 -->
      <video ref="videoEl" class="camera-video" autoplay muted playsinline />
      <!-- #endif -->
      <!-- #ifndef H5 -->
      <view class="camera-placeholder" />
      <!-- #endif -->

      <view v-if="cameraState !== 'ready'" class="camera-gate">
        <view class="gate-icon ri-camera-3-line" />
        <text class="gate-title">开启摄像头开始拍摄</text>
        <text class="gate-copy">授权后会显示实时人像定位线</text>
        <view class="gate-btn" @tap="startCamera">{{ cameraState === 'loading' ? '正在开启…' : '开启摄像头' }}</view>
        <text v-if="cameraError" class="gate-error">{{ cameraError }}</text>
      </view>

      <view class="guide-layer">
        <view class="status-pill"><text class="status-dot" />请将头肩与轮廓重合</view>
        <view class="rule-of-thirds">
          <view class="grid-line vertical one" /><view class="grid-line vertical two" />
          <view class="grid-line horizontal head-limit" /><view class="grid-line horizontal eye-line" /><view class="grid-line horizontal chin-limit" />
        </view>
        <image class="portrait-guide shoulder-guide" src="/static/zjz/camera-guide.png" mode="aspectFit" />
      </view>
    </view>

    <view class="capture-tip">
      <text class="ri-lightbulb-flash-line" />
      <text>正对光源 · 露出双耳 · 肩膀放松</text>
    </view>

    <view class="bottombar">
      <view class="side-action" @tap="pickAlbum">
        <view class="side-icon ri-image-line" />
        <text>相册</text>
      </view>
      <view class="shutter" :class="{ disabled: cameraState !== 'ready' }" @tap="capture">
        <view class="shutter-inner" />
      </view>
      <view class="side-action" @tap="flipCamera">
        <view class="side-icon ri-camera-switch-line" />
        <text>翻转</text>
      </view>
    </view>
  </view>
</template>

<script setup>
  import { nextTick, onBeforeUnmount, ref } from 'vue';
  import { onLoad, onUnload } from '@dcloudio/uni-app';

  const spec = ref({});
  const videoEl = ref(null);
  const cameraState = ref('idle');
  const cameraError = ref('');
  const facingMode = ref('user');
  let mediaStream = null;

  onLoad(() => {
    spec.value = uni.getStorageSync('zjz_make_spec') || {};
  });
  onUnload(stopCamera);
  onBeforeUnmount(stopCamera);

  function back() {
    stopCamera();
    uni.navigateBack();
  }

  function showHelp() {
    uni.showModal({
      title: '拍照定位说明',
      content: '头顶贴近上方定位线，双眼与水平线重合，下巴位于下巴线附近，并让双肩保持水平。',
      showCancel: false,
    });
  }

  async function startCamera() {
    cameraError.value = '';
    // #ifdef H5
    if (!window.isSecureContext || !navigator.mediaDevices?.getUserMedia) {
      cameraError.value = '当前地址不支持实时预览，请使用 HTTPS，或从相册/系统相机选择照片';
      cameraState.value = 'error';
      return;
    }
    try {
      cameraState.value = 'loading';
      stopCamera(false);
      mediaStream = await navigator.mediaDevices.getUserMedia({
        audio: false,
        video: { facingMode: facingMode.value, width: { ideal: 1080 }, height: { ideal: 1440 } },
      });
      await nextTick();
      if (videoEl.value) {
        videoEl.value.srcObject = mediaStream;
        await videoEl.value.play();
      }
      cameraState.value = 'ready';
    } catch (error) {
      cameraState.value = 'error';
      cameraError.value = error?.name === 'NotAllowedError' ? '摄像头权限未开启，请在浏览器设置中允许访问' : '摄像头开启失败，可改用系统相机';
    }
    // #endif
    // #ifndef H5
    pickSystemCamera();
    // #endif
  }

  function stopCamera(resetState = true) {
    if (mediaStream) mediaStream.getTracks().forEach((track) => track.stop());
    mediaStream = null;
    if (videoEl.value) videoEl.value.srcObject = null;
    if (resetState && cameraState.value === 'ready') cameraState.value = 'idle';
  }

  async function flipCamera() {
    facingMode.value = facingMode.value === 'user' ? 'environment' : 'user';
    if (cameraState.value === 'ready') await startCamera();
  }

  function persistAndEdit(path) {
    uni.setStorageSync('zjz_make_photo', {
      ...(uni.getStorageSync('zjz_make_photo') || {}),
      image: path,
    });
    stopCamera();
    uni.navigateTo({ url: '/pages/zjz/make/edit' });
  }

  function pickAlbum() {
    uni.chooseImage({
      count: 1,
      sourceType: ['album'],
      success: (res) => res.tempFilePaths?.[0] && persistAndEdit(res.tempFilePaths[0]),
    });
  }

  function pickSystemCamera() {
    uni.chooseImage({
      count: 1,
      sourceType: ['camera'],
      success: (res) => res.tempFilePaths?.[0] && persistAndEdit(res.tempFilePaths[0]),
    });
  }

  function capture() {
    if (cameraState.value !== 'ready' || !videoEl.value) {
      startCamera();
      return;
    }
    // #ifdef H5
    const video = videoEl.value;
    const canvas = document.createElement('canvas');
    canvas.width = video.videoWidth || 1080;
    canvas.height = video.videoHeight || 1440;
    const context = canvas.getContext('2d');
    if (facingMode.value === 'user') {
      context.translate(canvas.width, 0);
      context.scale(-1, 1);
    }
    context.drawImage(video, 0, 0, canvas.width, canvas.height);
    persistAndEdit(canvas.toDataURL('image/jpeg', 0.9));
    // #endif
  }
</script>

<style lang="scss" scoped>
  .page { height: 100vh; height: 100dvh; min-height: 100vh; overflow: hidden; box-sizing: border-box; background: #080d1d; color: #fff; display: flex; flex-direction: column; }
  .topbar { flex: none; display: flex; align-items: center; justify-content: space-between; padding: calc(24rpx + env(safe-area-inset-top)) 28rpx 24rpx; }
  .round-btn { width: 72rpx; height: 72rpx; border-radius: 50%; background: rgba(255,255,255,.1); display: flex; align-items: center; justify-content: center; font-size: 34rpx; }
  .spec-pill { max-width: 420rpx; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 26rpx; color: #dfe4ff; background: rgba(79,70,229,.22); border: 1rpx solid rgba(129,140,248,.35); border-radius: 999rpx; padding: 14rpx 24rpx; }
  .camera-shell { position: relative; flex: 1; min-height: 0; overflow: hidden; background: #161d30; box-shadow: inset 0 0 0 1rpx rgba(255,255,255,.08); }
  .camera-video, .camera-placeholder { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; transform: scaleX(-1); }
  .camera-placeholder { background: #161d30; }
  .camera-gate { position: absolute; z-index: 4; inset: 0; background: rgba(8,13,29,.9); display: flex; flex-direction: column; align-items: center; justify-content: center; padding: 60rpx; text-align: center; }
  .gate-icon { font-size: 76rpx; color: #8d91ff; margin-bottom: 24rpx; }
  .gate-title { font-size: 34rpx; font-weight: 700; }
  .gate-copy { margin-top: 14rpx; color: #9ca6ba; font-size: 24rpx; }
  .gate-btn { margin-top: 34rpx; min-width: 250rpx; padding: 22rpx 36rpx; border-radius: 999rpx; background: #554bf0; font-size: 28rpx; font-weight: 700; }
  .gate-error { max-width: 500rpx; margin-top: 24rpx; font-size: 22rpx; line-height: 1.6; color: #ffb6b6; }
  .guide-layer { position: absolute; z-index: 5; inset: 0; pointer-events: none; }
  .status-pill { position: absolute; top: 24rpx; left: 50%; transform: translateX(-50%); display: flex; align-items: center; gap: 12rpx; padding: 12rpx 22rpx; border-radius: 999rpx; background: rgba(8,13,29,.65); backdrop-filter: blur(10px); font-size: 22rpx; white-space: nowrap; }
  .status-dot { width: 12rpx; height: 12rpx; border-radius: 50%; background: #49df93; box-shadow: 0 0 16rpx #49df93; }
  .rule-of-thirds { position: absolute; inset: 0; opacity: .78; }
  .grid-line { position: absolute; background: rgba(255,255,255,.75); box-shadow: 0 0 2rpx rgba(0,0,0,.45); }
  .grid-line.vertical { top: 0; bottom: 0; width: 2rpx; } .grid-line.vertical.one { left: 33.333%; } .grid-line.vertical.two { left: 66.666%; }
  .grid-line.horizontal { left: 0; right: 0; height: 2rpx; } .grid-line.head-limit { top: 28%; } .grid-line.eye-line { top: 44%; } .grid-line.chin-limit { top: 66.666%; }
  .portrait-guide { position: absolute; z-index: 2; left: 50%; top: 10%; width: 92%; height: 90%; transform: translateX(-50%); opacity: .9; filter: drop-shadow(0 1rpx 3rpx rgba(0,0,0,.65)); }
  .capture-tip { flex: none; display: flex; align-items: center; justify-content: center; gap: 10rpx; color: #aeb6c7; font-size: 22rpx; padding: 20rpx 24rpx 8rpx; }
  .bottombar { flex: none; display: grid; grid-template-columns: 1fr 160rpx 1fr; align-items: center; padding: 20rpx 52rpx calc(28rpx + env(safe-area-inset-bottom)); }
  .side-action { display: flex; flex-direction: column; align-items: center; gap: 8rpx; font-size: 21rpx; color: #bbc3d2; }
  .side-icon { font-size: 42rpx; color: #fff; }
  .shutter { justify-self: center; width: 142rpx; height: 142rpx; border-radius: 50%; border: 7rpx solid rgba(255,255,255,.65); display: flex; align-items: center; justify-content: center; transition: opacity .2s; }
  .shutter.disabled { opacity: .5; }
  .shutter-inner { width: 110rpx; height: 110rpx; border-radius: 50%; background: #fff; box-shadow: inset 0 0 0 5rpx rgba(79,70,229,.16); }
</style>
