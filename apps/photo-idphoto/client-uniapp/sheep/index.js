import core from '@superapp/uniapp-core';
import $api from '@/sheep/api';
import $store from '@superapp/uniapp-core/store';
import $platform from '@superapp/uniapp-core/platform';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import duration from 'dayjs/plugin/duration';
import 'dayjs/locale/zh-cn';

dayjs.locale('zh-cn');
dayjs.extend(relativeTime);
dayjs.extend(duration);

// $api 用 App 自己合并了业务接口之后的版本（见 sheep/api/index.js），
// 其余字段（$store/$url/$router/$platform/$helper/$zIndex）直接来自
// @superapp/uniapp-core，这个 App 目前没有再扩展。
const sheep = {
  ...core,
  $api,
};

// 加载Shopro底层依赖
export async function ShoproInit() {
  // 应用初始化
  await $store('app').init();

  // 平台初始化加载(各平台provider提供不同的加载流程)
  $platform.load();

  if (process.env.NODE_ENV === 'development') {
    ShoproDebug();
  }
}

// 开发模式
function ShoproDebug() {
  // 开发环境引入vconsole调试
  // #ifdef H5
  // import("vconsole").then(vconsole => {
  // 	new vconsole.default();
  // });
  // #endif

  // 同步前端页面到后端（ROUTES 由 vite.config.js 里的 uniReadPagesV3Plugin 注入，
  // 是这个 App 自己的构建产物，所以这段逻辑留在 App 侧，没有搬进 uniapp-core）
  $api.app.pageSync(ROUTES);
}

export default sheep;
