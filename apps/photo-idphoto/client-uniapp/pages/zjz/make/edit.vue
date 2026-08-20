<template>
  <view class="page">
    <view class="nav"><view class="nav-btn ri-arrow-left-s-line" @tap="back" /><text>照片编辑</text><view class="nav-btn ri-question-line" /></view>
    <view class="stage">
      <view class="stage-tip"><text class="ri-drag-move-2-line" />拖动照片调整位置</view>
      <view class="frame" :style="frameStyle">
        <text class="measure top">{{ widthPx }}px</text><text class="measure left">{{ heightPx }}px</text><text class="measure right">{{ mmHeight }}mm</text><text class="measure bottom">{{ mmWidth }}mm</text>
        <view class="photo-bg" :style="{ background: bg }"><image class="photo" :src="image" mode="aspectFill" :style="{ filter: activeFilter }" /></view>
        <view v-for="p in ['tl','tr','bl','br']" :key="p" class="corner" :class="p" />
      </view>
    </view>

    <view class="panel">
      <view class="tabs">
        <view v-for="(t,i) in tabs" :key="t.name" class="tab" :class="{ on: i === tabIndex }" @tap="tabIndex = i"><text :class="t.icon" /><text>{{ t.name }}</text></view>
      </view>
      <view class="panel-body">
        <scroll-view v-if="tabIndex === 0" scroll-x class="opt-row" :show-scrollbar="false"><view class="opt-list">
          <view v-for="(c,i) in bgColors" :key="c.name" class="color-item" :class="{ on: i === bgIndex }" @tap="bgIndex = i"><view class="bg-dot" :style="{ background: c.value }"><text v-if="i === bgIndex" class="ri-check-line" /></view><text>{{ c.name }}</text></view>
        </view></scroll-view>
        <scroll-view v-else-if="tabIndex === 1" scroll-x class="opt-row" :show-scrollbar="false"><view class="opt-list">
          <view v-for="(b,i) in beauty" :key="b.name" class="tool-item" :class="{ on: i === beautyIndex }" @tap="beautyIndex = i"><view class="tool-icon"><text :class="b.icon" /></view><text>{{ b.name }}</text></view>
        </view></scroll-view>
        <scroll-view v-else-if="tabIndex === 2" scroll-x class="opt-row" :show-scrollbar="false"><view class="opt-list">
          <view v-for="(m,i) in makeup" :key="m.name" class="makeup-item" :class="{ on: i === makeupIndex }" @tap="makeupIndex = i"><image :src="image" mode="aspectFill" :style="{ filter: m.filter }" /><text>{{ m.name }}</text></view>
        </view></scroll-view>
        <scroll-view v-else scroll-x class="opt-row" :show-scrollbar="false"><view class="opt-list">
          <view v-for="(l,i) in layouts" :key="l.name" class="layout-item" :class="{ on: i === layoutIndex }" @tap="layoutIndex = i"><view class="layout-grid" :class="`count-${l.count}`"><view v-for="n in l.count" :key="n" class="layout-cell" /></view><text>{{ l.name }}</text></view>
        </view></scroll-view>
      </view>
      <view class="save-btn" @tap="save"><text class="ri-download-2-line" />保存证件照</view>
    </view>
  </view>
</template>

<script setup>
  import { computed, ref } from 'vue';
  import { onLoad } from '@dcloudio/uni-app';
  const tabs = [{name:'背景',icon:'ri-palette-line'},{name:'美颜',icon:'ri-sparkling-line'},{name:'美妆',icon:'ri-brush-2-line'},{name:'排版',icon:'ri-layout-grid-line'}];
  const tabIndex=ref(0), spec=ref({}), image=ref('/static/zjz/template-id-white.jpg'), bgIndex=ref(1), beautyIndex=ref(0), makeupIndex=ref(0), layoutIndex=ref(0);
  const bgColors=[{name:'蓝色',value:'#2E8CF0'},{name:'白色',value:'#FFFFFF'},{name:'红色',value:'#E64545'},{name:'浅蓝',value:'#75B7EB'},{name:'深蓝',value:'#294864'},{name:'酒红',value:'#842D3A'},{name:'灰色',value:'#AAB6C0'}];
  const beauty=[{name:'原图',icon:'ri-reset-left-line',filter:'none'},{name:'自然',icon:'ri-magic-line',filter:'brightness(1.06) saturate(1.06)'},{name:'美白',icon:'ri-sun-line',filter:'brightness(1.12)'},{name:'磨皮',icon:'ri-drop-line',filter:'blur(.6px) brightness(1.04)'},{name:'清晰',icon:'ri-focus-3-line',filter:'contrast(1.06)'}];
  const makeup=[{name:'原图',filter:'none'},{name:'白茶',filter:'sepia(.12) brightness(1.04)'},{name:'白皙',filter:'brightness(1.1) contrast(.96)'},{name:'初夏',filter:'hue-rotate(-8deg) saturate(1.12)'},{name:'告白',filter:'saturate(1.2) brightness(1.04)'}];
  const layouts=[{name:'单张',count:1},{name:'6张',count:6},{name:'8张',count:8}];
  const bg=computed(()=>bgColors[bgIndex.value].value);
  const activeFilter=computed(()=>makeupIndex.value>0?makeup[makeupIndex.value].filter:beauty[beautyIndex.value].filter);
  const widthPx=computed(()=>spec.value.widthPx||390), heightPx=computed(()=>spec.value.heightPx||567);
  const mmWidth=computed(()=>(spec.value.print||'33x48mm').split('x')[0]);
  const mmHeight=computed(()=>((spec.value.print||'33x48mm').split('x')[1]||'48mm').replace('mm',''));
  const frameStyle=computed(()=>{const ratio=widthPx.value/heightPx.value;return {aspectRatio:String(ratio),width:`min(58vw, ${Math.max(220,Math.round(430*ratio))}px)`};});
  onLoad(()=>{spec.value=uni.getStorageSync('zjz_make_spec')||{};const photo=uni.getStorageSync('zjz_make_photo')||{};if(photo.image)image.value=photo.image;if(photo.bg){const i=bgColors.findIndex(c=>c.value===photo.bg);if(i>=0)bgIndex.value=i;}});
  const back=()=>uni.navigateBack();
  function save(){uni.setStorageSync('zjz_make_photo',{image:image.value,bg:bg.value,beautify:beautyIndex.value>0,filter:activeFilter.value,layout:layouts[layoutIndex.value].name});uni.navigateTo({url:'/pages/zjz/make/save'});}
</script>

<style lang="scss" scoped>
  .page{height:100vh;height:100dvh;min-height:100vh;overflow:hidden;box-sizing:border-box;background:#eef1f7;display:flex;flex-direction:column;color:#171d30}
  .nav{flex:none;height:96rpx;padding:env(safe-area-inset-top) 28rpx 0;background:#5047e7;color:#fff;display:flex;align-items:center;justify-content:space-between;font-size:31rpx;font-weight:700}.nav-btn{width:68rpx;height:68rpx;display:flex;align-items:center;justify-content:center;font-size:38rpx}
  .stage{position:relative;flex:1;min-height:0;display:flex;align-items:center;justify-content:center;padding:58rpx 74rpx 68rpx;background:linear-gradient(45deg,#e9ecf3 25%,transparent 25%,transparent 75%,#e9ecf3 75%),linear-gradient(45deg,#e9ecf3 25%,#f7f8fb 25%,#f7f8fb 75%,#e9ecf3 75%);background-size:42rpx 42rpx;background-position:0 0,21rpx 21rpx;box-sizing:border-box}
  .stage-tip{position:absolute;top:18rpx;left:50%;transform:translateX(-50%);display:flex;align-items:center;gap:8rpx;padding:9rpx 16rpx;border-radius:999rpx;background:rgba(255,255,255,.88);color:#7a8293;font-size:19rpx;white-space:nowrap}
  .frame{position:relative;max-width:480rpx;max-height:calc(100% - 20rpx)}.photo-bg{width:100%;height:100%;overflow:hidden;border:3rpx solid #554bf0;box-shadow:0 18rpx 50rpx rgba(36,43,70,.18);background:#fff}.photo{width:100%;height:100%}
  .measure{position:absolute;z-index:3;color:#596174;font-size:20rpx;white-space:nowrap}.top{top:-36rpx;left:50%;transform:translateX(-50%)}.bottom{bottom:-38rpx;left:50%;transform:translateX(-50%)}.left{left:-60rpx;top:50%;transform:translateY(-50%) rotate(-90deg)}.right{right:-58rpx;top:50%;transform:translateY(-50%) rotate(90deg)}
  .corner{position:absolute;z-index:4;width:22rpx;height:22rpx;border:4rpx solid #554bf0;background:#fff;border-radius:50%}.tl{top:-12rpx;left:-12rpx}.tr{top:-12rpx;right:-12rpx}.bl{bottom:-12rpx;left:-12rpx}.br{bottom:-12rpx;right:-12rpx}
  .panel{flex:none;min-width:0;background:#fff;border-radius:34rpx 34rpx 0 0;box-shadow:0 -14rpx 40rpx rgba(31,38,64,.09);padding-bottom:calc(18rpx + env(safe-area-inset-bottom));overflow:hidden}
  .tabs{height:98rpx;display:grid;grid-template-columns:repeat(4,1fr);border-bottom:1rpx solid #edf0f5}.tab{position:relative;display:flex;align-items:center;justify-content:center;gap:10rpx;color:#7a8294;font-size:25rpx}.tab>text:first-child{font-size:31rpx}.tab.on{color:#4f46e5;font-weight:750}.tab.on:after{content:'';position:absolute;bottom:0;width:52rpx;height:5rpx;border-radius:5rpx;background:#4f46e5}
  .panel-body{height:164rpx;min-width:0;display:flex;align-items:center;overflow:hidden}.opt-row{width:100%;white-space:nowrap}.opt-list{display:inline-flex;align-items:center;gap:24rpx;padding:16rpx 30rpx 12rpx;box-sizing:border-box}
  .color-item,.tool-item{width:78rpx;flex:none;display:flex;flex-direction:column;align-items:center;gap:9rpx;color:#747d90;font-size:20rpx}.color-item.on,.tool-item.on{color:#4f46e5;font-weight:700}.bg-dot,.tool-icon{width:68rpx;height:68rpx;box-sizing:border-box;border:2rpx solid #e0e4eb;border-radius:50%;display:flex;align-items:center;justify-content:center;color:#fff;font-size:31rpx}.color-item.on .bg-dot{border:5rpx solid #4f46e5;box-shadow:0 0 0 5rpx #ecebff}.tool-icon{background:#f1f0ff;color:#554bf0;font-size:33rpx}.tool-item.on .tool-icon{background:#554bf0;color:#fff}
  .makeup-item{width:92rpx;flex:none;display:flex;flex-direction:column;align-items:center;gap:8rpx;color:#737b8d;font-size:20rpx}.makeup-item image{width:76rpx;height:76rpx;border-radius:20rpx;border:4rpx solid transparent}.makeup-item.on image{border-color:#554bf0}.makeup-item.on{color:#554bf0;font-weight:700}
  .layout-item{width:110rpx;flex:none;display:flex;flex-direction:column;align-items:center;gap:8rpx;color:#747d90;font-size:20rpx}.layout-grid{width:86rpx;height:76rpx;padding:8rpx;box-sizing:border-box;display:grid;gap:4rpx;border:3rpx solid transparent;border-radius:15rpx;background:#f0f2f7;overflow:hidden}.layout-grid.count-1{grid-template-columns:1fr;grid-template-rows:1fr}.layout-grid.count-6{grid-template-columns:repeat(3,1fr);grid-template-rows:repeat(2,1fr)}.layout-grid.count-8{grid-template-columns:repeat(4,1fr);grid-template-rows:repeat(2,1fr)}.layout-item.on .layout-grid{border-color:#554bf0;background:#eeedff}.layout-cell{min-width:0;min-height:0;background:#aab2c2;border-radius:3rpx}
  .save-btn{height:88rpx;margin:4rpx 28rpx 0;border-radius:26rpx;background:#5047e7;color:#fff;display:flex;align-items:center;justify-content:center;gap:10rpx;font-size:29rpx;font-weight:750;box-shadow:0 12rpx 26rpx rgba(80,71,231,.22)}
</style>
