import assert from 'node:assert/strict'
import fs from 'node:fs'
import test from 'node:test'

const read = (path) => fs.readFileSync(new URL(`../${path}`, import.meta.url), 'utf8')

test('shared admin theme uses the app brand palette across Arco Design', () => {
  const source = read('src/style.css')
  const main = read('src/main.js')
  assert.match(source, /--brand-primary:\s*#4f46e5/i)
  assert.match(main, /@arco-design\/web-vue/)
  assert.match(source, /\.arco-table/)
  assert.match(source, /\.arco-modal/)
  assert.match(source, /\.arco-pagination/)
})

test('login and application shell use the shared transparent logo', () => {
  const login = read('src/views/login/index.vue')
  const layout = read('src/views/layout/index.vue')
  assert.match(login, /brand-logo-transparent\.svg/)
  assert.match(login, /brand-lockup/)
  assert.match(login, /login-box/)
  assert.match(login, /prefers-reduced-motion/)
  assert.match(layout, /brand-logo-transparent\.svg/)
  assert.match(layout, /brand-name/)
  assert.doesNotMatch(login, /<el-/)
  assert.doesNotMatch(layout, /<el-/)
})

test('dashboard provides branded icon-led statistic cards', () => {
  const source = read('src/views/dashboard/index.vue')
  assert.match(source, /stat-icon/)
  assert.match(source, /accent/)
  assert.match(source, /quick-card/)
  assert.doesNotMatch(source, /<el-/)
})

test('application shell provides an off-canvas mobile navigation', () => {
  const source = read('src/views/layout/index.vue')
  assert.match(source, /mobileNavOpen/)
  assert.match(source, /mobile-backdrop/)
  assert.match(source, /mobile-open/)
  assert.match(source, /translateX\(-100%\)/)
  assert.match(source, /safe-area-inset/)
})

test('payment navigation uses a local vector icon that always renders', () => {
  const source = read('src/views/layout/index.vue')
  const icon = read('src/components/PaymentMenuIcon.vue')
  assert.match(source, /PaymentMenuIcon/)
  assert.match(icon, /payment-menu-icon/)
  assert.match(icon, /viewBox="0 0 24 24"/)
  assert.match(icon, /currentColor/)
  assert.doesNotMatch(source, /icon-credit-card/)
})

test('collapsed sidebar normalizes Arco popup menu headers as compact icon buttons', () => {
  const source = read('src/views/layout/index.vue')
  assert.match(source, /\.sidebar\.collapsed/)
  // 折叠态只保留上下 padding，左右为 0，避免 40+12*2 超出 64px 裁切
  assert.match(source, /\.sidebar\.collapsed\s+\.brand-menu\{[^}]*padding:\s*12px 0/)
  assert.doesNotMatch(source, /\.sidebar\.collapsed\s+\.brand-menu\{padding:\s*12px\}/)
  assert.match(source, /\.sidebar\.collapsed\s+:deep\(\.arco-menu-inner\)\{[^}]*overflow:\s*visible/)
  assert.match(source, /\.arco-menu-pop-header/)
  assert.match(source, /width:\s*40px!important/)
  assert.match(source, /height:\s*40px!important/)
  assert.match(source, /margin:\s*4px auto!important/)
  assert.match(source, /color:\s*#fff!important;background:\s*transparent!important/)
  assert.match(source, /\.arco-menu-icon\)[^}]*color:\s*#fff!important[^}]*opacity:\s*1/)
  assert.match(source, /\.arco-menu-pop-header\.arco-menu-selected[^}]*color:\s*#7dd3fc!important/)
})

test('shared theme keeps legacy business screens usable on narrow phones', () => {
  const source = read('src/style.css')
  assert.match(source, /\.el-form--inline/)
  assert.match(source, /\.el-dialog/)
  assert.match(source, /calc\(100vw - 24px\)/)
  assert.match(source, /\.el-pagination/)
  assert.match(source, /overflow-x:\s*hidden/)
})

test('login screen supports dynamic mobile viewport and safe areas', () => {
  const source = read('src/views/login/index.vue')
  assert.match(source, /100dvh/)
  assert.match(source, /safe-area-inset-top/)
  assert.match(source, /safe-area-inset-bottom/)
})
