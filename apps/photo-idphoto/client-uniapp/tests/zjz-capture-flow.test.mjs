import assert from 'node:assert/strict';
import fs from 'node:fs';
import test from 'node:test';

const read = (path) => fs.readFileSync(new URL(`../${path}`, import.meta.url), 'utf8');

test('camera provides live H5 capture with useful portrait positioning guides', () => {
  const source = read('pages/zjz/make/camera.vue');
  assert.match(source, /getUserMedia/);
  assert.match(source, /camera-video/);
  assert.match(source, /camera-guide\.png/);
  assert.match(source, /rule-of-thirds/);
  assert.match(source, /eye-line/);
  assert.match(source, /head-limit/);
  assert.match(source, /chin-limit/);
  assert.match(source, /shoulder-guide/);
  assert.match(source, /sourceType:\s*\['album'\]/);
});

test('editor uses the production portrait and a safe-area bottom sheet', () => {
  const source = read('pages/zjz/make/edit.vue');
  assert.match(source, /template-id-white\.jpg/);
  assert.doesNotMatch(source, /sample-1inch\.png/);
  assert.match(source, /panel-body/);
  assert.match(source, /safe-area-inset-bottom/);
  assert.match(source, /opt-list/);
  assert.match(source, /count-\$\{l\.count\}/);
  assert.match(source, /grid-template-columns/);
});

test('spec detail uses real good and bad portrait examples', () => {
  const source = read('pages/zjz/spec/detail.vue');
  assert.match(source, /template-id-bad-example\.jpg/);
  assert.doesNotMatch(source, /beauty-compare\.png/);
  assert.match(source, /合格示范/);
  assert.match(source, /常见错误/);
});
