import $api from './api';
import $url from './url';
import $router from './router';
import $platform from './platform';
import $helper from './helper';
import zIndex from './config/zIndex.js';
import $store from './store';

const core = {
  $api,
  $store,
  $url,
  $router,
  $platform,
  $helper,
  $zIndex: zIndex,
};

// 通用初始化：读取 App 配置 + 加载当前平台 provider。
// 注意：原 sheep/index.js 里 ShoproDebug() 还会调 $api.app.pageSync(ROUTES)，
// ROUTES 是各 App 自己 vite.config.js 里 uniReadPagesV3Plugin 注入的全局变量，
// 跟具体 App 的页面路由强绑定，不属于通用能力，所以没有搬进来——
// 这部分逻辑留在各 App 自己的 sheep/index.js 里（见
// apps/photo-idphoto/client-uniapp/sheep/index.js）。
export async function initCore() {
  await $store('app').init();
  $platform.load();
}

export default core;
