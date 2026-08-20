/** 设计稿静态数据（UI 还原用）— 对齐 h5-photo-app HomePage */

export const usageScenarios = [
  { id: 'resume', name: '求职简历', desc: '简历 · 入职', icon: '💼', bg: '#EEF0FF', color: '#5C6BC0' },
  { id: 'exam', name: '考试报名', desc: '考试 · 报名', icon: '📋', bg: '#E0F2F1', color: '#26A69A' },
  { id: 'passport', name: '护照签证', desc: '出国 · 签证', icon: '✈️', bg: '#FCE4EC', color: '#EC407A' },
  { id: 'student', name: '学生证件', desc: '学生证 · 校园卡', icon: '🎓', bg: '#FFF8E1', color: '#FFA000' },
  { id: 'idcard', name: '身份证件', desc: '身份证 · 驾驶证', icon: '🪪', bg: '#FBE9E7', color: '#FF7043' },
  { id: 'social', name: '社保医保', desc: '政务 · 社保', icon: '🛡️', bg: '#E8EAF6', color: '#5C6BC0' },
  { id: 'marriage', name: '婚姻登记', desc: '结婚证 · 情侣照', icon: '❤️', bg: '#FCE4EC', color: '#EC407A' },
  { id: 'vehicle', name: '车辆证件', desc: '行驶证 · 驾驶证', icon: '🚗', bg: '#E0F2F1', color: '#26A69A' },
];

export const commonSpecs = [
  {
    id: '1inch',
    code: '1-inch',
    name: '一寸',
    size: '25×35mm',
    px: '295×413px',
    colors: ['#FFFFFF', '#448AFF', '#E53935', '#78909C'],
  },
  {
    id: '2inch',
    code: '2-inch',
    name: '二寸',
    size: '35×49mm',
    px: '413×579px',
    colors: ['#FFFFFF', '#448AFF', '#E53935', '#78909C'],
  },
  {
    id: 'civil',
    code: 'civil',
    name: '公务员',
    size: '35×45mm',
    px: '413×531px',
    colors: ['#FFFFFF', '#448AFF', '#E53935'],
  },
  {
    id: 'teacher',
    code: 'teacher',
    name: '教资',
    size: '30×41mm',
    px: '360×480px',
    colors: ['#FFFFFF', '#448AFF', '#E53935'],
  },
];

export const commonSizes = [
  { code: '1-inch', name: '一寸照', print: '25mmX35mm', px: '295x413' },
  { code: '2-inch', name: '二寸照', print: '35mmX49mm', px: '413x626' },
];

export const categories = [
  { id: 'personal', name: '个人证件', icon: 'id' },
  { id: 'exam', name: '考试专区', icon: 'exam' },
  { id: 'visa', name: '签证专区', icon: 'visa' },
  { id: 'custom', name: '自定义规格', icon: 'custom' },
];

export const tools = [
  { id: 'recolor', name: '证件照换底色', path: '/pages/zjz/tools/recolor', icon: 'bg' },
  { id: 'compress', name: '修改文件kb大小', path: '/pages/zjz/tools/compress', icon: 'kb' },
  { id: 'resize', name: '修改文件px尺寸', path: '/pages/zjz/tools/resize', icon: 'px' },
];

export const specTabs = ['常用尺寸', '近期热门', '考试证照', '护照签证', '个人证件'];

export const specList = [
  { name: '小一寸', px: '260x378px', print: '22x32mm' },
  { name: '大二寸', px: '413x626px', print: '35x53mm' },
  { name: '大一寸', px: '390x567px', print: '33x48mm' },
  { name: '三寸', px: '650x992px', print: '55x84mm' },
  { name: '简历照（一寸）', px: '295x413px', print: '25x35mm' },
  { name: '简历照（二寸）', px: '402x567px', print: '34x48mm' },
  { name: '小二寸', px: '413x531px', print: '35x45mm' },
  { name: '一寸', px: '295x413px', print: '25x35mm' },
  { name: '五寸', px: '1051x1500px', print: '89x127mm' },
  { name: '二寸', px: '413x579px', print: '35x49mm' },
];

export const banks = [
  { id: 'icbc', name: '中国工商银行', color: '#C8161E' },
  { id: 'ccb', name: '中国建设银行', color: '#003B8F' },
  { id: 'abc', name: '中国农业银行', color: '#00866F' },
  { id: 'boc', name: '中国银行', color: '#C8161E' },
  { id: 'psbc', name: '中国邮政储蓄银行', color: '#007E3E' },
  { id: 'bcm', name: '交通银行', color: '#003B8F' },
  { id: 'citic', name: '中信银行', color: '#C8161E' },
  { id: 'cib', name: '兴业银行', color: '#003B8F' },
  { id: 'mybank', name: '网商银行', color: '#1677FF' },
  { id: 'pab', name: '平安银行', color: '#EA5404' },
  { id: 'cmbc', name: '中国民生银行', color: '#5B2C90' },
];

export const memberPlans = [
  {
    id: 'week',
    title: '周卡',
    name: '周卡',
    tip: '0.99元/天',
    perDay: '0.99元/天',
    price: '6.9',
    unit: '/周',
    features: ['10张/天', '5种背景色'],
    popular: false,
    badge: '',
  },
  {
    id: 'month',
    title: '月卡',
    name: '月卡',
    tip: '0.56元/天',
    perDay: '0.56元/天',
    price: '16.9',
    unit: '/月',
    features: ['无限制作', '全部背景色', '高清下载'],
    popular: true,
    badge: '最受欢迎',
  },
  {
    id: 'year',
    title: '年卡',
    name: '年卡',
    tip: '0.24元/天',
    perDay: '0.24元/天',
    price: '88',
    unit: '/年',
    features: ['无限制作', '全部背景色', '高清下载', '专属模板'],
    popular: false,
    badge: '',
  },
];

export const userMenus = [
  { key: 'service', title: '联系客服', icon: '🎧' },
  { key: 'report', title: '举报投诉', icon: '🚨' },
  { key: 'inbox', title: '站内信', icon: '✉️' },
  { key: 'sub', title: '订阅管理', icon: '💰', path: '/pages/zjz/member/subscription' },
  { key: 'user-agreement', title: '用户协议', icon: '📄', path: '/pages/zjz/content/agreement?type=user' },
  { key: 'privacy', title: '隐私政策', icon: '🛡️', path: '/pages/zjz/content/agreement?type=privacy' },
  { key: 'icp', title: '备案号', icon: '⭐', extra: '沪ICP备18047430号-34A' },
  { key: 'collect', title: '个人信息收集清单', icon: '📋', path: '/pages/zjz/content/agreement?type=collect' },
  { key: 'share', title: '第三方信息共享清单', icon: '🔗', path: '/pages/zjz/content/agreement?type=share' },
  { key: 'permission', title: '系统权限管理', icon: '⚙️' },
  { key: 'version', title: '当前版本', icon: 'ℹ️', extra: 'Vv2.4.0.303' },
];

// 去制作：进入规格详情页（拍照→编辑→保存，会员门槛在保存环节）
export function goMake(spec) {
  uni.setStorageSync('zjz_make_spec', spec || {});
  uni.navigateTo({ url: '/pages/zjz/spec/detail' });
}
