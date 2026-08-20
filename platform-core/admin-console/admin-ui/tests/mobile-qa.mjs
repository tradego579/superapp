import { chromium } from 'playwright'

const base = process.env.ADMIN_URL || 'http://45.197.12.138:3001/admin/'
const browser = await chromium.launch({ headless: true, executablePath: '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' })
const page = await browser.newPage({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 1 })
const errors = []
page.on('console', message => { if (message.type() === 'error') errors.push(message.text()) })
page.on('pageerror', error => errors.push(error.message))

await page.goto(`${base}?v=mobile-qa`, { waitUntil: 'networkidle' })
if (page.url().includes('/login')) {
  await page.getByRole('button', { name: '进入管理后台' }).click()
  await page.waitForURL(/dashboard/, { timeout: 10000 })
}
await page.waitForLoadState('networkidle')

const dashboard = await page.evaluate(() => ({
  viewport: window.innerWidth,
  scrollWidth: document.documentElement.scrollWidth,
  sidebarLeft: Math.round(document.querySelector('.sidebar')?.getBoundingClientRect().left ?? 0),
}))
await page.screenshot({ path: '/tmp/admin-mobile-dashboard.png', fullPage: true })

await page.getByRole('button', { name: '打开导航' }).click()
await page.waitForTimeout(400)
const drawer = await page.evaluate(() => ({
  open: document.querySelector('.sidebar')?.classList.contains('mobile-open'),
  sidebarLeft: Math.round(document.querySelector('.sidebar')?.getBoundingClientRect().left ?? -999),
  backdrop: Boolean(document.querySelector('.mobile-backdrop')),
}))
await page.screenshot({ path: '/tmp/admin-mobile-drawer.png' })

await page.goto(`${base}photo/spec/list?v=mobile-qa`, { waitUntil: 'networkidle' })
const list = await page.evaluate(() => ({
  viewport: window.innerWidth,
  scrollWidth: document.documentElement.scrollWidth,
  tableVisible: Boolean(document.querySelector('.el-table')),
}))
await page.screenshot({ path: '/tmp/admin-mobile-spec-list.png', fullPage: true })

console.log(JSON.stringify({ dashboard, drawer, list, errors }, null, 2))
await browser.close()
