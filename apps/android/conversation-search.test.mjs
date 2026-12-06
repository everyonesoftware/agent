import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

const source = readFileSync(new URL('app/src/main/java/com/everyonesoftware/daemon/MainActivity.kt', import.meta.url), 'utf8');

test('the conversation drawer header offers plus followed by one persistent magnifier', () => {
 const drawer = source.slice(source.indexOf('ModalDrawerSheet('), source.indexOf('Scaffold(topBar='));
 const add = drawer.indexOf('Icons.Default.Add');
 const search = drawer.indexOf('Icons.Default.Search');
 assert.ok(add >= 0 && search > add, 'Put plus then magnifier in the native drawer header');
 assert.equal(drawer.match(/Icons\.Default\.Search\b/g)?.length, 1);
 assert.doesNotMatch(drawer, /Icons\.Default\.Close\b/);
});

test('a route change closes the drawer and discards its search even without a drawer click', () => {
 assert.match(source, /fun closeDrawer\(\) \{\s*dismissSearch\(false\)\s*scope\.launch \{ drawer\.close\(\) \}/);
 assert.match(source, /LaunchedEffect\(state\.screen\) \{ if\(state\.screen!="chat"\) closeDrawer\(\) \}/);
});

test('Escape can dismiss only if its initial key-down was outside IME composition', () => {
 const handler = source.slice(source.indexOf('modifier=Modifier.onPreviewKeyEvent'), source.indexOf('IconToggleButton(checked=searchOpen'));
 assert.match(handler, /KeyEventType\.KeyDown -> \{\s*if\(event\.nativeKeyEvent\.repeatCount==0\) escapePressed=query\.composition==null\s*escapePressed/);
 assert.match(handler, /KeyEventType\.KeyUp -> \{\s*val dismiss=escapePressed && query\.composition==null\s*escapePressed=false\s*if\(dismiss\)/);
});
