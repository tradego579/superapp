<template>
  <div class="admin-page dashboard-page">
    <div class="admin-page-header"><div><span class="page-kicker">OVERVIEW</span><h2 class="admin-page-title">仪表盘</h2><p class="admin-page-subtitle">{{ subtitle }}</p></div><div class="date-chip"><icon-calendar />{{ today }}</div></div>
    <div class="stats-grid">
      <article v-for="item in stats" :key="item.label" class="stat-card" :style="{ '--accent': item.accent, '--accent-soft': item.soft }">
        <div class="stat-icon"><component :is="item.icon" /></div><div class="stat-copy"><div class="stat-title">{{ item.label }}</div><div class="stat-value">{{ item.value }}</div><div class="stat-tip"><span class="trend-dot" />{{ item.tip }}</div></div>
      </article>
    </div>
    <div class="dashboard-grid">
      <a-card class="panel-card alert-panel" :bordered="false"><template #title><span class="panel-title"><icon-notification />待办与告警</span></template><template #extra><a-tag color="red">{{ alerts.length }} 项待处理</a-tag></template>
        <a-empty v-if="!alerts.length" description="暂无告警" />
        <div v-else class="alert-list"><div v-for="(a,i) in alerts" :key="i" class="alert-item"><div class="alert-symbol"><icon-exclamation-circle-fill /></div><div><strong>{{ a.text }}</strong><span>{{ a.time }}</span></div><a-button type="text" size="small" @click="$router.push('/photo/tasks')">查看</a-button></div></div>
      </a-card>
      <a-card class="panel-card quick-panel" :bordered="false"><template #title><span class="panel-title"><icon-apps />快捷入口</span></template><template #extra><span class="panel-extra">常用管理功能</span></template>
        <div class="quick-grid"><button v-for="item in quickEntries" :key="item.name" class="quick-card" @click="$router.push(item.path)"><span class="quick-icon"><component :is="item.icon" /></span><span><strong>{{ item.name }}</strong><small>{{ item.desc }}</small></span><icon-right /></button></div>
      </a-card>
    </div>
  </div>
</template>

<script setup>
import { computed, markRaw, onMounted, ref } from 'vue'
import { IconCamera, IconUserGroup, IconThunderbolt, IconExclamationCircle, IconSettings, IconGift, IconFile, IconImage, IconHeart, IconMessage, IconEye, IconMoon } from '@arco-design/web-vue/es/icon'
import { photoDashboardApi, photoTaskApi } from '@/api/photo'
import { incenseApi, healthApi, spinApi, gibberishApi, zodiacApi } from '@/api/apps'
import { useAppStore } from '@/store/app'
import { onAppChange } from '@/composables/onAppChange'

const appStore = useAppStore()
const overview = ref({ userCount: 0, vipCount: 0, todayOrders: 0, todayRevenue: 0, todayTasks: 0, failedTasks: 0 })
const incense = ref({ wishCount: 0, sessionCount: 0, burningCount: 0, todayWishes: 0 })
const health = ref({ scanCount: 0, todayScans: 0, scanningCount: 0 })
const spin = ref({ wheelCount: 0, recordCount: 0, todayRecords: 0 })
const gibberish = ref({ categoryCount: 0, templateCount: 0, recordCount: 0, todayRecords: 0 })
const zodiac = ref({ signCount: 0, quizCount: 0, recordCount: 0, todayRecords: 0 })
const alerts = ref([])
const today = new Intl.DateTimeFormat('zh-CN', { year: 'numeric', month: 'long', day: 'numeric', weekday: 'short' }).format(new Date())
const subtitle = computed(() => appStore.currentApp?.tagline || '运营概览')

const stats = computed(() => {
  if (appStore.currentKind === 'incense') {
    return [
      { label: '祈愿总数', value: incense.value.wishCount, tip: '全部心愿', accent: '#4f46e5', soft: '#eeedff', icon: markRaw(IconFile) },
      { label: '今日祈愿', value: incense.value.todayWishes, tip: '当天新增', accent: '#3b82f6', soft: '#eaf3ff', icon: markRaw(IconUserGroup) },
      { label: '上香次数', value: incense.value.sessionCount, tip: '点燃会话', accent: '#10b981', soft: '#e9fbf4', icon: markRaw(IconThunderbolt) },
      { label: '燃烧中', value: incense.value.burningCount, tip: incense.value.burningCount ? '进行中' : '暂无', accent: '#ef4444', soft: '#fff0f0', icon: markRaw(IconExclamationCircle) },
    ]
  }
  if (appStore.currentKind === 'health') {
    return [
      { label: '检测总数', value: health.value.scanCount, tip: '全部扫脸评估', accent: '#0d9488', soft: '#e6fffa', icon: markRaw(IconHeart) },
      { label: '今日检测', value: health.value.todayScans, tip: '当天新增', accent: '#3b82f6', soft: '#eaf3ff', icon: markRaw(IconUserGroup) },
      { label: '进行中', value: health.value.scanningCount, tip: health.value.scanningCount ? '扫描中' : '暂无', accent: '#f59e0b', soft: '#fff7ed', icon: markRaw(IconThunderbolt) },
      { label: '指标项', value: 8, tip: '心率血压等', accent: '#4f46e5', soft: '#eeedff', icon: markRaw(IconFile) },
    ]
  }
  if (appStore.currentKind === 'spin') {
    return [
      { label: '转盘数', value: spin.value.wheelCount, tip: '内置+自定义', accent: '#f59e0b', soft: '#fff7ed', icon: markRaw(IconGift) },
      { label: '决定次数', value: spin.value.recordCount, tip: '全部结果', accent: '#4f46e5', soft: '#eeedff', icon: markRaw(IconFile) },
      { label: '今日决定', value: spin.value.todayRecords, tip: '当天新增', accent: '#3b82f6', soft: '#eaf3ff', icon: markRaw(IconUserGroup) },
      { label: '随机工具', value: 5, tip: '骰子硬币等', accent: '#10b981', soft: '#e9fbf4', icon: markRaw(IconThunderbolt) },
    ]
  }
  if (appStore.currentKind === 'gibberish') {
    return [
      { label: '分类数', value: gibberish.value.categoryCount, tip: '聊天/表情/长文', accent: '#ec4899', soft: '#fdf2f8', icon: markRaw(IconMessage) },
      { label: '模板数', value: gibberish.value.templateCount, tip: '可抽语录', accent: '#4f46e5', soft: '#eeedff', icon: markRaw(IconFile) },
      { label: '生成次数', value: gibberish.value.recordCount, tip: '全部结果', accent: '#3b82f6', soft: '#eaf3ff', icon: markRaw(IconUserGroup) },
      { label: '今日生成', value: gibberish.value.todayRecords, tip: '当天新增', accent: '#f59e0b', soft: '#fff7ed', icon: markRaw(IconThunderbolt) },
    ]
  }
  if (appStore.currentKind === 'zodiac') {
    return [
      { label: '星座数', value: zodiac.value.signCount, tip: '十二星座', accent: '#8b5cf6', soft: '#f5f3ff', icon: markRaw(IconMoon) },
      { label: '心理测试', value: zodiac.value.quizCount, tip: '可答题卷', accent: '#ec4899', soft: '#fdf2f8', icon: markRaw(IconMessage) },
      { label: '查询次数', value: zodiac.value.recordCount, tip: '配对/测试/解析', accent: '#3b82f6', soft: '#eaf3ff', icon: markRaw(IconUserGroup) },
      { label: '今日查询', value: zodiac.value.todayRecords, tip: '当天新增', accent: '#f59e0b', soft: '#fff7ed', icon: markRaw(IconThunderbolt) },
    ]
  }
  return [
  { label: '今日制作', value: overview.value.todayTasks, tip: '今日生成记录', accent: '#4f46e5', soft: '#eeedff', icon: markRaw(IconCamera) },
  { label: 'C 端用户', value: overview.value.userCount, tip: `会员 ${overview.value.vipCount} 人`, accent: '#3b82f6', soft: '#eaf3ff', icon: markRaw(IconUserGroup) },
  { label: '今日收入', value: `¥ ${Number(overview.value.todayRevenue || 0).toFixed(2)}`, tip: `${overview.value.todayOrders} 笔已支付`, accent: '#10b981', soft: '#e9fbf4', icon: markRaw(IconThunderbolt) },
  { label: '任务失败', value: overview.value.failedTasks, tip: overview.value.failedTasks ? '需要及时关注' : '运行正常', accent: '#ef4444', soft: '#fff0f0', icon: markRaw(IconExclamationCircle) },
]
})

const quickEntries = computed(() => {
  if (appStore.currentKind === 'incense') {
    return [
      { name: '祈愿记录', desc: '查看用户心愿', path: '/incense/wishes', icon: markRaw(IconFile) },
      { name: '香火品类', desc: '启用/关闭香烛', path: '/incense/types', icon: markRaw(IconSettings) },
      { name: '上香会话', desc: '燃烧进度', path: '/incense/sessions', icon: markRaw(IconCamera) },
      { name: 'H5 预览', desc: '手机框查看 C 端', path: '/preview', icon: markRaw(IconEye) },
    ]
  }
  if (appStore.currentKind === 'health') {
    return [
      { name: '检测记录', desc: '扫脸评估列表', path: '/health/scans', icon: markRaw(IconHeart) },
      { name: '指标项', desc: '启用/关闭指标', path: '/health/metrics', icon: markRaw(IconSettings) },
      { name: 'H5 预览', desc: '手机框查看 C 端', path: '/preview', icon: markRaw(IconEye) },
    ]
  }
  if (appStore.currentKind === 'spin') {
    return [
      { name: '转盘模板', desc: '启用/编辑转盘', path: '/spin/wheels', icon: markRaw(IconGift) },
      { name: '决定记录', desc: '转盘与工具结果', path: '/spin/records', icon: markRaw(IconFile) },
      { name: 'H5 预览', desc: '手机框查看 C 端', path: '/preview', icon: markRaw(IconEye) },
    ]
  }
  if (appStore.currentKind === 'gibberish') {
    return [
      { name: '文案分类', desc: '启用/关闭分类', path: '/gibberish/categories', icon: markRaw(IconMessage) },
      { name: '语录模板', desc: '增删改模板', path: '/gibberish/templates', icon: markRaw(IconSettings) },
      { name: '生成记录', desc: '用户生成结果', path: '/gibberish/records', icon: markRaw(IconFile) },
      { name: 'H5 预览', desc: '手机框查看 C 端', path: '/preview', icon: markRaw(IconEye) },
    ]
  }
  if (appStore.currentKind === 'zodiac') {
    return [
      { name: '十二星座', desc: '启用/关闭星座', path: '/zodiac/signs', icon: markRaw(IconMoon) },
      { name: '心理测试', desc: '启用/关闭题卷', path: '/zodiac/quizzes', icon: markRaw(IconSettings) },
      { name: '查询记录', desc: '配对与测试结果', path: '/zodiac/records', icon: markRaw(IconFile) },
      { name: 'H5 预览', desc: '手机框查看 C 端', path: '/preview', icon: markRaw(IconEye) },
    ]
  }
  return [
  { name: '规格管理', desc: '尺寸与背景规则', path: '/photo/spec/list', icon: markRaw(IconSettings) },
  { name: '会员套餐', desc: '价格与权益设置', path: '/photo/member/plans', icon: markRaw(IconGift) },
  { name: '会员订单', desc: '查看订单状态', path: '/photo/orders', icon: markRaw(IconFile) },
  { name: '制作任务', desc: '处理生成任务', path: '/photo/tasks', icon: markRaw(IconCamera) },
  { name: 'Banner', desc: '首页内容运营', path: '/photo/content/banners', icon: markRaw(IconImage) },
  { name: 'H5 预览', desc: '手机框查看 C 端', path: '/preview', icon: markRaw(IconEye) },
]
})

async function load() {
  alerts.value = []
  try {
    if (appStore.currentKind === 'incense') {
      incense.value = (await incenseApi.dashboard()) || incense.value
      return
    }
    if (appStore.currentKind === 'health') {
      health.value = (await healthApi.dashboard()) || health.value
      return
    }
    if (appStore.currentKind === 'spin') {
      spin.value = (await spinApi.dashboard()) || spin.value
      return
    }
    if (appStore.currentKind === 'gibberish') {
      gibberish.value = (await gibberishApi.dashboard()) || gibberish.value
      return
    }
    if (appStore.currentKind === 'zodiac') {
      zodiac.value = (await zodiacApi.dashboard()) || zodiac.value
      return
    }
    overview.value = (await photoDashboardApi.stats()) || overview.value
    const tasks = (await photoTaskApi.list()) || []
    alerts.value = tasks.filter((t) => t.status === 'failed').slice(0, 8).map((t) => ({
      time: t.createdAt,
      text: `任务 ${t.id} 失败：${t.failReason || '未知错误'}`,
    }))
  } catch (e) {
    console.warn('dashboard load failed', e)
  }
}
onMounted(load)
onAppChange(load)
</script>

<style scoped>
.page-kicker{display:block;margin-bottom:5px;color:#4f46e5;font-size:9px;font-weight:800;letter-spacing:1.8px}.date-chip{display:flex;align-items:center;gap:8px;padding:10px 14px;border:1px solid #e5e2ff;border-radius:11px;color:#635bc8;background:#f7f6ff;font-size:12px}.stats-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:16px}.stat-card{position:relative;min-width:0;padding:20px;display:flex;align-items:center;gap:16px;overflow:hidden;border:1px solid #e9ebf3;border-radius:17px;background:#fff;box-shadow:0 9px 28px rgba(39,46,82,.055);transition:transform .2s ease,box-shadow .2s ease}.stat-card:after{content:'';position:absolute;right:-32px;top:-38px;width:110px;height:110px;border-radius:50%;background:var(--accent-soft);opacity:.8}.stat-card:hover{transform:translateY(-3px);box-shadow:0 15px 38px rgba(79,70,229,.1)}.stat-icon{position:relative;z-index:1;width:50px;height:50px;flex:none;display:flex;align-items:center;justify-content:center;border-radius:15px;color:var(--accent);background:var(--accent-soft);font-size:24px}.stat-copy{min-width:0}.stat-title{color:#778197;font-size:12px}.stat-value{margin-top:5px;color:#182036;font-size:28px;line-height:1.1;font-weight:780;letter-spacing:-.5px}.stat-tip{margin-top:8px;display:flex;align-items:center;gap:6px;color:#9aa2b3;font-size:10px}.trend-dot{width:6px;height:6px;border-radius:50%;background:var(--accent)}
.dashboard-grid{margin-top:16px;display:grid;grid-template-columns:.9fr 1.1fr;gap:16px}.panel-card{min-height:300px}.panel-title{display:flex;align-items:center;gap:9px;color:#2e364d;font-weight:750}.panel-title svg{color:#4f46e5}.panel-extra{color:#a0a8b9;font-size:11px}.alert-list{display:flex;flex-direction:column;gap:11px}.alert-item{padding:14px;display:flex;align-items:center;gap:12px;border:1px solid #f3dddd;border-radius:13px;background:#fff8f8}.alert-symbol{width:36px;height:36px;flex:none;display:flex;align-items:center;justify-content:center;border-radius:11px;color:#ef4444;background:#ffe9e9;font-size:17px}.alert-item>div:nth-child(2){min-width:0;flex:1;display:flex;flex-direction:column}.alert-item strong{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:#4b3b43;font-size:12px}.alert-item span{margin-top:5px;color:#a68f98;font-size:10px}.quick-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:11px}.quick-card{min-width:0;padding:14px;display:flex;align-items:center;gap:12px;text-align:left;border:1px solid #ebeaf5;border-radius:13px;color:#737b90;background:#fafafe;cursor:pointer;transition:.2s}.quick-card:hover{border-color:#cfcaff;background:#f6f5ff;transform:translateY(-2px);box-shadow:0 10px 22px rgba(79,70,229,.08)}.quick-icon{width:39px;height:39px;flex:none;display:flex;align-items:center;justify-content:center;border-radius:12px;color:#4f46e5;background:#eeedff;font-size:18px}.quick-card>span:nth-child(2){min-width:0;flex:1;display:flex;flex-direction:column}.quick-card strong{color:#333b52;font-size:12px}.quick-card small{margin-top:4px;color:#9aa2b3;font-size:10px}
@media(max-width:1100px){.stats-grid{grid-template-columns:repeat(2,1fr)}}@media(max-width:780px){.stats-grid,.dashboard-grid{grid-template-columns:1fr}.quick-grid{grid-template-columns:1fr}.date-chip{display:none}}
</style>
