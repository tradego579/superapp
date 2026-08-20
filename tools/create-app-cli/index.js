#!/usr/bin/env node
'use strict';

/**
 * create-app-cli
 *
 * 这次做 auth-center / payment-center / storage-center 三个服务时，发现每次都在
 * 手写同一套 go-zero 骨架（go.mod + config.go + servicecontext.go + routes.go +
 * main.go + etc/*.yaml），还要记得去改 go.work、写 app.yaml、挑一个没被占用的端口。
 * 这些是"手动、重复、容易出错"的步骤（P4 的原话），这个脚本把它们收进一条命令里。
 *
 * 用法：
 *   node tools/create-app-cli/index.js <app-id> [选项]
 *
 * 选项：
 *   --name "显示名"       app.yaml 里的 name，默认等于 app-id
 *   --port <number>       api 服务监听端口，默认自动找一个没被占用的（从 9006 起）
 *   --skip-client         不生成 client-uniapp 骨架，只生成 api + app.yaml
 *   --root <path>         仓库根目录，默认是这个脚本所在位置往上两级
 *                          （tools/create-app-cli -> 仓库根）。测试/干跑时可以指到别的目录。
 *   --dry-run             只打印会生成哪些文件，不实际写盘
 *
 * 例子：
 *   node tools/create-app-cli/index.js membership-card --name "会员卡 App" --port 9006
 */

const fs = require('fs');
const path = require('path');

function parseArgs(argv) {
  const args = { _: [] };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === '--skip-client' || a === '--dry-run') {
      args[a.slice(2)] = true;
    } else if (a.startsWith('--')) {
      const key = a.slice(2);
      args[key] = argv[i + 1];
      i++;
    } else {
      args._.push(a);
    }
  }
  return args;
}

function fail(msg) {
  console.error('错误：' + msg);
  process.exit(1);
}

function isValidAppId(id) {
  // 小写字母/数字/短横线，跟现有 apps/photo-idphoto 的命名风格一致，
  // 同时也要能直接拼进 Go module path（github.com/lumen/superapp-<id>）。
  return /^[a-z][a-z0-9-]*[a-z0-9]$/.test(id);
}

function mkdirp(p) {
  fs.mkdirSync(p, { recursive: true });
}

function writeFile(filePath, content, opts) {
  const { dryRun, created } = opts;
  created.push(filePath);
  if (dryRun) return;
  mkdirp(path.dirname(filePath));
  if (fs.existsSync(filePath)) {
    throw new Error('目标文件已存在，不覆盖：' + filePath);
  }
  fs.writeFileSync(filePath, content, 'utf8');
}

function findFreePort(root, startPort) {
  // 扫一遍 apps/*/app.yaml 和 platform-core/*/etc/*.yaml 里已经占用的端口，
  // 避免生成一个和现有服务冲突的配置（本地同时跑多个服务时会直接报端口占用）。
  const used = new Set();
  const scanDirs = [path.join(root, 'apps'), path.join(root, 'platform-core')];
  for (const dir of scanDirs) {
    if (!fs.existsSync(dir)) continue;
    for (const entry of walkYaml(dir)) {
      const m = entry.match(/^\s*Port:\s*(\d+)/m) || entry.match(/api_port:\s*(\d+)/);
      if (m) used.add(Number(m[1]));
    }
  }
  let port = startPort;
  while (used.has(port)) port++;
  return port;
}

function* walkYaml(dir) {
  let entries;
  try {
    entries = fs.readdirSync(dir, { withFileTypes: true });
  } catch (e) {
    return;
  }
  for (const e of entries) {
    const full = path.join(dir, e.name);
    if (e.isDirectory()) {
      if (e.name === 'node_modules' || e.name === 'dist' || e.name === 'unpackage') continue;
      yield* walkYaml(full);
    } else if (e.name.endsWith('.yaml') || e.name.endsWith('.yml')) {
      yield fs.readFileSync(full, 'utf8');
    }
  }
}

// ---------- 模板 ----------

function tmplAppYaml({ appId, displayName, apiPort }) {
  return `# App 注册信息：由 tools/create-app-cli 生成，字段含义/写法照抄
# apps/photo-idphoto/app.yaml——这份配置目前是文档性质（auth-center 真正建成、
# 有管理台之前，先手工登记在这里当唯一事实来源）。

app_id: ${appId}
name: ${displayName}
description: TODO 一句话描述这个 App 是做什么的

client:
  type: uniapp
  path: apps/${appId}/client-uniapp
  targets: [h5, mp-weixin, app]

api:
  path: apps/${appId}/api
  framework: go-zero
  module: github.com/lumen/superapp-${appId}

depends_on:
  - auth-center      # 登录鉴权：见 platform-core/auth-center/README.md，目前只支持单 App，
                      # 接入前先读那份 README「现状与范围」
  - ai-engine         # 抠图/证件照生成/人脸检测等 AI 能力，见 platform-core/ai-engine
  - payment-center    # 支付，见 platform-core/payment-center/README.md（涉及真实资金，务必先读）
  - storage-center    # 对象存储，见 platform-core/storage-center/README.md
  - admin-console     # 后台管理

deploy:
  # 默认和其他 App 共用服务器；流量起来之后再考虑 dedicated（独立部署），
  # 参照 docs/架构设计.md 第四节第 8 点
  topology: shared   # shared | dedicated
  domain: TODO.example.com
  api_port: ${apiPort}
`;
}

function tmplGoMod({ appId, goModule }) {
  return `module ${goModule}

go 1.25

require (
	github.com/lumen/superapp-shared-go v0.0.0
	github.com/zeromicro/go-zero v1.7.3
)

// 本地开发阶段：shared-go-libs 还没发布到私有 registry，先用相对路径 replace。
// 写法照抄 auth-center/payment-center/storage-center 的同一条 replace——
// apps/${appId}/api 到 shared-libs/go 是 3 层 (api -> ${appId} -> apps -> 仓库根)。
replace github.com/lumen/superapp-shared-go => ../../../shared-libs/go

// 如果这个 App 要连数据库，取消下面注释（照抄 photo-idphoto/api 的写法）：
// require (
// 	gorm.io/driver/postgres v1.5.9
// 	gorm.io/gorm v1.25.12
// )
`;
}

function tmplConfig() {
  return `package config

import "github.com/zeromicro/go-zero/rest"

// Config 这是最小骨架：只有 go-zero 自带的 RestConf（Host/Port/Name 等）。
// 要连数据库、要读哪些第三方服务的地址，照着
// apps/photo-idphoto/api/internal/config/config.go 或
// platform-core/auth-center/internal/config/config.go 的样子往这里加字段。
type Config struct {
	rest.RestConf
}
`;
}

function tmplServiceContext({ goModule }) {
  return `package svc

import "${goModule}/internal/config"

// ServiceContext 这是最小骨架：还没接数据库/其它服务。要接的话照着
// platform-core/auth-center/internal/svc/servicecontext.go 的样子加字段
// （比如 DB *gorm.DB、JWT *auth.JWTConfig，auth.JWTConfig 来自
// github.com/lumen/superapp-shared-go/pkg-auth，用法见 pkg-auth 的注释）。
type ServiceContext struct {
	Config config.Config
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
	}
}
`;
}

function tmplRoutes({ appId, goModule }) {
  return `package handler

import (
	"encoding/json"
	"net/http"

	"${goModule}/internal/svc"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"

	"github.com/zeromicro/go-zero/rest"
)

// RegisterRoutes 只有一个 /health 占位路由。风格照抄
// apps/photo-idphoto/api 和 platform-core/{auth,payment,storage}-center 已经在用的
// hand-written closure + rest.Route 写法（这个仓库的 go-zero 服务都是这个模式，
// 不是 goctl 生成的 logic/types 分层），继续往这个文件里加 rest.Route 就行。
func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: healthHandler()},
	})
}

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		write(w, http.StatusOK, commontypes.Success(map[string]string{"service": "${appId}"}))
	}
}

func write(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
`;
}

function tmplMain({ appId, goModule }) {
  return `package main

import (
	"flag"
	"fmt"

	"${goModule}/internal/config"
	"${goModule}/internal/handler"
	"${goModule}/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/${appId}.yaml", "config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	svcCtx := svc.NewServiceContext(c)

	handler.RegisterRoutes(server, svcCtx)

	fmt.Printf("Starting ${appId} at %s:%d ...\\n", c.Host, c.Port)
	server.Start()
}
`;
}

function tmplEtcYaml({ appId, apiPort }) {
  return `Name: ${appId}
Host: 0.0.0.0
Port: ${apiPort}
`;
}

function tmplClientPackageJson({ appId, displayName }) {
  return JSON.stringify(
    {
      id: appId,
      name: appId,
      displayName: displayName,
      version: '0.1.0',
      private: true,
      scripts: {
        'dev:h5': 'UNI_INPUT_DIR="$PWD" uni',
        'build:h5': 'UNI_INPUT_DIR="$PWD" uni build',
        'dev:mp-weixin': 'UNI_INPUT_DIR="$PWD" uni -p mp-weixin',
        'build:mp-weixin': 'UNI_INPUT_DIR="$PWD" uni build -p mp-weixin',
      },
      dependencies: {
        '@superapp/uniapp-core': 'file:../../../shared-libs/frontend/uniapp-core',
        '@dcloudio/uni-app': '3.0.0-5010520260709002',
        '@dcloudio/uni-components': '3.0.0-5010520260709002',
        '@dcloudio/uni-h5': '3.0.0-5010520260709002',
        '@dcloudio/uni-mp-weixin': '3.0.0-5010520260709002',
        pinia: '2.1.4',
        'pinia-plugin-persist-uni': '1.2.0',
        lodash: '^4.17.21',
        dayjs: '^1.11.7',
        'luch-request': '^3.0.8',
        vue: '3.4.21',
      },
      devDependencies: {
        '@dcloudio/types': '^3.4.8',
        '@dcloudio/uni-cli-shared': '3.0.0-5010520260709002',
        '@dcloudio/vite-plugin-uni': '3.0.0-5010520260709002',
        sass: '^1.77.8',
        vite: '5.2.8',
      },
    },
    null,
    2
  ) + '\n';
}

function tmplPagesJson() {
  return JSON.stringify(
    {
      easycom: {
        autoscan: true,
        custom: {
          '^su-(.*)': '@superapp/uniapp-core/ui/su-$1/su-$1.vue',
        },
      },
      pages: [
        {
          path: 'pages/index/index',
          style: { navigationBarTitleText: '首页' },
        },
      ],
      globalStyle: {
        navigationBarTextStyle: 'black',
        navigationBarTitleText: '',
        navigationBarBackgroundColor: '#F8F8F8',
        backgroundColor: '#F8F8F8',
      },
    },
    null,
    2
  ) + '\n';
}

function tmplIndexPage({ displayName }) {
  return `<template>
  <view class="index-page">
    <text>${displayName} 首页占位页</text>
    <text class="hint">这是 create-app-cli 生成的最小骨架，业务页面从这里开始写。</text>
  </view>
</template>

<script setup>
// 需要用 uniapp-core 提供的登录态/请求封装/UI 组件时：
// import sheep from '@superapp/uniapp-core'
// 具体有哪些能力见 shared-libs/frontend/uniapp-core/README.md
</script>

<style scoped>
.index-page {
  padding: 32px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.hint {
  color: #888;
  font-size: 13px;
}
</style>
`;
}

function tmplIndexHtml({ displayName }) {
  // H5 入口；缺了这个 vite/uni 会起服务但访问 / 直接 404（incense-wish 踩过）
  return `<!DOCTYPE html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <meta
      name="viewport"
      content="width=device-width, user-scalable=no, initial-scale=1.0, maximum-scale=1.0, minimum-scale=1.0"
    />
    <title>${displayName}</title>
    <!--preload-links-->
    <!--app-context-->
  </head>
  <body>
    <div id="app"><!--app-html--></div>
    <script type="module" src="/main.js"></script>
  </body>
</html>
`;
}

function tmplAppVue() {
  return `<script setup>
import { onLaunch } from '@dcloudio/uni-app'

onLaunch(() => {
  console.log('App Launch')
})
</script>

<style lang="scss">
page {
  background-color: #f7f8fc;
}
</style>
`;
}

function tmplMainJs() {
  return `import { createSSRApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App'

export function createApp() {
  const app = createSSRApp(App)
  app.use(createPinia())
  return { app }
}
`;
}

function tmplViteConfig() {
  return `import uni from '@dcloudio/vite-plugin-uni'

// 最小骨架：没有像 photo-idphoto/client-uniapp 那样接 uniReadPagesV3Plugin /
// mplive 插件，需要的话照着那边的 vite.config.js 抄
export default {
  plugins: [uni()],
  server: {
    host: true,
  },
}
`;
}

function tmplUniScss({ displayName }) {
  return `/**
 * uni-app 全局 scss 变量（会自动注入到每个 vue 的 style）
 * ${displayName} 项目占位主题色，按需修改
 */
$uni-color-primary: #4a6cf7;
$uni-color-success: #4cd964;
$uni-color-warning: #f0ad4e;
$uni-color-error: #dd524d;
`;
}

function tmplManifestJson({ appId, displayName }) {
  return JSON.stringify(
    {
      name: displayName,
      appid: '',
      description: '',
      versionName: '0.1.0',
      versionCode: '100',
      transformPx: false,
      'app-plus': {
        usingComponents: true,
        nvueStyleCompiler: 'uni-app',
        compilerVersion: 3,
        splashscreen: { alwaysShowBeforeRender: true, waiting: true, autoclose: true, delay: 0 },
        modules: {},
        distribute: {
          android: { permissions: [] },
          ios: {},
          sdkConfigs: {},
        },
      },
      quickapp: {},
      'mp-weixin': {
        appid: '',
        setting: { urlCheck: false },
        usingComponents: true,
      },
      h5: {
        title: displayName,
        router: { mode: 'hash' },
      },
    },
    null,
    2
  ) + '\n';
}

function tmplReadme({ appId, displayName, apiPort }) {
  return `# ${appId}

${displayName}。由 \`tools/create-app-cli\` 生成的骨架，接下来手动要做的事：

1. \`apps/${appId}/api\`：\`go mod tidy\`（拉 go-zero/pkg-common 之类的依赖）→
   \`go build ./...\` 确认能编译 → 照着
   \`apps/photo-idphoto/api\` 或 \`platform-core/auth-center\` 的样子往
   \`internal/config\`/\`internal/svc\`/\`internal/handler\` 里加真正的业务逻辑
2. \`apps/${appId}/client-uniapp\`：\`npm install\` → \`npm run dev:h5\` 确认能跑起来 →
   \`manifest.json\` 里的 \`appid\`（\`app-plus\`/\`mp-weixin\` 两处）是空的，正式打包前
   去 DCloud 开发者中心/微信公众平台申请真实 appid 填进去
3. 去 \`platform-core/auth-center\` 注册这个 App 的 \`app_id\`（目前 auth-center
   还只支持单 App，见它的 README「现状与范围」——这一步现在做不了，先记着）
4. 需要哪些中台能力（登录/支付/存储/AI），对应查
   \`shared-libs/go/pkg-auth\`、\`pkg-payment-sdk\`、\`pkg-storage-sdk\`、\`pkg-ai-sdk\`
   的 README，每份 README 都写清楚了现状和怎么接
5. 这份骨架本身没有编译/构建验证过（生成它的沙盒环境没有 Go/网络），上面 1、2
   两步是你本地必须做的最低验证

app.yaml 里登记了这个 App 依赖哪些中台服务，具体现状（哪些已经能用、哪些还没）
以 \`docs/开发任务清单.md\` 为准，不要只看 app.yaml 里的名字列表。
`;
}

// ---------- 主流程 ----------

function main() {
  const args = parseArgs(process.argv.slice(2));
  const appId = args._[0];
  if (!appId) {
    fail('缺少 app-id。用法：node tools/create-app-cli/index.js <app-id> [--name "显示名"] [--port 9006]');
  }
  if (!isValidAppId(appId)) {
    fail(`app-id "${appId}" 不合法：只能小写字母/数字/短横线，且首尾不能是短横线（要能直接拼进 Go module path）`);
  }

  const scriptDir = __dirname; // tools/create-app-cli
  const root = args.root ? path.resolve(args.root) : path.resolve(scriptDir, '..', '..');
  const dryRun = !!args['dry-run'];
  const skipClient = !!args['skip-client'];
  const displayName = args.name || appId;
  const goModule = `github.com/lumen/superapp-${appId}`;

  const appDir = path.join(root, 'apps', appId);
  if (fs.existsSync(appDir)) {
    fail(`apps/${appId} 已经存在，换个 app-id，或者先手动删掉这个目录`);
  }

  const apiPort = args.port ? Number(args.port) : findFreePort(root, 9006);
  if (!Number.isInteger(apiPort) || apiPort <= 0) {
    fail('端口不合法：' + args.port);
  }

  const created = [];
  const ctx = { appId, displayName, apiPort, goModule, dryRun, created };

  // app.yaml
  writeFile(path.join(appDir, 'app.yaml'), tmplAppYaml(ctx), ctx);
  writeFile(path.join(appDir, 'README.md'), tmplReadme(ctx), ctx);

  // api/
  const apiDir = path.join(appDir, 'api');
  writeFile(path.join(apiDir, 'go.mod'), tmplGoMod(ctx), ctx);
  writeFile(path.join(apiDir, `${appId.replace(/-/g, '')}.go`), tmplMain(ctx), ctx);
  writeFile(path.join(apiDir, 'internal/config/config.go'), tmplConfig(ctx), ctx);
  writeFile(path.join(apiDir, 'internal/svc/servicecontext.go'), tmplServiceContext(ctx), ctx);
  writeFile(path.join(apiDir, 'internal/handler/routes.go'), tmplRoutes(ctx), ctx);
  writeFile(path.join(apiDir, `etc/${appId}.yaml`), tmplEtcYaml(ctx), ctx);

  // client-uniapp/
  if (!skipClient) {
    const clientDir = path.join(appDir, 'client-uniapp');
    writeFile(path.join(clientDir, 'package.json'), tmplClientPackageJson(ctx), ctx);
    writeFile(path.join(clientDir, 'index.html'), tmplIndexHtml(ctx), ctx);
    writeFile(path.join(clientDir, 'pages.json'), tmplPagesJson(ctx), ctx);
    writeFile(path.join(clientDir, 'manifest.json'), tmplManifestJson(ctx), ctx);
    writeFile(path.join(clientDir, 'App.vue'), tmplAppVue(ctx), ctx);
    writeFile(path.join(clientDir, 'main.js'), tmplMainJs(ctx), ctx);
    writeFile(path.join(clientDir, 'vite.config.js'), tmplViteConfig(ctx), ctx);
    writeFile(path.join(clientDir, 'uni.scss'), tmplUniScss(ctx), ctx);
    writeFile(path.join(clientDir, 'pages/index/index.vue'), tmplIndexPage(ctx), ctx);
  }

  // go.work 注册
  updateGoWork(root, `./apps/${appId}/api`, ctx);

  console.log((dryRun ? '[dry-run] ' : '') + `生成了 ${created.length} 个文件：`);
  for (const f of created) console.log('  ' + path.relative(root, f));
  console.log('');
  console.log(`端口：${apiPort}（已避开 apps/*/platform-core/* 现有配置里用到的端口）`);
  console.log('下一步：看生成出来的 ' + `apps/${appId}/README.md`);
}

function updateGoWork(root, newUseLine, ctx) {
  const goWorkPath = path.join(root, 'go.work');
  ctx.created.push(goWorkPath + '  (追加一行 use)');
  if (ctx.dryRun) return;
  if (!fs.existsSync(goWorkPath)) {
    console.warn('警告：没找到 go.work，跳过自动注册，需要手动加一行 use ' + newUseLine);
    return;
  }
  const content = fs.readFileSync(goWorkPath, 'utf8');
  if (content.includes(newUseLine)) return; // 已经注册过
  const marker = ')';
  const lastParenIdx = content.lastIndexOf(marker);
  if (lastParenIdx === -1) {
    console.warn('警告：go.work 格式看起来不对（没找到收尾的 ")"），跳过自动注册');
    return;
  }
  const updated = content.slice(0, lastParenIdx) + `\t${newUseLine}\n` + content.slice(lastParenIdx);
  fs.writeFileSync(goWorkPath, updated, 'utf8');
}

main();
