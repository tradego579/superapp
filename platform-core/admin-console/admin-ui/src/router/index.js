import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '@/store/user'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { public: true },
  },
  {
    path: '/',
    name: 'Layout',
    component: () => import('@/views/layout/index.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '仪表盘' },
      },
      {
        path: 'preview',
        name: 'H5Preview',
        component: () => import('@/views/preview/index.vue'),
        meta: { title: 'H5 预览' },
      },
      // —— 证件照业务 ——
      {
        path: 'photo/users',
        name: 'PhotoUsers',
        component: () => import('@/views/photo/user/list.vue'),
        meta: { title: 'C端用户' },
      },
      {
        path: 'photo/spec/categories',
        name: 'PhotoSpecCategories',
        component: () => import('@/views/photo/spec/category.vue'),
        meta: { title: '规格分类' },
      },
      {
        path: 'photo/spec/list',
        name: 'PhotoSpecList',
        component: () => import('@/views/photo/spec/list.vue'),
        meta: { title: '规格管理' },
      },
      {
        path: 'photo/cloth',
        name: 'PhotoCloth',
        component: () => import('@/views/photo/cloth/list.vue'),
        meta: { title: '换装素材' },
      },
      {
        path: 'photo/tasks',
        name: 'PhotoTasks',
        component: () => import('@/views/photo/task/list.vue'),
        meta: { title: '制作任务' },
      },
      // —— 会员与交易 ——
      {
        path: 'photo/member/plans',
        name: 'PhotoMemberPlans',
        component: () => import('@/views/photo/member/plan.vue'),
        meta: { title: '会员套餐' },
      },
      {
        path: 'photo/orders',
        name: 'PhotoOrders',
        component: () => import('@/views/photo/order/list.vue'),
        meta: { title: '会员订单' },
      },
      {
        path: 'photo/subscriptions',
        name: 'PhotoSubscriptions',
        component: () => import('@/views/photo/order/subscription.vue'),
        meta: { title: '订阅管理' },
      },
      // —— 内容运营 ——
      {
        path: 'photo/content/banners',
        name: 'PhotoBanners',
        component: () => import('@/views/photo/content/banner.vue'),
        meta: { title: 'Banner管理' },
      },
      {
        path: 'photo/content/reviews',
        name: 'PhotoReviews',
        component: () => import('@/views/photo/content/review.vue'),
        meta: { title: '用户评价' },
      },
      {
        path: 'photo/content/agreements',
        name: 'PhotoAgreements',
        component: () => import('@/views/photo/content/agreement.vue'),
        meta: { title: '协议文案' },
      },
      {
        path: 'photo/content/inbox',
        name: 'PhotoInbox',
        component: () => import('@/views/photo/content/inbox.vue'),
        meta: { title: '站内信' },
      },
      // —— 通用：当前 App 注册用户 ——
      {
        path: 'app/users',
        name: 'AppUsers',
        component: () => import('@/views/common/users.vue'),
        meta: { title: '注册用户' },
      },
      {
        path: 'incense/wishes',
        name: 'IncenseWishes',
        component: () => import('@/views/incense/wish.vue'),
        meta: { title: '祈愿记录' },
      },
      {
        path: 'incense/types',
        name: 'IncenseTypes',
        component: () => import('@/views/incense/types.vue'),
        meta: { title: '香火品类' },
      },
      {
        path: 'incense/sessions',
        name: 'IncenseSessions',
        component: () => import('@/views/incense/session.vue'),
        meta: { title: '上香会话' },
      },
      {
        path: 'health/scans',
        name: 'HealthScans',
        component: () => import('@/views/health/scan.vue'),
        meta: { title: '检测记录' },
      },
      {
        path: 'health/metrics',
        name: 'HealthMetrics',
        component: () => import('@/views/health/metrics.vue'),
        meta: { title: '指标项' },
      },
      {
        path: 'spin/wheels',
        name: 'SpinWheels',
        component: () => import('@/views/spin/wheel.vue'),
        meta: { title: '转盘模板' },
      },
      {
        path: 'spin/records',
        name: 'SpinRecords',
        component: () => import('@/views/spin/record.vue'),
        meta: { title: '决定记录' },
      },
      {
        path: 'gibberish/categories',
        name: 'GibberishCategories',
        component: () => import('@/views/gibberish/category.vue'),
        meta: { title: '文案分类' },
      },
      {
        path: 'gibberish/templates',
        name: 'GibberishTemplates',
        component: () => import('@/views/gibberish/template.vue'),
        meta: { title: '语录模板' },
      },
      {
        path: 'gibberish/records',
        name: 'GibberishRecords',
        component: () => import('@/views/gibberish/record.vue'),
        meta: { title: '生成记录' },
      },
      {
        path: 'zodiac/signs',
        name: 'ZodiacSigns',
        component: () => import('@/views/zodiac/sign.vue'),
        meta: { title: '十二星座' },
      },
      {
        path: 'zodiac/quizzes',
        name: 'ZodiacQuizzes',
        component: () => import('@/views/zodiac/quiz.vue'),
        meta: { title: '心理测试' },
      },
      {
        path: 'zodiac/records',
        name: 'ZodiacRecords',
        component: () => import('@/views/zodiac/record.vue'),
        meta: { title: '查询记录' },
      },
      // —— 系统 ——
      {
        path: 'system/users',
        name: 'UserManagement',
        component: () => import('@/views/system/user.vue'),
        meta: { title: '管理员' },
      },
      {
        path: 'system/roles',
        name: 'RoleManagement',
        component: () => import('@/views/system/role.vue'),
        meta: { title: '角色管理' },
      },
      {
        path: 'system/menus',
        name: 'MenuManagement',
        component: () => import('@/views/system/menu.vue'),
        meta: { title: '菜单管理' },
      },
      {
        path: 'system/permissions',
        name: 'PermissionManagement',
        component: () => import('@/views/system/permission.vue'),
        meta: { title: '权限管理' },
      },
      {
        path: 'system/apps',
        name: 'AppManagement',
        component: () => import('@/views/system/app.vue'),
        meta: { title: '应用管理' },
      },
      {
        path: 'media/companies',
        name: 'MediaCompanies',
        component: () => import('@/views/media/companies.vue'),
        meta: { title: '媒体录入' },
      },
      {
        path: 'media/templates',
        name: 'MediaTemplates',
        component: () => import('@/views/media/templates.vue'),
        meta: { title: '媒体模版' },
      },
      {
        path: 'media/links',
        name: 'MediaLinks',
        component: () => import('@/views/media/links.vue'),
        meta: { title: '媒体统计' },
      },
      // —— 支付 ——
      {
        path: 'payment/channels',
        name: 'PaymentChannel',
        component: () => import('@/views/payment/channel.vue'),
        meta: { title: '渠道配置' },
      },
      {
        path: 'payment/baofu',
        name: 'PaymentBaofu',
        component: () => import('@/views/payment/baofu.vue'),
        meta: { title: '宝付配置' },
      },
      {
        path: 'payment/alipay',
        name: 'PaymentAlipay',
        component: () => import('@/views/payment/alipay.vue'),
        meta: { title: '支付宝配置' },
      },
      {
        path: 'payment/transactions',
        name: 'PaymentTransaction',
        component: () => import('@/views/payment/transaction.vue'),
        meta: { title: '交易流水' },
      },
      {
        path: 'payment/refunds',
        name: 'PaymentRefund',
        component: () => import('@/views/payment/refund.vue'),
        meta: { title: '退款管理' },
      },
      {
        path: 'payment/settlements',
        name: 'PaymentSettlement',
        component: () => import('@/views/payment/settlement.vue'),
        meta: { title: '结算管理' },
      },
      {
        path: 'payment/invoices',
        name: 'PaymentInvoice',
        component: () => import('@/views/payment/invoice.vue'),
        meta: { title: '发票管理' },
      },
      {
        path: 'payment/reconciliations',
        name: 'PaymentReconciliation',
        component: () => import('@/views/payment/reconciliation.vue'),
        meta: { title: '对账管理' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/404.vue'),
  },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

router.beforeEach(async (to, from, next) => {
  const userStore = useUserStore()

  if (to.meta?.public) {
    next()
    return
  }

  if (!userStore.isLoggedIn) {
    next('/login')
    return
  }

  if (!userStore.userInfo) {
    try {
      await userStore.fetchProfile()
    } catch {
      userStore.clearUser()
      next('/login')
      return
    }
  }

  next()
})

export default router
