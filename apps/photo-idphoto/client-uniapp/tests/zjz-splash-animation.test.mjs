import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const splash = readFileSync(new URL('../pages/zjz/splash.vue', import.meta.url), 'utf8');

assert.match(splash, /brand-logo-transparent\.svg/);
assert.match(splash, /class="focus-stage"/);
assert.match(splash, /class="scan-beam"/);
assert.match(splash, /class="progress-fill"/);
assert.match(splash, /智能证件照/);
assert.match(splash, /隐私安全处理/);
assert.match(splash, /@keyframes scan/);
assert.match(splash, /@keyframes reveal-logo/);

console.log('zjz animated splash contract passed');
