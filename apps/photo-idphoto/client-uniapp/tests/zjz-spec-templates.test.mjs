import assert from 'node:assert/strict';
import { readFileSync, statSync } from 'node:fs';

const list = readFileSync(new URL('../pages/zjz/spec/list.vue', import.meta.url), 'utf8');
const detail = readFileSync(new URL('../pages/zjz/spec/detail.vue', import.meta.url), 'utf8');

assert.match(list, /:src="templateForSpec\(spec\)"/);
assert.match(list, /template-marriage-red\.jpg/);
assert.match(list, /template-id-white\.jpg/);
assert.match(list, /template-id-blue\.jpg/);
assert.match(list, /template-id-red\.jpg/);
assert.doesNotMatch(list, /sample-1inch\.png/);
assert.match(detail, /:src="templateSrc"/);

for (const asset of [
  '../static/zjz/template-id-white.jpg',
  '../static/zjz/template-id-blue.jpg',
  '../static/zjz/template-id-red.jpg',
  '../static/zjz/template-marriage-red.jpg',
]) {
  assert.ok(statSync(new URL(asset, import.meta.url)).size > 30_000, `${asset} should be a production photo template`);
}

console.log('zjz specification template contract passed');
