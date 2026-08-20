<template>
  <view class="page">
    <view class="top"><text class="title">30秒测量</text><text class="sub">查看20+健康指标</text></view>
    <view class="phone-card">
      <view class="nav"><text>‹</text><text>测一测</text><text></text></view>
      <text class="guide">{{ scanning ? '检测进行顺利，请保持静止' : '将面部置于圆圈中，保持光线均匀' }}</text>
      <view class="scan-wrap" :class="{ active: scanning }">
        <image class="face" src="/static/generated/scan-face.png" mode="aspectFill" />
        <view v-if="scanning" class="scan-line"></view>
        <view class="corner c1"></view><view class="corner c2"></view><view class="corner c3"></view><view class="corner c4"></view>
      </view>
      <text class="seconds">{{ scanning ? Math.max(0, Math.ceil(30 * (1 - (scan.progress || 0)))) : '30' }}<text class="s">s</text></text>
      <view class="progress"><view class="progress-fill" :style="{ width: Math.round((scan.progress || 0) * 100) + '%' }"></view></view>
      <text class="pulse">♥ {{ scanning ? '正在采集健康数据' : '准备就绪' }}</text>
    </view>
    <view v-if="scan.status === 'done'" class="result" @click="openReport">
      <view><text class="result-title">测量完成</text><text class="result-sub">心率 {{ scan.heartRate }} bpm · 血压 {{ scan.systolic }}/{{ scan.diastolic }}</text></view><text>查看报告 ›</text>
    </view>
    <button class="cta" :disabled="scanning" @click="onScan">{{ scanning ? '测量中…' : scan.status === 'done' ? '重新测量' : '开始测量' }}</button>
    <text class="disclaimer">本结果仅作健康参考，不能替代医疗专业人员的判断</text>
  </view>
</template>
<script setup>
import { computed, onUnmounted, ref } from 'vue'
import { api } from '../../utils/api'
const scan = ref({})
const scanning = computed(() => scan.value.status === 'scanning')
let timer = null
async function onScan(){try{scan.value=await api.startScan();poll()}catch(e){uni.showToast({title:e.message||'开始失败',icon:'none'})}}
function poll(){clearInterval(timer);timer=setInterval(async()=>{if(!scan.value.id)return;try{scan.value=await api.getScan(scan.value.id);if(scan.value.status==='done')clearInterval(timer)}catch(_){}},400)}
function openReport(){if(scan.value.id)uni.navigateTo({url:`/pages/record/detail?id=${scan.value.id}`})}
onUnmounted(()=>clearInterval(timer))
</script>
<style scoped>
.page{min-height:100vh;padding:38rpx 30rpx 120rpx;box-sizing:border-box;background:radial-gradient(circle at 90% 0,#ffe8e8 0,transparent 34%),linear-gradient(145deg,#f7f7ff,#fff 62%);color:#302235}.top{text-align:center;margin:20rpx 0 30rpx}.title{display:block;font-size:58rpx;font-weight:900;letter-spacing:.04em}.sub{display:block;margin-top:8rpx;font-size:30rpx;font-weight:650}.phone-card{width:620rpx;min-height:820rpx;margin:auto;padding:28rpx 34rpx;box-sizing:border-box;background:#fff;border:12rpx solid #332f36;border-bottom:0;border-radius:76rpx 76rpx 0 0;box-shadow:0 12rpx 30rpx rgba(51,47,54,.16)}.nav{display:grid;grid-template-columns:1fr 1fr 1fr;font-size:28rpx;text-align:center}.nav text:first-child{text-align:left;font-size:48rpx}.guide{display:block;margin:82rpx 0 34rpx;text-align:center;font-size:25rpx;font-weight:650}.scan-wrap{position:relative;width:390rpx;height:390rpx;margin:auto;border-radius:50%;overflow:hidden;background:#f1f1f1;border:10rpx solid #f1efed}.scan-wrap.active{box-shadow:0 0 0 8rpx rgba(255,79,87,.12)}.face{width:100%;height:100%;filter:hue-rotate(105deg) saturate(.35) brightness(1.25)}.scan-line{position:absolute;left:8%;right:8%;height:4rpx;background:#ff4f57;box-shadow:0 0 18rpx #ff4f57;animation:sweep 1.6s linear infinite}.corner{position:absolute;width:30rpx;height:30rpx;border-color:#fff;border-style:solid}.c1{left:40rpx;top:48rpx;border-width:5rpx 0 0 5rpx;border-radius:12rpx 0 0}.c2{right:40rpx;top:48rpx;border-width:5rpx 5rpx 0 0;border-radius:0 12rpx 0 0}.c3{left:40rpx;bottom:48rpx;border-width:0 0 5rpx 5rpx}.c4{right:40rpx;bottom:48rpx;border-width:0 5rpx 5rpx 0}.seconds{display:block;text-align:center;font-size:74rpx;margin-top:35rpx;color:#171717}.s{font-size:42rpx}.progress{height:10rpx;border-radius:10rpx;background:#eee;margin:28rpx 14rpx 20rpx;overflow:hidden}.progress-fill{height:100%;background:#ff4f57;transition:width .4s}.pulse{display:block;text-align:center;color:#999;font-size:22rpx}.result{display:flex;justify-content:space-between;align-items:center;background:#fff;margin-top:-40rpx;padding:24rpx;border-radius:24rpx;box-shadow:0 8rpx 24rpx rgba(59,44,61,.12);position:relative}.result-title{display:block;color:#ff4f57;font-weight:700}.result-sub{font-size:21rpx;color:#888}.cta{height:88rpx;margin-top:24rpx;border:0;border-radius:44rpx;background:linear-gradient(135deg,#ff646b,#ff4149);color:#fff;font-size:28rpx;font-weight:700}.cta::after{border:0}.disclaimer{display:block;text-align:center;color:#b4afb7;font-size:19rpx;margin-top:18rpx}@keyframes sweep{from{top:10%}to{top:90%}}
</style>
