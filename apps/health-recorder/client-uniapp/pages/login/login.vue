<template>
  <view class="page">
    <view class="head">
      <text class="kicker">HEALTH ACCOUNT</text>
      <text class="title">手机号登录</text>
      <text class="sub">登录后同步你的健康记录，游客数据自动绑定</text>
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
    setTimeout(()=>{if(getCurrentPages().length>1){uni.navigateBack()}else{uni.switchTab({url:'/pages/mine/index'})}},400)
  }catch(e){toast(e.message||'登录失败')}finally{loading.value=false}
}
onUnmounted(()=>clearInterval(timer))
</script>
<style scoped>
.page{min-height:100vh;padding:80rpx 40rpx 120rpx;box-sizing:border-box;background:radial-gradient(circle at 90% 0,#ffe7e9 0,transparent 34%),linear-gradient(150deg,#fff8f8,#f8f8fc 48%);color:#302235}
.head{text-align:center;margin-bottom:56rpx}.kicker{display:block;color:#ff6a71;font-size:18rpx;letter-spacing:.2em;margin-bottom:8rpx}.title{display:block;font-size:44rpx;font-weight:850}.sub{display:block;color:#948a97;font-size:22rpx;margin-top:10rpx}
.form{background:#fff;border-radius:28rpx;padding:36rpx 30rpx;box-shadow:0 8rpx 25rpx rgba(71,44,64,.07)}
.field{margin-bottom:28rpx}.label{display:block;font-size:23rpx;color:#796d7a;margin-bottom:14rpx}.input{height:88rpx;background:#f6f6f9;border-radius:18rpx;padding:0 24rpx;font-size:28rpx;box-sizing:border-box}
.code-row{display:flex;gap:20rpx;align-items:center}.code-input{flex:1}.send{flex:none;width:200rpx;height:88rpx;line-height:88rpx;text-align:center;background:#ffe5e7;color:#ff4f57;border-radius:18rpx;font-size:24rpx;font-weight:700}.send.disabled{color:#b8aab4;background:#f0edf0}
.cta{margin-top:14rpx;height:92rpx;line-height:92rpx;border-radius:46rpx;background:linear-gradient(145deg,#ff777d,#ff454d);color:#fff;font-size:30rpx;font-weight:800}
.dev-hint{display:block;margin-top:20rpx;text-align:center;color:#ff4f57;font-size:22rpx}
.tip{display:block;margin-top:30rpx;text-align:center;color:#aaa;font-size:20rpx}
</style>
