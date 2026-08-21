<template>
  <view class="page">
    <view class="nav"><text class="back" @click="back">‹</text><text>手机号登录</text><text></text></view>
    <view class="hero">
      <view class="avatar">语</view>
      <view>
        <text class="title">登录胡言乱语生成器</text>
        <text class="sub">登录后同步你的生成记录，游客数据自动绑定</text>
      </view>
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
function toast(t){uni.showToast({title:t,icon:'none'})}
function back(){uni.navigateBack()}
function validMobile(){return /^1[3-9]\d{9}$/.test(mobile.value)}
async function sendCode(){
  if(counting.value)return
  if(!validMobile()){toast('请输入正确的手机号');return}
  try{
    const res=await api.sendSmsCode(mobile.value)
    if(res&&res.devHint){devHint.value=res.devHint;toast(res.devHint)}else{toast('验证码已发送')}
    startCountdown()
  }catch(e){toast(e.message||'发送失败')}
}
function startCountdown(){counting.value=true;seconds.value=60;clearInterval(timer);timer=setInterval(()=>{seconds.value--;if(seconds.value<=0){clearInterval(timer);counting.value=false}},1000)}
async function login(){
  if(!validMobile()){toast('请输入正确的手机号');return}
  if(!code.value){toast('请输入验证码');return}
  loading.value=true
  try{
    const res=await api.smsLogin(mobile.value,code.value)
    setAuth(res.token,res.user)
    toast('登录成功')
    // 本工程「我的」不是 tabBar 页，登录后优先返回上一页，否则跳回「我的」
    setTimeout(()=>{if(getCurrentPages().length>1){uni.navigateBack()}else{uni.redirectTo({url:'/pages/mine/index'})}},400)
  }catch(e){toast(e.message||'登录失败')}finally{loading.value=false}
}
onUnmounted(()=>clearInterval(timer))
</script>
<style scoped>
.page{min-height:100vh;padding:20rpx 30rpx 70rpx;box-sizing:border-box;background:#f8f8f8}
.nav{height:92rpx;display:grid;grid-template-columns:1fr 2fr 1fr;align-items:center;text-align:center;font-size:31rpx;font-weight:700}.back{text-align:left;font-size:56rpx}
.hero{display:flex;align-items:center;gap:22rpx;padding:30rpx;border-radius:18rpx;background:#ffd643;margin-bottom:30rpx}
.avatar{width:88rpx;height:88rpx;border-radius:50%;display:flex;align-items:center;justify-content:center;background:#fff;color:#e8b700;font-size:38rpx;font-weight:900}
.title{display:block;font-size:30rpx;font-weight:800}.sub{display:block;margin-top:6rpx;font-size:22rpx;color:#73611f}
.form{background:#fff;border-radius:18rpx;padding:34rpx 28rpx}
.field{margin-bottom:28rpx}.label{display:block;font-size:23rpx;color:#999;margin-bottom:14rpx}.input{height:88rpx;background:#f6f6f6;border-radius:14rpx;padding:0 24rpx;font-size:28rpx;box-sizing:border-box}
.code-row{display:flex;gap:20rpx;align-items:center}.code-input{flex:1}.send{flex:none;width:200rpx;height:88rpx;line-height:88rpx;text-align:center;background:#fff3c4;color:#d5a900;border-radius:14rpx;font-size:24rpx;font-weight:700}.send.disabled{color:#aaa;background:#f0f0f0}
.cta{margin-top:14rpx;height:92rpx;line-height:92rpx;border-radius:46rpx;background:#ffd643;color:#5c4a00;font-size:30rpx;font-weight:800}
.dev-hint{display:block;margin-top:20rpx;text-align:center;color:#d5a900;font-size:22rpx}
.tip{display:block;margin-top:30rpx;text-align:center;color:#aaa;font-size:20rpx}
</style>
