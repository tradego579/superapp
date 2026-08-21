<template>
  <view class="page">
    <view class="head"><text class="kicker">HEALTH PROFILE</text><text class="title">我的健康</text><text class="sub">每天30秒，记录身体变化</text></view>
    <view class="profile">
      <view class="avatar">健</view>
      <view v-if="user">
        <text class="name">{{ user.nickname || maskMobile(user.mobile) }}</text>
        <text class="desc">{{ maskMobile(user.mobile) }} · 已同步健康记录</text>
      </view>
      <view v-else>
        <text class="name">游客模式</text>
        <text class="desc">登录后可同步你的健康记录</text>
      </view>
    </view>
    <view class="group">
      <view v-if="!user" class="item" @click="login"><text>登录 / 绑定手机号</text><text>›</text></view>
      <view v-if="!user" class="line"></view>
      <view class="item" @click="records"><text>我的健康报告</text><text>›</text></view>
      <view class="line"></view>
      <view class="item"><text>测量提醒</text><switch color="#ff4f57" :checked="true"/></view>
      <view class="line"></view>
      <view class="item"><text>数据与隐私</text><text>›</text></view>
      <block v-if="user">
        <view class="line"></view>
        <view class="item" @click="logout"><text class="logout-text">退出登录</text><text>›</text></view>
      </block>
    </view>
    <view class="notice"><view class="tip-icon">♥</view><view><text class="notice-title">健康提示</text><text>实时记录血压、心率、呼吸、HRV、BMI 等关键健康数据，帮助清晰掌握身体变化趋势。</text></view></view>
    <view class="warn"><text>重要说明</text><text>所有评估结果仅供提高健康认知，不能替代医疗专业人员的判断。如有健康问题请及时就医。</text></view>
  </view>
</template>
<script setup>
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { currentUser, clearAuth } from '../../utils/api'
const user = ref(null)
// onShow 刷新登录态：从登录页返回后立刻显示已登录信息
onShow(() => { user.value = currentUser() })
function maskMobile(m){return m && m.length >= 7 ? m.slice(0,3) + '****' + m.slice(-4) : (m || '')}
function records(){uni.switchTab({url:'/pages/record/list'})}
function login(){uni.navigateTo({url:'/pages/login/login'})}
function logout(){
  uni.showModal({
    title: '退出登录',
    content: '退出后将回到游客模式，已同步的数据不受影响',
    success: (res) => {
      if (res.confirm) {
        clearAuth()
        user.value = null
        uni.showToast({ title: '已退出登录', icon: 'none' })
      }
    },
  })
}
</script>
<style scoped>
.page{min-height:100vh;padding:58rpx 32rpx 120rpx;background:radial-gradient(circle at 90% 0,#ffe7e9 0,transparent 34%),linear-gradient(150deg,#fff8f8,#f8f8fc 48%);box-sizing:border-box;color:#302235}
.head{text-align:center}.kicker{display:block;color:#ff6a71;font-size:18rpx;letter-spacing:.2em;margin-bottom:8rpx}.title{display:block;font-size:40rpx;font-weight:850}.sub{display:block;color:#948a97;font-size:21rpx;margin-top:8rpx}
.profile{display:flex;align-items:center;gap:24rpx;margin:42rpx 0;padding:28rpx;background:#fff;border-radius:26rpx;box-shadow:0 8rpx 25rpx rgba(71,44,64,.07)}
.avatar{width:96rpx;height:96rpx;border-radius:50%;background:linear-gradient(145deg,#ff777d,#ff454d);display:flex;align-items:center;justify-content:center;color:#fff;font-size:32rpx;font-weight:800}
.name{display:block;font-size:29rpx;font-weight:800}.desc{display:block;color:#aaa;font-size:20rpx;margin-top:8rpx}
.group{background:#fff;border-radius:24rpx;padding:0 26rpx;box-shadow:0 8rpx 24rpx rgba(71,44,64,.05)}
.item{height:96rpx;display:flex;align-items:center;justify-content:space-between;font-size:25rpx}
.item text:last-child{color:#aaa;font-size:38rpx}.logout-text{color:#ff4f57}.line{height:1rpx;background:#f0edf0}
.notice,.warn{padding:28rpx;margin-top:24rpx;border-radius:24rpx;font-size:21rpx;line-height:1.8;background:#fff;box-shadow:0 8rpx 24rpx rgba(71,44,64,.05)}
.notice{display:flex;gap:20rpx;color:#796d7a}.tip-icon{width:52rpx;height:52rpx;flex:none;border-radius:50%;display:flex;align-items:center;justify-content:center;background:#ffe5e7;color:#ff4f57}
.notice-title{display:block;color:#ff4f57;font-weight:800;font-size:25rpx}
.warn{border-left:6rpx solid #ffb2b6;color:#8d818c}.warn text{display:block}.warn text:first-child{font-weight:800;color:#ff626a;font-size:25rpx}
</style>
