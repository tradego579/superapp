<template>
  <view class="page">
    <view class="head">
      <text class="title">发现</text>
      <text class="sub">聚会游戏小帮手</text>
    </view>

    <view class="grid">
      <view v-for="t in tools" :key="t.id" class="card" :class="{ on: tool === t.id }" @click="tool = t.id">
        <text class="emoji">{{ t.emoji }}</text>
        <text class="name">{{ t.name }}</text>
      </view>
    </view>

    <view class="panel">
      <view v-if="tool === 'dice'" class="dice" :class="{ roll: animating }">{{ result || '?' }}</view>
      <view v-else-if="tool === 'coin'" class="coin" :class="{ flip: animating }">{{ result || '正 / 反' }}</view>
      <view v-else-if="tool === 'number'" class="num-box">
        <view class="row">
          <input v-model.number="minV" class="inp" type="number" />
          <text>至</text>
          <input v-model.number="maxV" class="inp" type="number" />
        </view>
        <text class="big">{{ result || '—' }}</text>
      </view>
      <view v-else-if="tool === 'bomb'" class="bomb-grid">
        <view
          v-for="n in 9"
          :key="n"
          class="cell"
          :class="{ boom: revealed && n === bomb, safe: revealed && n !== bomb && n === picked, dead: revealed && n === picked && n === bomb }"
          @click="tapBomb(n)"
        >{{ revealed && n === bomb ? '💣' : n }}</view>
      </view>
      <view v-else class="finger">
        <view class="compass" :style="{ transform: `rotate(${fingerDeg}deg)` }">▲</view>
        <text class="big">{{ result || '上 / 右 / 下 / 左' }}</text>
      </view>
    </view>

    <button class="cta" :disabled="busy" @click="play">{{ cta }}</button>
  </view>
</template>

<script setup>
import { computed, ref } from 'vue'
import { api } from '../../utils/api'

const tools = [
  { id: 'dice', name: '掷骰子', emoji: '🎲' },
  { id: 'coin', name: '抛硬币', emoji: '🪙' },
  { id: 'number', name: '随机数', emoji: '🔢' },
  { id: 'bomb', name: '不要点炸弹', emoji: '💣' },
  { id: 'finger', name: '指尖轮盘', emoji: '👆' },
]
const tool = ref('dice')
const result = ref('')
const busy = ref(false)
const animating = ref(false)
const minV = ref(1)
const maxV = ref(100)
const bomb = ref(0)
const picked = ref(0)
const revealed = ref(false)
const fingerDeg = ref(0)

const cta = computed(() => {
  if (busy.value) return '进行中…'
  if (tool.value === 'bomb') return revealed.value ? '再来一局' : '开始，然后别点炸弹'
  return '开始'
})

async function play() {
  if (busy.value) return
  if (tool.value === 'bomb' && !revealed.value && bomb.value) return
  busy.value = true
  animating.value = true
  result.value = ''
  revealed.value = false
  picked.value = 0
  try {
    const extra = tool.value === 'number' ? { min: Number(minV.value) || 1, max: Number(maxV.value) || 100 } : {}
    const rec = await api.play({ tool: tool.value, extra })
    if (tool.value === 'bomb') {
      bomb.value = parseInt(String(rec.result).replace(/\D/g, ''), 10) || 1
      result.value = '点一个格子，别点到炸弹'
    } else if (tool.value === 'finger') {
      const map = { 上: 0, 右: 90, 下: 180, 左: 270 }
      fingerDeg.value += 360 * 5 + (map[rec.result] || 0)
      setTimeout(() => { result.value = rec.result }, 900)
    } else {
      setTimeout(() => { result.value = rec.result }, 500)
    }
  } catch (e) {
    uni.showToast({ title: e.message || '失败', icon: 'none' })
  } finally {
    setTimeout(() => { busy.value = false; animating.value = false }, 900)
  }
}

function tapBomb(n) {
  if (!bomb.value || revealed.value) return
  picked.value = n
  revealed.value = true
  result.value = n === bomb.value ? '炸了！' : '安全过关'
}
</script>

<style scoped>
.page { min-height: 100vh; padding: 56rpx 28rpx 140rpx; box-sizing: border-box; background: #fff; color: #29282b; }
.head { text-align: center; margin-bottom: 28rpx; }
.kicker { display: block; color: #ffd369; font-size: 18rpx; letter-spacing: .28em; }
.title { display: block; margin-top: 10rpx; font-size: 44rpx; font-weight: 900; }
.sub { display: block; margin-top: 8rpx; color: #8b888e; font-size: 22rpx; }
.grid { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 16rpx; }
.card { padding: 22rpx 8rpx; text-align: center; border-radius: 22rpx; background: #f3f1f5; box-shadow:0 7rpx 18rpx rgba(38,34,43,.08); }
.card:nth-child(1){background:#8b79dc;color:#fff}.card:nth-child(2){background:#f2a953;color:#fff}.card:nth-child(3){background:#eb8274;color:#fff}.card:nth-child(4){background:#7599eb;color:#fff}.card:nth-child(5){background:#55b5b9;color:#fff}.card.on { outline:5rpx solid rgba(223,76,87,.25); }
.emoji { display: block; font-size: 40rpx; }
.name { display: block; margin-top: 8rpx; font-size: 22rpx; font-weight: 700; }
.panel { min-height: 420rpx; margin-top: 28rpx; padding: 32rpx; border-radius: 28rpx; background: #f7f6f8; display: flex; align-items: center; justify-content: center; }
.dice, .coin, .big { font-size: 88rpx; font-weight: 900; text-align: center; }
.dice.roll { animation: shake .5s; }
.coin.flip { animation: flip .7s; }
.num-box { width: 100%; text-align: center; }
.row { display: flex; align-items: center; justify-content: center; gap: 16rpx; margin-bottom: 24rpx; }
.inp { width: 160rpx; padding: 16rpx; border-radius: 14rpx; background: #fff; color: #29282b; text-align: center; }
.bomb-grid { display: grid; grid-template-columns: repeat(3, 120rpx); gap: 16rpx; }
.cell { height: 120rpx; border-radius: 18rpx; background: #3a2460; display: flex; align-items: center; justify-content: center; font-size: 36rpx; font-weight: 800; }
.cell.safe { background: #1dd1a1; color: #083; }
.cell.boom, .cell.dead { background: #ff6b6b; }
.finger { text-align: center; }
.compass { font-size: 72rpx; color: #ffd369; transition: transform 1s cubic-bezier(.12,.7,.08,1); }
.cta { height: 88rpx; margin-top: 28rpx; border: 0; border-radius: 44rpx; background: #df4c57; color: #fff; font-size: 28rpx; font-weight: 800; }
.cta::after { border: 0; }
@keyframes shake { 50% { transform: rotate(18deg) scale(1.08); } }
@keyframes flip { 50% { transform: rotateY(180deg); } }
</style>
