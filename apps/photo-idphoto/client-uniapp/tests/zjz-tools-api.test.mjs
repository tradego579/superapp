import assert from 'node:assert/strict';
import fs from 'node:fs';
import test from 'node:test';

const read = (path) => fs.readFileSync(new URL(`../${path}`, import.meta.url), 'utf8');

test('zjz.js exposes upload, photo AI and tools APIs with fixed backend paths', () => {
  const source = read('sheep/api/zjz.js');
  // 上传
  assert.match(source, /zjzUpload/);
  assert.match(source, /photoUpload/);
  // 照片 AI 能力
  assert.match(source, /qualityCheck/);
  assert.match(source, /\/api\/v1\/photo\/quality-check/);
  assert.match(source, /compliance/);
  assert.match(source, /\/api\/v1\/photo\/compliance/);
  assert.match(source, /task:/);
  assert.match(source, /\/api\/v1\/photo\/tasks\/\$\{id\}/);
  // generate 对象透传完整参数
  assert.match(source, /original_key, spec_code, background_color, hd, beautify, cloth_code, custom_w, custom_h/);
  // 版本检查（公开）
  assert.match(source, /version:/);
  assert.match(source, /\/api\/v1\/version\/check/);
});

test('zjz.js exposes zjzTools with recolor, compressKb and resizePx', () => {
  const source = read('sheep/api/zjz.js');
  assert.match(source, /export const zjzTools/);
  assert.match(source, /recolor:/);
  assert.match(source, /\/api\/v1\/tools\/recolor/);
  assert.match(source, /compressKb:/);
  assert.match(source, /\/api\/v1\/tools\/compress-kb/);
  assert.match(source, /target_kb/);
  assert.match(source, /resizePx:/);
  assert.match(source, /\/api\/v1\/tools\/resize-px/);
  assert.match(source, /keep_ratio/);
});

test('photo.js provides photoUpload with Bearer token and photoFullUrl helper', () => {
  const source = read('sheep/request/photo.js');
  assert.match(source, /export function photoUpload/);
  assert.match(source, /uni\.uploadFile/);
  assert.match(source, /\/api\/v1\/upload/);
  assert.match(source, /name:\s*'file'/);
  assert.match(source, /Authorization:\s*`Bearer \$\{token\}`/);
  assert.match(source, /startsWith\('data:'\)/);
  assert.match(source, /export function photoFullUrl/);
});

test('save.vue generates with original_key and guides non-VIP to member plans', () => {
  const source = read('pages/zjz/make/save.vue');
  assert.match(source, /original_key/);
  assert.match(source, /zjzPhoto\.generate\(\{/);
  assert.match(source, /zjzUpload\.file/);
  assert.match(source, /qualityCheck/);
  assert.match(source, /preview_url/);
  assert.match(source, /photoFullUrl/);
  assert.match(source, /\/pages\/zjz\/member\/plans/);
  assert.match(source, /AI 处理暂不可用/);
});

test('tool pages call real backend APIs instead of UI demo toasts', () => {
  for (const page of ['pages/zjz/tools/recolor.vue', 'pages/zjz/tools/compress.vue', 'pages/zjz/tools/resize.vue']) {
    const source = read(page);
    assert.doesNotMatch(source, /UI演示/, `${page} should not contain UI demo toast`);
    assert.match(source, /zjzTools\./, `${page} should call zjzTools API`);
    assert.match(source, /zjzUpload\.file/, `${page} should upload before processing`);
    assert.match(source, /photoSaveToAlbum/, `${page} should support saving result to album`);
  }
});

test('pay flow persists realname fields and submits them to prebind/confirm', () => {
  assert.match(read('pages/zjz/pay/realname.vue'), /zjz_pay_realname/);
  assert.match(read('pages/zjz/pay/bind.vue'), /zjz_pay_realname/);
  const phone = read('pages/zjz/pay/phone.vue');
  assert.match(phone, /zjz_pay_realname/);
  assert.doesNotMatch(phone, /176 \*\*\*\* 7062/);
  const confirm = read('pages/zjz/pay/confirm.vue');
  assert.match(confirm, /zjz_pay_realname/);
  assert.match(confirm, /cardNo/);
});
