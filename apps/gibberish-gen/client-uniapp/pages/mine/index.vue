<template>
  <view class="page">
    <view class="nav"><text class="back" @click="back">‹</text><text>我的收藏</text><text></text></view>
    <view class="hero">
      <view class="avatar">语</view>
      <view v-if="user">
        <text class="appname">{{ user.nickname || maskMobile(user.mobile) }}</text>
        <text class="desc">{{ maskMobile(user.mobile) }} · 已同步生成记录</text>
      </view>
      <view v-else @click="login">
        <text class="appname">游客模式</text>
        <text class="desc">点击登录，同步你的生成记录 ›</text>
      </view>
    </view>
    <view v-if="user" class="logout" @click="logout">退出登录</view>
    <view class="section"><text>最近生成</text><text class="count">{{ rows.length }} 条</text></view>
    <view v-if="!rows.length" class="empty">还没有记录，去生成一条吧</view>
    <view v-for="r in rows" :key="r.id" class="item" @click="copy(r.result)">
      <view class="meta"><text>{{ r.categoryName }}</text><text>{{ format(r.createdAt) }}</text></view>
      <text class="val">{{ r.result }}</text>
      <text class="copy">点击复制</text>
    </view>
  </view>
</template>
<script setup>
import { onShow } from '@dcloudio/uni-app'
import { ref } from 'vue'
import { api, currentUser, clearAuth } from '../../utils/api'
const rows = ref([])
const user = ref(null)
function back(){uni.navigateBack()}
function maskMobile(m){return m && m.length >= 7 ? m.slice(0,3) + '****' + m.slice(-4) : (m || '')}
function format(t){if(!t)return'';const d=new Date(t);return Number.isNaN(d.getTime())?String(t).slice(0,10):`${d.getMonth()+1}/${d.getDate()}`}
function copy(text){uni.setClipboardData({data:text,success:()=>uni.showToast({title:'已复制',icon:'none'})})}
function login(){uni.navigateTo({url:'/pages/login/login'})}
function logout(){
  uni.showModal({
    title: '退出登录',
    content: '退出后将回到游客模式，已同步的数据不受影响',
    success: (res) => {
      if (res.confirm) {
        clearAuth()
        user.value = null
        load()
        uni.showToast({ title: '已退出登录', icon: 'none' })
      }
    },
  })
}
async function load(){
  try{rows.value=(await api.records())?.list||[]}catch(e){uni.showToast({title:e.message||'加载失败',icon:'none'})}
}
// onShow 刷新登录态：从登录页返回后立刻显示已登录信息
onShow(()=>{user.value=currentUser();load()})
</script>
<style scoped>
.page{min-height:100vh;padding:20rpx 30rpx 70rpx;box-sizing:border-box;background:#f8f8f8}.nav{height:92rpx;display:grid;grid-template-columns:1fr 2fr 1fr;align-items:center;text-align:center;font-size:31rpx;font-weight:700}.back{text-align:left;font-size:56rpx}.hero{display:flex;align-items:center;gap:22rpx;padding:30rpx;border-radius:18rpx;background:#ffd643}.avatar{width:88rpx;height:88rpx;border-radius:50%;display:flex;align-items:center;justify-content:center;background:#fff;color:#e8b700;font-size:38rpx;font-weight:900}.appname{display:block;font-size:30rpx;font-weight:800}.desc{display:block;margin-top:6rpx;font-size:22rpx;color:#73611f}.logout{margin-top:18rpx;padding:22rpx;border-radius:16rpx;background:#fff;text-align:center;color:#d5a900;font-size:26rpx;font-weight:700}.section{display:flex;justify-content:space-between;margin:36rpx 4rpx 16rpx;font-size:27rpx;font-weight:700}.count{color:#aaa;font-weight:400}.item{margin-bottom:18rpx;padding:26rpx;border-radius:16rpx;background:#fff}.meta{display:flex;justify-content:space-between;color:#aaa;font-size:21rpx}.meta text:first-child{color:#d5a900;font-weight:700}.val{display:block;margin-top:14rpx;font-size:26rpx;line-height:1.65}.copy{display:block;margin-top:12rpx;text-align:right;color:#d5a900;font-size:20rpx}.empty{text-align:center;padding:120rpx 0;color:#aaa}
</style>
