<template>
  <div class="layout-container">
    <div v-if="mobileNavOpen" class="mobile-backdrop" @click="mobileNavOpen=false" />
    <aside class="sidebar" :class="{ collapsed: appStore.sidebarCollapsed && !isMobile, 'mobile-open': mobileNavOpen }">
      <div class="logo"><img :src="brandLogo" alt="" class="brand-logo" /><div v-if="isMobile || !appStore.sidebarCollapsed" class="brand-copy"><span class="brand-name">{{ brandName }}</span><small>ADMIN CENTER</small></div><button v-if="isMobile" class="mobile-close" aria-label="关闭导航" @click="mobileNavOpen=false"><icon-close /></button></div>
      <a-menu class="brand-menu" :selected-keys="[route.path]" :collapsed="!isMobile && appStore.sidebarCollapsed" @menu-item-click="goMenu">
        <a-menu-item key="/dashboard"><template #icon><icon-dashboard /></template>仪表盘</a-menu-item>
        <a-menu-item key="/preview"><template #icon><icon-eye /></template>H5 预览</a-menu-item>
        <template v-if="appStore.currentKind === 'photo'">
        <a-sub-menu key="photo-biz"><template #icon><icon-camera /></template><template #title>证件照业务</template>
          <a-menu-item key="/photo/users">C端用户</a-menu-item><a-menu-item key="/photo/spec/categories">规格分类</a-menu-item><a-menu-item key="/photo/spec/list">规格管理</a-menu-item><a-menu-item key="/photo/cloth">换装素材</a-menu-item><a-menu-item key="/photo/tasks">制作任务</a-menu-item>
        </a-sub-menu>
        <a-sub-menu key="photo-member"><template #icon><icon-trophy /></template><template #title>会员与交易</template>
          <a-menu-item key="/photo/member/plans">会员套餐</a-menu-item><a-menu-item key="/photo/orders">会员订单</a-menu-item><a-menu-item key="/photo/subscriptions">订阅管理</a-menu-item>
        </a-sub-menu>
        <a-sub-menu key="photo-content"><template #icon><icon-file /></template><template #title>内容运营</template>
          <a-menu-item key="/photo/content/banners">Banner 管理</a-menu-item><a-menu-item key="/photo/content/reviews">用户评价</a-menu-item><a-menu-item key="/photo/content/agreements">协议文案</a-menu-item><a-menu-item key="/photo/content/inbox">站内信</a-menu-item>
        </a-sub-menu>
        </template>
        <template v-if="appStore.currentKind === 'incense'">
        <a-sub-menu key="incense-biz"><template #icon><icon-fire /></template><template #title>上柱香业务</template>
          <a-menu-item key="/incense/wishes">祈愿记录</a-menu-item>
          <a-menu-item key="/incense/types">香火品类</a-menu-item>
          <a-menu-item key="/incense/sessions">上香会话</a-menu-item>
          <a-menu-item key="/app/users">注册用户</a-menu-item>
        </a-sub-menu>
        </template>
        <template v-if="appStore.currentKind === 'health'">
        <a-sub-menu key="health-biz"><template #icon><icon-heart /></template><template #title>健康记录仪</template>
          <a-menu-item key="/health/scans">检测记录</a-menu-item>
          <a-menu-item key="/health/metrics">指标项</a-menu-item>
          <a-menu-item key="/app/users">注册用户</a-menu-item>
        </a-sub-menu>
        </template>
        <template v-if="appStore.currentKind === 'spin'">
        <a-sub-menu key="spin-biz"><template #icon><icon-gift /></template><template #title>大转盘小决定</template>
          <a-menu-item key="/spin/wheels">转盘模板</a-menu-item>
          <a-menu-item key="/spin/records">决定记录</a-menu-item>
          <a-menu-item key="/app/users">注册用户</a-menu-item>
        </a-sub-menu>
        </template>
        <template v-if="appStore.currentKind === 'gibberish'">
        <a-sub-menu key="gibberish-biz"><template #icon><icon-message /></template><template #title>胡言乱语生成器</template>
          <a-menu-item key="/gibberish/categories">文案分类</a-menu-item>
          <a-menu-item key="/gibberish/templates">语录模板</a-menu-item>
          <a-menu-item key="/gibberish/records">生成记录</a-menu-item>
          <a-menu-item key="/app/users">注册用户</a-menu-item>
        </a-sub-menu>
        </template>
        <template v-if="appStore.currentKind === 'zodiac'">
        <a-sub-menu key="zodiac-biz"><template #icon><icon-moon /></template><template #title>星座运势大全</template>
          <a-menu-item key="/zodiac/signs">十二星座</a-menu-item>
          <a-menu-item key="/zodiac/quizzes">心理测试</a-menu-item>
          <a-menu-item key="/zodiac/records">查询记录</a-menu-item>
          <a-menu-item key="/app/users">注册用户</a-menu-item>
        </a-sub-menu>
        </template>
        <a-sub-menu key="media"><template #icon><icon-live-broadcast /></template><template #title>媒体管理</template>
          <a-menu-item key="/media/companies">媒体录入</a-menu-item>
          <a-menu-item key="/media/templates">媒体模版</a-menu-item>
          <a-menu-item key="/media/links">媒体统计</a-menu-item>
        </a-sub-menu>
        <a-sub-menu key="payment"><template #icon><PaymentMenuIcon /></template><template #title>支付管理</template>
          <a-menu-item key="/payment/channels">渠道配置</a-menu-item><a-menu-item key="/payment/alipay">支付宝配置</a-menu-item><a-menu-item key="/payment/baofu">宝付配置</a-menu-item><a-menu-item key="/payment/transactions">交易流水</a-menu-item><a-menu-item key="/payment/refunds">退款管理</a-menu-item><a-menu-item key="/payment/settlements">结算管理</a-menu-item><a-menu-item key="/payment/invoices">发票管理</a-menu-item><a-menu-item key="/payment/reconciliations">对账管理</a-menu-item>
        </a-sub-menu>
        <a-sub-menu key="system"><template #icon><icon-settings /></template><template #title>系统管理</template>
          <a-menu-item key="/system/users">管理员</a-menu-item><a-menu-item key="/system/roles">角色管理</a-menu-item><a-menu-item key="/system/menus">菜单管理</a-menu-item><a-menu-item key="/system/permissions">权限管理</a-menu-item><a-menu-item key="/system/apps">应用管理</a-menu-item>
        </a-sub-menu>
      </a-menu>
      <div v-if="isMobile || !appStore.sidebarCollapsed" class="sidebar-foot"><icon-safe /><div><strong>系统运行正常</strong><span>所有服务均可用</span></div></div>
    </aside>
    <section class="workspace">
      <header class="header">
        <div class="header-left"><button class="collapse-btn" aria-label="打开导航" @click="toggleNavigation"><icon-menu-fold v-if="!isMobile && !appStore.sidebarCollapsed" /><icon-menu-unfold v-else /></button><div class="title-stack"><span class="page-title">{{ route.meta?.title || '管理后台' }}</span><small>{{ brandName }}运营管理中心</small></div></div>
        <div class="header-right">
          <a-select
            v-if="appStore.appList.length"
            class="app-switcher"
            :model-value="appStore.currentAppId"
            size="small"
            @change="onAppChange"
          >
            <a-option v-for="a in appStore.appList" :key="a.id" :value="a.id">{{ a.name }}</a-option>
          </a-select>
          <button class="header-icon" :disabled="!appStore.currentApp?.h5Url" title="预览 H5" @click="appStore.openH5Preview()">
            <icon-eye />
          </button>
          <button class="header-icon"><icon-notification /></button><a-dropdown trigger="click" @select="handleCommand"><button class="user-info"><span class="avatar">管</span><span class="user-name">{{ userStore.userInfo?.nickname || userStore.userInfo?.username }}</span><icon-down /></button><template #content><a-doption value="logout"><icon-export /> 退出登录</a-doption></template></a-dropdown></div>
      </header>
      <main class="main-content"><router-view /></main>
    </section>
    <H5Preview />
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { useAppStore } from '@/store/app'
import { useUserStore } from '@/store/user'
import PaymentMenuIcon from '@/components/PaymentMenuIcon.vue'
import H5Preview from '@/components/H5Preview.vue'
import brandLogo from '@/assets/brand-logo-transparent.svg'
import { appsApi } from '@/api/apps'
const route=useRoute(),router=useRouter(),appStore=useAppStore(),userStore=useUserStore()
const brandName = computed(() => appStore.currentApp?.name || 'superApp')
const isMobile=ref(false),mobileNavOpen=ref(false)
const syncViewport=()=>{isMobile.value=window.innerWidth<=760;if(!isMobile.value)mobileNavOpen.value=false}
onMounted(async ()=>{
  syncViewport();window.addEventListener('resize',syncViewport)
  try {
    const data = await appsApi.list()
    appStore.setAppList(data?.list || [])
  } catch (e) {
    console.warn('load apps failed', e)
  }
})
onBeforeUnmount(()=>window.removeEventListener('resize',syncViewport))
const toggleNavigation=()=>{if(isMobile.value)mobileNavOpen.value=!mobileNavOpen.value;else appStore.toggleSidebar()}
const goMenu=(key)=>{if(typeof key==='string'&&key.startsWith('/')){router.push(key);mobileNavOpen.value=false}}
function onAppChange(id) {
  appStore.setCurrentApp(id)
  const kind = appStore.currentKind
  const onPhoto = route.path.startsWith('/photo')
  const onIncense = route.path.startsWith('/incense')
  const onHealth = route.path.startsWith('/health')
  const onSpin = route.path.startsWith('/spin')
  const onGibberish = route.path.startsWith('/gibberish')
  const onZodiac = route.path.startsWith('/zodiac')
  const onOtherBiz = onPhoto || onIncense || onHealth || onSpin || onGibberish || onZodiac
  if (kind === 'incense' && onOtherBiz && !onIncense) router.push('/incense/wishes')
  else if (kind === 'health' && onOtherBiz && !onHealth) router.push('/health/scans')
  else if (kind === 'spin' && onOtherBiz && !onSpin) router.push('/spin/wheels')
  else if (kind === 'gibberish' && onOtherBiz && !onGibberish) router.push('/gibberish/categories')
  else if (kind === 'zodiac' && onOtherBiz && !onZodiac) router.push('/zodiac/signs')
  else if (kind === 'photo' && (onIncense || onHealth || onSpin || onGibberish || onZodiac)) router.push('/dashboard')
}
const handleCommand=async(command)=>{if(command==='logout'){await userStore.logout();Message.success('已退出登录');router.push('/login')}}
</script>

<style scoped>
.layout-container{height:100vh;height:100dvh;display:flex;overflow:hidden;background:#f5f6fb}.sidebar{width:230px;flex:none;display:flex;flex-direction:column;overflow:hidden;color:#fff;background:linear-gradient(180deg,#332d99 0%,#4f46e5 48%,#3730a3 100%);box-shadow:12px 0 38px rgba(55,48,163,.16);transition:width .25s ease,transform .28s cubic-bezier(.2,.8,.2,1);z-index:20}.sidebar.collapsed{width:64px}.logo{height:78px;flex:none;display:flex;align-items:center;gap:11px;padding:0 17px;border-bottom:1px solid rgba(255,255,255,.11);white-space:nowrap}.brand-logo{width:34px;height:34px;flex:none;filter:brightness(0) invert(1)}.brand-copy{display:flex;flex-direction:column}.brand-name{font-size:16px;font-weight:750;letter-spacing:.5px}.brand-copy small{margin-top:2px;color:rgba(255,255,255,.58);font-size:8px;letter-spacing:1.7px}.mobile-close{display:none;margin-left:auto;width:36px;height:36px;border:0;border-radius:10px;color:#fff;background:rgba(255,255,255,.1);font-size:19px}.mobile-backdrop{position:fixed;inset:0;z-index:19;background:rgba(15,18,40,.46);backdrop-filter:blur(3px);animation:fade-in .2s ease}
.brand-menu{flex:1;overflow-y:auto;padding:12px 10px;background:transparent}:deep(.arco-menu-inner){padding:0}:deep(.arco-menu-item),:deep(.arco-menu-inline-header){height:46px;margin:4px 0;border-radius:12px;color:rgba(255,255,255,.7);background:transparent}:deep(.arco-menu-item:hover),:deep(.arco-menu-inline-header:hover){color:#fff;background:rgba(255,255,255,.1)}:deep(.arco-menu-selected){color:#4338ca!important;background:#fff!important;box-shadow:0 8px 22px rgba(29,24,100,.2);font-weight:700}:deep(.arco-menu-icon){font-size:18px}.sidebar-foot{margin:12px;padding:13px;display:flex;align-items:center;gap:10px;border:1px solid rgba(255,255,255,.12);border-radius:13px;background:rgba(255,255,255,.08)}.sidebar-foot>svg{font-size:21px;color:#7ff0bd}.sidebar-foot div{display:flex;flex-direction:column}.sidebar-foot strong{font-size:11px}.sidebar-foot span{margin-top:3px;color:rgba(255,255,255,.55);font-size:9px}
/* 折叠态：只保留上下间距，左右 padding 必须为 0（40px 图标 + 左右 12px 会超出 64px 侧栏被裁切） */
.sidebar.collapsed .logo{padding:0;justify-content:center}
.sidebar.collapsed .brand-menu{padding:12px 0;overflow-x:hidden;overflow-y:auto}
.sidebar.collapsed :deep(.arco-menu-inner){overflow:visible!important;padding:0!important}
.sidebar.collapsed :deep(.arco-menu-item),.sidebar.collapsed :deep(.arco-menu-inline-header),.sidebar.collapsed :deep(.arco-menu-pop-header){width:40px!important;height:40px!important;margin:4px auto!important;padding:0!important;display:flex;align-items:center;justify-content:center;border-radius:12px!important;color:#fff!important;background:transparent!important;box-shadow:none!important}.sidebar.collapsed :deep(.arco-menu-icon){width:20px!important;height:20px!important;margin:0!important;display:flex;align-items:center;justify-content:center;color:#fff!important;font-size:19px;opacity:1}.sidebar.collapsed :deep(.arco-menu-title),.sidebar.collapsed :deep(.arco-icon-down){display:none!important}.sidebar.collapsed :deep(.arco-menu-item:hover),.sidebar.collapsed :deep(.arco-menu-inline-header:hover),.sidebar.collapsed :deep(.arco-menu-pop-header:hover){color:#fff!important;background:rgba(255,255,255,.12)!important}.sidebar.collapsed :deep(.arco-menu-item.arco-menu-selected){color:#4338ca!important;background:#fff!important;box-shadow:0 7px 18px rgba(27,22,102,.22)!important}.sidebar.collapsed :deep(.arco-menu-item.arco-menu-selected .arco-menu-icon){color:#165dff!important;opacity:1}.sidebar.collapsed :deep(.arco-menu-pop-header.arco-menu-selected){color:#7dd3fc!important;background:transparent!important}.sidebar.collapsed :deep(.arco-menu-pop-header.arco-menu-selected .arco-menu-icon){color:#7dd3fc!important}
.sidebar.collapsed .sidebar-foot{margin:12px 8px;justify-content:center;padding:10px}
.workspace{min-width:0;flex:1;display:flex;flex-direction:column}.header{height:70px;flex:none;padding:0 24px;display:flex;align-items:center;justify-content:space-between;background:rgba(255,255,255,.92);backdrop-filter:blur(16px);border-bottom:1px solid #eceef5}.header-left,.header-right{display:flex;align-items:center}.app-switcher{width:180px;margin-right:12px}.collapse-btn,.header-icon,.user-info{border:0;cursor:pointer}.collapse-btn,.header-icon{width:36px;height:36px;display:flex;align-items:center;justify-content:center;border-radius:10px;color:#4f46e5;background:#eeedff;font-size:18px}.collapse-btn{margin-right:13px}.header-icon{margin-right:10px;color:#737d94;background:#f4f5f9}.header-icon:disabled{opacity:.4;cursor:not-allowed}.title-stack{display:flex;flex-direction:column;gap:2px}.page-title{color:#252c41;font-size:15px;font-weight:700}.title-stack small{color:#a0a7b8;font-size:10px}.user-info{display:flex;align-items:center;gap:9px;padding:4px 8px 4px 4px;color:#465068;background:transparent;font-weight:600}.avatar{width:34px;height:34px;display:inline-flex;align-items:center;justify-content:center;border-radius:11px;color:#fff;background:linear-gradient(135deg,#7169ec,#4f46e5);box-shadow:0 7px 15px rgba(79,70,229,.22)}.main-content{min-height:0;flex:1;padding:24px;overflow-y:auto;background:#f5f6fb}
@keyframes fade-in{from{opacity:0}to{opacity:1}}
@media(max-width:760px){.sidebar{position:fixed;inset:0 auto 0 0;width:min(82vw,290px);padding-top:env(safe-area-inset-top);transform:translateX(-100%);box-shadow:18px 0 54px rgba(26,21,95,.3)}.sidebar.mobile-open{transform:translateX(0)}.sidebar.collapsed{width:min(82vw,290px)}.mobile-close{display:flex;align-items:center;justify-content:center}.header{height:62px;padding:env(safe-area-inset-top) 12px 0}.title-stack small,.user-name,.header-icon{display:none}.collapse-btn{margin-right:10px}.user-info{padding-right:2px}.avatar{width:32px;height:32px}.main-content{padding:12px;padding-bottom:calc(12px + env(safe-area-inset-bottom));-webkit-overflow-scrolling:touch}.logo{height:70px}.brand-menu{padding-bottom:calc(16px + env(safe-area-inset-bottom))}}
</style>
