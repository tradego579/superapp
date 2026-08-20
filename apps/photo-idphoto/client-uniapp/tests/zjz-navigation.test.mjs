import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const config = JSON.parse(readFileSync(new URL('../pages.json', import.meta.url), 'utf8'));
const paths = config.pages.map((page) => page.path);
const tabs = config.tabBar.list.map((item) => item.pagePath);

assert.ok(paths.includes('pages/zjz/tools/index'), 'tools page must be registered');
assert.deepEqual(tabs, [
  'pages/zjz/home/index',
  'pages/zjz/tools/index',
  'pages/zjz/gallery/index',
  'pages/zjz/user/index',
]);

console.log('zjz navigation contract passed');
