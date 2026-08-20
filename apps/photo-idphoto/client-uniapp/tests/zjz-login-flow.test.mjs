import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const source = readFileSync(new URL('../pages/zjz/auth/login.vue', import.meta.url), 'utf8');

assert.equal(source.includes('autoQuickLogin'), false, 'login page must not start one-click login automatically');
assert.equal(source.includes('getPhotoToken'), false, 'existing sessions must not hide the login page');
assert.equal(source.includes('autoState'), false, 'login form must be visible immediately');
assert.ok(source.includes('手机号验证码登录'), 'login page must clearly describe the manual login method');
assert.equal(source.includes('微信登录'), false, 'WeChat login UI must be removed');
assert.equal(source.includes('wxLogin'), false, 'WeChat login behavior must be removed');

console.log('zjz visible phone login contract passed');
