import assert from 'node:assert/strict';
import { readFileSync, statSync } from 'node:fs';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

const login = read('../pages/zjz/auth/login.vue');
const splash = read('../pages/zjz/splash.vue');
const home = read('../pages/zjz/home/index.vue');
const manifest = read('../manifest.json');

assert.match(login, /<image class="logo" src="\/static\/zjz\/app-icon\.png"/);
assert.doesNotMatch(login, /class="logo ri-/);
assert.match(splash, /src="\/static\/zjz\/brand-logo-transparent\.svg"/);
assert.match(home, /src="\/static\/zjz\/app-icon\.png"/);
assert.match(home, /ri-vip-crown-line/);
assert.doesNotMatch(home, /vip-crown\.png/);
assert.match(manifest, /"icon"\s*:\s*"\/static\/logo\.png"/);

for (const asset of ['../static/zjz/brand-logo-transparent.svg', '../static/zjz/brand-logo-1024.png', '../static/zjz/app-icon.png', '../static/zjz/logo.png', '../static/logo.png']) {
  assert.ok(statSync(new URL(asset, import.meta.url)).size > 500, `${asset} should contain the transparent brand artwork`);
}

console.log('zjz brand asset contract passed');
