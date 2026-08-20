import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const pages = ['home/index.vue', 'tools/index.vue', 'gallery/index.vue', 'user/index.vue', 'auth/login.vue', 'member/plans.vue', 'spec/list.vue'];

for (const page of pages) {
  const source = readFileSync(new URL(`../pages/zjz/${page}`, import.meta.url), 'utf8');
  const pageRule = source.match(/\.page\s*\{[^}]+\}/s)?.[0] || '';
  const scrollRule = source.match(/\.scroll\s*\{[^}]+\}/s)?.[0] || '';
  assert.match(pageRule, /height:\s*100vh/, `${page} needs a definite viewport height for iOS Safari flex layout`);
  assert.match(pageRule, /height:\s*100dvh/, `${page} should use the dynamic viewport when available`);
  assert.match(pageRule, /overflow:\s*hidden/, `${page} must constrain its middle scroller`);
  assert.match(scrollRule, /min-height:\s*0/, `${page} must allow the flex scroller to shrink safely`);
}

const subscription = readFileSync(new URL('../pages/zjz/member/subscription.vue', import.meta.url), 'utf8');
const subscriptionPageRule = subscription.match(/\.page\s*\{[^}]+\}/s)?.[0] || '';
assert.match(subscriptionPageRule, /height:\s*100vh/, 'subscription page needs a definite iOS viewport height');
assert.match(subscriptionPageRule, /height:\s*100dvh/, 'subscription page should use the dynamic viewport when available');
assert.match(subscriptionPageRule, /overflow-y:\s*auto/, 'subscription page must scroll vertically on mobile Safari');
assert.match(subscriptionPageRule, /-webkit-overflow-scrolling:\s*touch/, 'subscription page should retain native iOS momentum scrolling');

const documentPages = [
  'content/agreement.vue', 'make/save.vue', 'pay/banks.vue', 'pay/bind.vue', 'pay/confirm.vue',
  'pay/phone.vue', 'spec/custom.vue', 'spec/detail.vue', 'tools/compress.vue', 'tools/recolor.vue', 'tools/resize.vue',
];
for (const page of documentPages) {
  const source = readFileSync(new URL(`../pages/zjz/${page}`, import.meta.url), 'utf8');
  const rule = source.match(/\.page\s*\{[^}]+\}/s)?.[0] || '';
  assert.match(rule, /height:\s*100vh/, `${page} needs a definite iOS viewport height`);
  assert.match(rule, /height:\s*100dvh/, `${page} should use the dynamic viewport when available`);
  assert.match(rule, /overflow-y:\s*auto/, `${page} must remain vertically scrollable`);
  assert.match(rule, /-webkit-overflow-scrolling:\s*touch/, `${page} should retain iOS momentum scrolling`);
}

for (const page of ['make/camera.vue', 'make/edit.vue', 'pay/realname.vue']) {
  const source = readFileSync(new URL(`../pages/zjz/${page}`, import.meta.url), 'utf8');
  const rule = source.match(/\.page\s*\{[^}]+\}/s)?.[0] || '';
  assert.match(rule, /height:\s*100vh/, `${page} needs a definite full-screen height`);
  assert.match(rule, /height:\s*100dvh/, `${page} should use the dynamic viewport when available`);
  assert.match(rule, /overflow:\s*hidden/, `${page} must stay constrained to the viewport`);
}

const splash = readFileSync(new URL('../pages/zjz/splash.vue', import.meta.url), 'utf8');
const splashRule = splash.match(/\.splash\s*\{[^}]+\}/s)?.[0] || '';
assert.match(splashRule, /height:\s*100vh/);
assert.match(splashRule, /height:\s*100dvh/);

console.log('zjz iOS scroll layout contract passed');
