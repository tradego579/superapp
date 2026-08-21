<template><view class="page"><view class="hero"><view class="top"><view class="avatar">{{currentSymbol}}</view><view v-if="user"><text>{{ user.nickname || maskMobile(user.mobile) }}</text><small>{{ maskMobile(user.mobile) }} · 我的星座：{{currentName}}</small></view><view v-else @click="login"><text>点击登录</text><small>我的星座：{{currentName}}</small></view><b>⚙</b></view><view class="buttons"><text>我的主页 &gt;</text><text>修改资料 &gt;</text><text v-if="!user">领取星豆 &gt;</text><text v-else class="logout-btn" @click="logout">退出登录</text></view></view><view class="card"><text class="title">我的会员</text><view class="vip"><view><b>VIP专区</b><small>可享15大特权</small></view><view><b>蓝钻专区</b><small>可免费测性格</small></view><view><b>星卡专区</b><small>可免费测心理</small></view></view></view><view class="banner">邀请好友加入，<b>奖星豆</b><text>领</text></view><view class="card"><text class="title">我的账户</text><view class="account"><view v-for="x in ['账户充值','星豆专区','福利专区','充值记录','消费记录','星豆记录']" :key="x"><b>▣</b>{{x}}</view></view></view><view class="card"><view class="section"><text>最近记录</text><small>{{rows.length}} 条</small></view><scroll-view class="chips" scroll-x><text v-for="s in signs" :key="s.id" :class="{on:s.id===myId}" @click="pick(s.id)">{{s.symbol}} {{s.name}}</text></scroll-view><view v-if="!rows.length" class="empty">还没有记录，去测一次吧</view><view v-for="r in rows.slice(0,4)" :key="r.id" class="record"><text>{{kindLabel(r.kind)}} · {{r.title}}</text><small>{{r.result}}</small></view></view></view></template>
<script setup>
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { api, mySignId, setMySign, currentUser, clearAuth } from '../../utils/api'
const signs = ref([]), rows = ref([]), myId = ref(mySignId())
const user = ref(null)
const current = computed(() => signs.value.find(s => s.id === myId.value))
const currentName = computed(() => { const c = current.value; return (c && c.name) || '未选择' })
const currentSymbol = computed(() => { const c = current.value; return (c && c.symbol) || '☆' })
const kindLabel = k => ({ quiz: '心理测试', match: '星座配对', combo: '生肖血型', fortune: '今日运势' }[k] || k)
function maskMobile(m){return m && m.length >= 7 ? m.slice(0,3) + '****' + m.slice(-4) : (m || '')}
function pick(id){myId.value=id;setMySign(id);uni.showToast({title:'已切换星座',icon:'none'})}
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
onShow(async()=>{myId.value=mySignId();user.value=currentUser();try{signs.value=(await api.signs())?.list||[]}catch(e){uni.showToast({title:e.message||'加载失败',icon:'none'})}load()})
</script>
<style scoped>.page{min-height:100vh;padding-bottom:150rpx;background:#f6f7f8}.hero{padding:42rpx 24rpx 28rpx;background:#e8f7f7}.top{display:flex;align-items:center;gap:20rpx}.avatar{width:90rpx;height:90rpx;border-radius:50%;display:flex;align-items:center;justify-content:center;background:#efc47d;color:#fff;font-size:40rpx}.top text{display:block;font-size:29rpx;font-weight:700}.top small{display:block;margin-top:7rpx;color:#819b9c}.top b{margin-left:auto;font-size:32rpx;color:#829899}.buttons{display:grid;grid-template-columns:repeat(3,1fr);gap:14rpx;margin-top:28rpx}.buttons text{padding:13rpx 5rpx;border-radius:24rpx;background:#fff;text-align:center;color:#999;font-size:20rpx}.card{margin:18rpx 20rpx 0;padding:22rpx;border-radius:18rpx;background:#fff}.title{display:block;font-size:27rpx;font-weight:700}.vip{display:grid;grid-template-columns:repeat(3,1fr);gap:10rpx;margin-top:18rpx}.vip>view{padding:18rpx 6rpx;border-radius:12rpx;text-align:center;background:#fff6d7}.vip>view:nth-child(2){background:#eef1ff}.vip>view:nth-child(3){background:#fff0f1}.vip b,.vip small{display:block}.vip b{color:#c99a1d;font-size:22rpx}.vip small{margin-top:4rpx;color:#aaa;font-size:17rpx}.banner{position:relative;margin:18rpx 20rpx 0;padding:26rpx;border:4rpx solid #62c7c9;border-radius:13rpx;background:#fff9df;font-size:27rpx;font-weight:700}.banner b{color:#46bfc2}.banner text{float:right;width:58rpx;height:58rpx;border-radius:50%;background:#f2bb5f;text-align:center;line-height:58rpx;color:#fff}.account{display:grid;grid-template-columns:repeat(3,1fr);gap:24rpx 8rpx;margin-top:24rpx;color:#666;font-size:21rpx}.account b{margin-right:8rpx;color:#62c7c9}.section{display:flex;justify-content:space-between;font-weight:700}.section small{color:#aaa;font-weight:400}.chips{white-space:nowrap;margin-top:18rpx}.chips text{display:inline-block;margin-right:10rpx;padding:10rpx 18rpx;border-radius:22rpx;background:#f3f3f3;font-size:20rpx}.chips .on{background:#62c7c9;color:#fff}.record{padding:18rpx 0;border-bottom:1rpx solid #eee}.record text,.record small{display:block}.record small{margin-top:6rpx;color:#999;font-size:20rpx;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.empty{text-align:center;padding:50rpx;color:#aaa}.buttons .logout-btn{color:#46bfc2;font-weight:700}</style>
