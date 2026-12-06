import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';
import { readFileSync } from 'node:fs';
import { affected } from '../scripts/native-selection.mjs';

test('the six Daemon themes share one ordered catalog with accessible foreground colors', () => {
 const load = path => JSON.parse(readFileSync(new URL('../' + path, import.meta.url), 'utf8'));
 const catalog = load('pwa/daemon-themes.json');
 assert.equal(catalog.default, 'fox');
 assert.deepEqual(catalog.themes.map(theme => theme.id), ['fox', 'marten', 'hare', 'snow-leopard', 'mottled-cat', 'barn-owl']);
 for (const path of ['apps/android/app/src/main/assets/daemon-themes.json', 'apps/windows/Daemon.App/Assets/Daemon/themes.json']) {
  assert.deepEqual(load(path), catalog);
 }
 const luminance = hex => hex.slice(1).match(/../g).map(part => parseInt(part, 16) / 255)
  .map(channel => channel <= .04045 ? channel / 12.92 : ((channel + .055) / 1.055) ** 2.4)
  .reduce((total, channel, index) => total + channel * [.2126, .7152, .0722][index], 0);
 for (const theme of catalog.themes) for (const [fg, bg] of [['text', 'background'], ['muted', 'field'], ['accent', 'selection'], ['onAccent', 'accent']]) {
  const colors = [luminance(theme[fg]), luminance(theme[bg])].sort((a, b) => b - a);
  assert.ok((colors[0] + .05) / (colors[1] + .05) >= 4.5, `${theme.id}: ${fg} on ${bg}`);
 }
});

test('all generated Daemon assets match the approved shared geometry', () => {
 const result = execFileSync(process.execPath, [fileURLToPath(new URL('../scripts/generate-branding.mjs', import.meta.url)), '--check'], { encoding: 'utf8' });
 assert.match(result, /Verified Daemon web, Android and Windows artwork/);
});

test('shared artwork selects every consuming platform', () => {
 for (const path of ['pwa/icons/agent.svg', 'pwa/icons/icon-512.png']) {
  assert.deepEqual(affected([path]), ['android', 'windows', 'container'], path);
 }
});
