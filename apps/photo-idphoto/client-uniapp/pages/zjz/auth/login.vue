<template>
  <view class="page">
    <view class="nav" :style="{ paddingTop: statusBarH + 'px' }">
      <text class="back" @tap="back">‹</text>
      <text class="nav-title">登录</text>
      <view class="nav-r" />
    </view>

    <scroll-view scroll-y class="scroll" :show-scrollbar="false">
      <view v-if="phase === 'auto'" class="auto-card">
        <text class="auto-icon ri-loader-4-line" />
        <text class="auto-title">正在获取本机号码</text>
        <text class="auto-desc">识别成功后将自动登录</text>
      </view>

      <view v-else class="hero">
        <image class="logo" src="/static/zjz/app-icon.png" mode="aspectFit" />
        <text class="h1">手机号验证码登录</text>
        <text class="sub">登录后即可保存和管理你的证件照</text>
      </view>

      <view v-if="phase === 'sms'" class="fallback-tip">
        <text class="ri-information-line" />
        <text>未能识别本机号码，请用短信验证码登录。每个手机号对应独立账号。</text>
      </view>

      <view v-if="phase === 'sms'" class="form">
        <text class="label">手机号</text>
        <view class="field">
          <text class="field-ico ri-smartphone-line" />
          <input
            class="field-input"
            type="number"
            maxlength="11"
            v-model="phone"
            placeholder="请输入手机号"
          />
          <text v-if="phone.length === 11" class="ok ri-checkbox-circle-line" />
        </view>

        <template v-if="!skipSms">
        <template v-if="!skipSms">
        <text class="label">验证码</text>
        <view class="code-row">
          <view class="field flex1">
            <text class="field-ico ri-lock-line" />
            <input
              class="field-input"
              type="number"
              maxlength="6"
              v-model="code"
              placeholder="请输入验证码"
            />
          </view>
          <view class="code-btn" :class="{ disabled: phone.length < 11 || countdown > 0 }" @tap="sendCode">
            {{ countdown > 0 ? countdown + 's' : '获取验证码' }}
          </view>
        </view>
        </template>
        <view v-else class="fallback-tip" style="margin-top: 0">
          <text class="ri-checkbox-circle-line" />
          <text>已识别本机号码，无需短信验证码</text>
        </view>
        </template>
        <view v-else class="fallback-tip" style="margin-top: 0">
          <text class="ri-checkbox-circle-line" />
          <text>已识别本机号码，无需短信验证码</text>
        </view>

        <view class="agree" @tap="agreed = !agreed">
          <view class="check" :class="{ on: agreed }"><text v-if="agreed">✓</text></view>
          <text class="agree-txt"
            >我已阅读并同意<text class="link" @tap.stop="openAgree('user')">《用户服务协议》</text>和<text
              class="link"
              @tap.stop="openAgree('privacy')"
              >《隐私政策》</text
            ></text
          >
        </view>

        <view class="submit" :class="{ disabled: !canSubmit }" @tap="smsLogin">登录 / 注册</view>
      </view>

      <view class="safe" />
    </scroll-view>
  </view>
</template>

<script setup>
  import { ref, computed, onMounted } from 'vue';
  import { zjzAuth, refreshVipToStorage } from '@/sheep/api/zjz';
  import { getPhotoToken, getPhotoUser } from '@/sheep/request/photo';
  import { getSimMobile, isSkipSmsMobile } from '@/sheep/utils/sim';

  const statusBarH = ref(20);
  const phase = ref('auto');
  const phone = ref('');
  const code = ref('');
  const agreed = ref(true);
  const countdown = ref(0);
  let timer = null;

  function isMobile(v) {
    return /^1[3-9]\d{9}$/.test(String(v || ''));
  }

  onMounted(async () => {
    try {
      statusBarH.value = uni.getSystemInfoSync().statusBarHeight || 20;
    } catch (e) { /* ignore */ }
    const last = uni.getStorageSync('zjz_last_mobile');
    if (isMobile(last)) phone.value = last;
    if (getPhotoToken()) {
      const u = getPhotoUser();
      if (isMobile(u?.mobile)) phone.value = u.mobile;
      await afterLogin(false);
      return;
    }
    await trySimLogin();
  });

  const skipSms = computed(() => isSkipSmsMobile(phone.value));
  const canSubmit = computed(
    () => phone.value.length === 11 && agreed.value && (skipSms.value || code.value.length >= 4),
  );

  async function trySimLogin() {
    try {
      const sim = await getSimMobile();
      if (isMobile(sim)) {
        phone.value = sim;
        await zjzAuth.oneClick(sim);
        await afterLogin(true);
        return;
      }
    } catch (e) {
      console.warn('sim login', e);
    }
    if (isSkipSmsMobile(phone.value)) {
      try {
        await zjzAuth.oneClick(phone.value);
        await afterLogin(true);
        return;
      } catch (e) {
        console.warn('skip-sms login', e);
      }
    }
    phase.value = 'sms';
  }

  function back() {
    uni.navigateBack({ fail: () => uni.switchTab({ url: '/pages/zjz/user/index' }) });
  }
  function openAgree(type) {
    uni.navigateTo({ url: `/pages/zjz/content/agreement?type=${type}` });
  }
  function ensureAgree() {
    if (!agreed.value) {
      uni.showToast({ title: '请先同意协议', icon: 'none' });
      return false;
    }
    return true;
  }
  async function afterLogin(showToast = true) {
    const u = getPhotoUser();
    const mobile = phone.value || u?.mobile;
    if (isMobile(mobile)) uni.setStorageSync('zjz_last_mobile', mobile);
    await refreshVipToStorage().catch(() => null);
    if (showToast) uni.showToast({ title: '登录成功', icon: 'success' });
    setTimeout(() => {
      uni.switchTab({ url: '/pages/zjz/user/index' });
    }, showToast ? 400 : 0);
  }
  async function sendCode() {
    if (phone.value.length < 11 || countdown.value > 0) return;
    try {
      await zjzAuth.sendSms(phone.value);
      uni.showToast({ title: '验证码已发送', icon: 'none' });
      countdown.value = 60;
      clearInterval(timer);
      timer = setInterval(() => {
        countdown.value -= 1;
        if (countdown.value <= 0) clearInterval(timer);
      }, 1000);
    } catch (e) {
      console.error(e);
    }
  }
  async function smsLogin() {
    if (!canSubmit.value) return;
    try {
      if (skipSms.value) {
        await zjzAuth.oneClick(phone.value);
      } else {
        await zjzAuth.smsLogin(phone.value, code.value);
      }
      await afterLogin(true);
    } catch (e) {
      console.error(e);
    }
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
  }
  .nav {
    background: $card;
    border-bottom: 1rpx solid $border;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16rpx 24rpx 20rpx;
  }
  .back {
    width: 56rpx;
    font-size: 48rpx;
    color: $text;
    line-height: 1;
  }
  .nav-title {
    font-size: 32rpx;
    font-weight: 700;
    color: $text;
  }
  .nav-r {
    width: 56rpx;
  }
  .scroll {
    flex: 1;
    min-height: 0;
    height: 0;
    padding: 0 48rpx;
  }
  .hero {
    text-align: center;
    padding: 64rpx 0 48rpx;
  }
  .logo {
    width: 128rpx;
    height: 128rpx;
    margin: 0 auto 32rpx;
    border-radius: 32rpx;
    display: block;
    background: transparent;
    filter: drop-shadow(0 12rpx 18rpx rgba(79, 70, 229, 0.2));
  }
  .h1 {
    display: block;
    font-size: 40rpx;
    font-weight: 700;
    color: $text;
    margin-bottom: 8rpx;
  }
  .sub {
    display: block;
    font-size: 26rpx;
    color: $muted;
  }
  .auto-card {
    @include card-surface;
    padding: 52rpx 32rpx;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
  }
  .auto-icon {
    color: $primary;
    font-size: 60rpx;
    animation: auto-spin 1s linear infinite;
  }
  .auto-title { margin-top: 22rpx; color: $text; font-size: 29rpx; font-weight: 700; }
  .auto-desc { margin-top: 10rpx; color: $muted; font-size: 22rpx; }
  .fallback-tip {
    display: flex;
    align-items: flex-start;
    gap: 12rpx;
    margin-bottom: 30rpx;
    padding: 20rpx 22rpx;
    border-radius: 18rpx;
    background: $primary-soft;
    color: $primary;
    font-size: 22rpx;
    line-height: 1.5;
  }
  @keyframes auto-spin { to { transform: rotate(360deg); } }
  .toggle {
    display: flex;
    background: #f3f4f6;
    border-radius: 22rpx;
    padding: 6rpx;
    margin-bottom: 40rpx;
  }
  .toggle-item {
    flex: 1;
    text-align: center;
    padding: 20rpx 0;
    font-size: 26rpx;
    color: $muted;
    border-radius: 16rpx;
    &.on {
      background: $card;
      color: $text;
      font-weight: 600;
      box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04);
    }
  }
  .label {
    display: block;
    font-size: 22rpx;
    color: $muted;
    margin-bottom: 12rpx;
  }
  .field {
    display: flex;
    align-items: center;
    height: 88rpx;
    background: $card;
    border: 1rpx solid $border;
    border-radius: 22rpx;
    padding: 0 24rpx;
    margin-bottom: 28rpx;
    gap: 12rpx;
    &.flex1 {
      flex: 1;
      margin-bottom: 0;
    }
  }
  .field-ico {
    font-size: 28rpx;
    opacity: 0.5;
  }
  .field-input {
    flex: 1;
    height: 100%;
    font-size: 28rpx;
  }
  .ok {
    color: $success;
    font-size: 28rpx;
  }
  .code-row {
    display: flex;
    gap: 20rpx;
    margin-bottom: 28rpx;
  }
  .code-btn {
    height: 88rpx;
    line-height: 88rpx;
    padding: 0 28rpx;
    border-radius: 22rpx;
    border: 1rpx solid $border;
    background: $card;
    font-size: 26rpx;
    color: $text;
    white-space: nowrap;
    &.disabled {
      color: $light;
    }
  }
  .agree {
    display: flex;
    gap: 12rpx;
    align-items: flex-start;
    margin: 8rpx 0 32rpx;
  }
  .check {
    width: 32rpx;
    height: 32rpx;
    border-radius: 8rpx;
    border: 3rpx solid rgba(107, 114, 128, 0.3);
    margin-top: 4rpx;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 20rpx;
    color: #fff;
    &.on {
      border-color: $primary;
      background: $primary;
    }
  }
  .agree-txt {
    font-size: 22rpx;
    color: $muted;
    line-height: 1.5;
  }
  .link {
    color: $primary;
  }
  .submit {
    height: 88rpx;
    line-height: 88rpx;
    text-align: center;
    background: $primary;
    color: #fff;
    border-radius: 22rpx;
    font-size: 30rpx;
    font-weight: 600;
    &.disabled {
      opacity: 0.45;
    }
  }
  .wx-box {
    text-align: center;
    padding: 48rpx 0;
  }
  .wx-ico {
    width: 160rpx;
    height: 160rpx;
    margin: 0 auto 32rpx;
    border-radius: 50%;
    background: rgba(34, 197, 94, 0.1);
    color: #22c55e;
    font-size: 72rpx;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .wx-tip {
    display: block;
    font-size: 26rpx;
    color: $muted;
    margin-bottom: 40rpx;
  }
  .wx-btn {
    height: 88rpx;
    line-height: 88rpx;
    background: #22c55e;
    color: #fff;
    border-radius: 22rpx;
    font-size: 30rpx;
    font-weight: 600;
    margin-bottom: 32rpx;
  }
  .divider {
    height: 1rpx;
    background: $border;
    margin: 40rpx 0;
  }
  .alts {
    display: flex;
    justify-content: center;
    gap: 64rpx;
    padding-bottom: 40rpx;
  }
  .alt {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12rpx;
    font-size: 20rpx;
    color: $muted;
  }
  .alt-ico {
    width: 88rpx;
    height: 88rpx;
    border-radius: 50%;
    background: $card;
    border: 1rpx solid $border;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 28rpx;
    color: #fff;
    &.green {
      background: #22c55e;
      border-color: #22c55e;
    }
    &.gray {
      background: #9ca3af;
      border-color: #9ca3af;
    }
    &.purple {
      background: $primary;
      border-color: $primary;
    }
  }
  .safe {
    height: calc(40rpx + env(safe-area-inset-bottom));
  }
</style>
