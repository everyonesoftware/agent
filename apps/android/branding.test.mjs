import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {test} from 'node:test';

const read = path => readFileSync(new URL(path,import.meta.url),'utf8');
const main = 'app/src/main/java/com/everyonesoftware/daemon/';
const expected = [
 ['fox','Red fox','FoxLauncher'], ['marten','Pine marten','MartenLauncher'],
 ['hare','Arctic hare','HareLauncher'], ['snow-leopard','Snow leopard','SnowLeopardLauncher'],
 ['mottled-cat','Mottled cat','MottledCatLauncher'], ['barn-owl','Barn owl','BarnOwlLauncher'],
];

test('only Red fox is enabled on a clean install; Daemon aliases target a separate launcher trampoline',()=>{
 const manifest = read('app/src/main/AndroidManifest.xml');
 assert.match(manifest, /<application android:label="Daemon" android:icon="@mipmap\/daemon_fox" android:roundIcon="@mipmap\/daemon_fox"/);
 const aliases = [...manifest.matchAll(/<activity-alias\s+([^>]+)>([\s\S]*?)<\/activity-alias>/g)];
 assert.equal(aliases.length, expected.length);
 for (const [index, [id,,name]] of expected.entries()) {
  const [,attrs,body] = aliases[index];
  assert.ok(attrs.includes(`android:name=".${name}"`));
  assert.ok(attrs.includes('android:targetActivity=".LauncherActivity"'));
  assert.ok(attrs.includes('android:exported="true"'));
  assert.ok(attrs.includes(`android:enabled="${id === 'fox'}"`));
  assert.ok(attrs.includes(`android:icon="@mipmap/daemon_${id.replaceAll('-','_')}"`));
  assert.match(body,/android\.intent\.action\.MAIN/);
  assert.match(body,/android\.intent\.category\.LAUNCHER/);
 }
 assert.equal(manifest.match(/android\.intent\.category\.LAUNCHER/g)?.length, expected.length);
 assert.match(manifest,/<activity android:name="\.MainActivity"[^>]*android:taskAffinity="\$\{applicationId\}\.workspace"/);
 assert.match(manifest,/<activity android:name="\.LauncherActivity"[^>]*Theme\.NoDisplay/);
 const launcher = read(main+'LauncherActivity.kt');
 assert.match(launcher,/Intent\(this, MainActivity::class.java\)/);
 assert.match(launcher,/FLAG_ACTIVITY_NEW_TASK/);
 assert.match(launcher,/finish\(\)/);
});

test('ordered catalog matches the preview bindings and supplies every native palette token',()=>{
 const catalog = JSON.parse(read('app/src/main/assets/daemon-themes.json'));
 assert.equal(catalog.default,'fox');
 assert.deepEqual(catalog.themes.map(({id,name})=>[id,name]),expected.map(([id,name])=>[id,name]));
 const appearance = read(main+'DaemonAppearance.kt');
 for (const [id,,name] of expected) {
  const stem = `daemon_${id.replaceAll('-','_')}`;
  assert.match(appearance,new RegExp(`"${id}" to ThemeArtwork\\(R\\.drawable\\.${stem}, "\\.${name}"\\)`));
  const adaptive = read(`app/src/main/res/mipmap-anydpi-v26/${stem}.xml`);
  assert.match(adaptive,new RegExp(`@color/${stem}_background`));
  assert.match(adaptive,new RegExp(`@drawable/${stem}_foreground`));
  const monochrome = read(`app/src/main/res/mipmap-anydpi-v33/${stem}.xml`);
  assert.match(monochrome,new RegExp(`@color/${stem}_background`));
  assert.match(monochrome,new RegExp(`@drawable/${stem}_foreground`));
  assert.match(monochrome,new RegExp(`@drawable/${stem}_mono`));
 }
 for (const theme of catalog.themes) {
  for (const key of ['background','surface','field','border','text','muted','accent','onAccent','selection','iconBackground']) {
   assert.match(theme[key],/^#[0-9a-f]{6}$/i,`${theme.id}.${key}`);
  }
 }
});

test('Themes precedes the unchanged Settings routes and brand artwork is theme-aware',()=>{
 const source = read(main+'MainActivity.kt');
 const settings = source.slice(source.indexOf('private fun SettingsView'),source.indexOf('private fun SearchPermissions'));
 assert.deepEqual([...settings.matchAll(/Section\("([^"]+)"\)/g)].map(match=>match[1]),
  ['Themes','Updates','Connection','ChatGPT Connection','Web Research','Permissions','Memory','Reset Password','Sign Out']);
 assert.equal((source.match(/DaemonBrand\(style=MaterialTheme\.typography\.headlineMedium\)/g) ?? []).length,2);
 assert.equal((source.match(/DaemonBrand\(style=MaterialTheme\.typography\.headlineLarge\)/g) ?? []).length,1);
 assert.match(source,/Loading Daemon…/);
 assert.match(source,/Message Daemon…/);
 assert.doesNotMatch(source,/R\.drawable\.agent_icon|Color\(0x/i);
});