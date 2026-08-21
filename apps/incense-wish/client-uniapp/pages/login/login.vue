<template>
  <view class="page">
    <view class="intro">
      <text class="eyebrow">MOMENT OF PEACE</text>
      <text class="brand">手机号登录</text>
      <text class="desc">登录后同步你的心愿与上香记录，游客数据自动绑定</text>
    </view>

    <view class="form">
      <view class="field">
        <text class="label">手机号</text>
        <input class="input" type="number" maxlength="11" placeholder="请输入手机号" placeholder-class="ph" v-model="mobile" />
      </view>
      <view class="field">
        <text class="label">验证码</text>
        <view class="code-row">
          <input class="input code-input" type="number" maxlength="6" placeholder="请输入验证码" placeholder-class="ph" v-model="code" />
          <text class="send" :class="{ disabled: counting }" @click="sendCode">{{ counting ? seconds + 's 后重发' : '发送验证码' }}</text>
        </view>
      </view>
      <button class="cta" :disabled="loading" @click="login">{{ loading ? '登录中…' : '登录' }}</button>
      <text v-if="devHint" class="dev-hint">{{ devHint }}</text>
    </view>
    <text class="tip">未注册的手机号验证通过后将自动注册</text>
  </view>
</template>

<script setup>
import { onUnmounted, ref } from 'vue'
import { api, setAuth } from '../../utils/api'
const mobile = ref('')
const code = ref('')
const devHint = ref('')
const counting = ref(false)
const seconds = ref(60)
const loading = ref(false)
let timer = null
function toast(t) { uni.showToast({ title: t, icon: 'none' }) }
function validMobile() { return /^1[3-9]\d{9}$/.test(mobile.value) }
async function sendCode() {
  if (counting.value) return
  if (!validMobile()) { toast('请输入正确的手机号'); return }
  try {
    const res = await api.sendSmsCode(mobile.value)
    if (res && res.devHint) { devHint.value = res.devHint; toast(res.devHint) } else { toast('验证码已发送') }
    startCountdown()
  } catch (e) { toast(e.message || '发送失败') }
}
function startCountdown() { counting.value = true; seconds.value = 60; clearInterval(timer); timer = setInterval(() => { seconds.value--; if (seconds.value <= 0) { clearInterval(timer); counting.value = false } }, 1000) }
async function login() {
  if (!validMobile()) { toast('请输入正确的手机号'); return }
  if (!code.value) { toast('请输入验证码'); return }
  loading.value = true
  try {
    const res = await api.smsLogin(mobile.value, code.value)
    setAuth(res.token, res.user)
    toast('登录成功')
    setTimeout(() => { if (getCurrentPages().length > 1) { uni.navigateBack() } else { uni.switchTab({ url: '/pages/mine/index' }) } }, 400)
  } catch (e) { toast(e.message || '登录失败') } finally { loading.value = false }
}
onUnmounted(() => clearInterval(timer))
</script>

<style scoped>
.page {
  min-height: 100vh;
  padding: 80rpx 36rpx 100rpx;
  background: #000;
  box-sizing: border-box;
}
.intro { text-align: center; margin: 20rpx 0 58rpx; }
.eyebrow { display: block; color: #6f6255; font: 18rpx/1.4 Georgia, serif; letter-spacing: .28em; margin-bottom: 16rpx; }
.brand { display: block; font-size: 34rpx; color: #fff; letter-spacing: .42em; transform: translateX(.21em); }
.desc { display: block; margin-top: 16rpx; color: #686868; font-size: 22rpx; }
.form { background: #0a0a0a; border: 1rpx solid #24201c; border-radius: 22rpx; padding: 36rpx 28rpx; }
.field { margin-bottom: 28rpx; }
.label { display: block; color: #8a7f72; font-size: 22rpx; margin-bottom: 14rpx; letter-spacing: .1em; }
.input { height: 88rpx; background: #141210; border: 1rpx solid #24201c; border-radius: 16rpx; padding: 0 24rpx; font-size: 28rpx; color: #d4d0cb; box-sizing: border-box; }
.ph { color: #4a453f; }
.code-row { display: flex; gap: 20rpx; align-items: center; }
.code-input { flex: 1; }
.send { flex: none; width: 200rpx; height: 88rpx; line-height: 88rpx; text-align: center; background: #1d1812; color: #c8a77e; border: 1rpx solid #3a2f22; border-radius: 16rpx; font-size: 24rpx; }
.send.disabled { color: #55514d; background: #111; border-color: #24201c; }
.cta { margin-top: 14rpx; height: 92rpx; line-height: 92rpx; border-radius: 46rpx; background: linear-gradient(145deg, #c8a77e, #a98560); color: #14100a; font-size: 30rpx; font-weight: 700; letter-spacing: .2em; }
.cta::after { border: 0; }
.dev-hint { display: block; margin-top: 20rpx; text-align: center; color: #c8a77e; font-size: 22rpx; }
.tip { display: block; margin-top: 30rpx; text-align: center; color: #45413d; font-size: 20rpx; letter-spacing: .08em; }
</style>
