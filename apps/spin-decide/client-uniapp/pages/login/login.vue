<template>
  <view class="page">
    <view class="head">
      <text class="title">手机号登录</text>
      <text class="sub">登录后同步你的转盘与决定记录，游客数据自动绑定</text>
    </view>
    <view class="form">
      <view class="field">
        <text class="label">手机号</text>
        <input class="input" type="number" maxlength="11" placeholder="请输入手机号" v-model="mobile" />
      </view>
      <view class="field">
        <text class="label">验证码</text>
        <view class="code-row">
          <input class="input code-input" type="number" maxlength="6" placeholder="请输入验证码" v-model="code" />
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
.page { min-height: 100vh; padding: 80rpx 30rpx 120rpx; box-sizing: border-box; background: #fff; color: #29282b; }
.head { text-align: center; margin-bottom: 46rpx; }
.title { display: block; font-size: 44rpx; font-weight: 900; }
.sub { display: block; margin-top: 8rpx; color: #89868c; font-size: 22rpx; }
.form { padding: 32rpx 28rpx; border-radius: 26rpx; background: #f7f6f8; }
.field { margin-bottom: 26rpx; }
.label { display: block; color: #99959b; font-size: 21rpx; margin-bottom: 12rpx; }
.input { height: 86rpx; background: #fff; border-radius: 18rpx; padding: 0 24rpx; font-size: 28rpx; box-sizing: border-box; }
.code-row { display: flex; gap: 18rpx; align-items: center; }
.code-input { flex: 1; }
.send { flex: none; width: 200rpx; height: 86rpx; line-height: 86rpx; text-align: center; background: #fff; color: #df4c57; border-radius: 18rpx; font-size: 24rpx; font-weight: 800; }
.send.disabled { color: #b6b2b8; }
.cta { height: 86rpx; margin-top: 6rpx; border: 0; border-radius: 43rpx; background: #df4c57; color: #fff; font-size: 28rpx; font-weight: 800; }
.cta::after { border: 0; }
.dev-hint { display: block; margin-top: 20rpx; text-align: center; color: #df4c57; font-size: 22rpx; }
.tip { display: block; margin-top: 30rpx; text-align: center; color: #aaa6ac; font-size: 20rpx; }
</style>
