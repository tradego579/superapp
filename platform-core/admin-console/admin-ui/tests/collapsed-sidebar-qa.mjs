import { chromium } from 'playwright'

const base = process.env.ADMIN_URL || 'http://45.197.12.138:3001/admin/'
const browser = await chromium.launch({ headless: true, executablePath: '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' })
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })
await page.goto(`${base}?v=collapsed-qa`, { waitUntil: 'networkidle' })
if (page.url().includes('/login')) {
  await page.getByRole('button', { name: '进入管理后台' }).click()
  await page.waitForURL(/dashboard/)
}
await page.goto(`${base}photo/cloth?v=collapsed-child-qa`, { waitUntil: 'networkidle' })
const sidebar = page.locator('.sidebar')
if (!(await sidebar.evaluate(element => element.classList.contains('collapsed')))) {
  await page.getByRole('button', { name: '打开导航' }).click()
}
await page.waitForTimeout(350)
const metrics = await page.evaluate(() => ({
  sidebarWidth: Math.round(document.querySelector('.sidebar')?.getBoundingClientRect().width ?? 0),
  items: [...document.querySelectorAll('.sidebar .arco-menu-item, .sidebar .arco-menu-inline-header')].map(element => {
    const rect = element.getBoundingClientRect()
    return { width: Math.round(rect.width), height: Math.round(rect.height), left: Math.round(rect.left) }
  }).slice(0, 6),
  suspicious: [...document.querySelectorAll('body *')].map(element => {
    const rect = element.getBoundingClientRect()
    const style = getComputedStyle(element)
    return { tag: element.tagName, className: String(element.className), width: Math.round(rect.width), height: Math.round(rect.height), left: Math.round(rect.left), color: style.color, opacity: style.opacity, background: style.backgroundColor }
  }).filter(item => item.left < 64 && item.width >= 20 && item.height >= 16 && item.height <= 60).slice(0, 40),
}))
await page.screenshot({ path: '/tmp/admin-collapsed-sidebar.png' })
console.log(JSON.stringify(metrics, null, 2))
await browser.close()
