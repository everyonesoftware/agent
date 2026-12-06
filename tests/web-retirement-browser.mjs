// Run with a pinned pre-retirement Agent executable and the candidate executable.
// Loopback only, with disposable browser and account storage; no request interception.
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { existsSync } from 'node:fs';
import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { createServer } from 'node:net';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { spawnTestBrowser, waitForTestBrowser, stopTestBrowser } from './browser-launcher.mjs';

const binaries = process.argv.slice(2).map(p => resolve(p));
assert.equal(binaries.length, 2, 'Supply legacy and candidate Agent executables');
for (const path of binaries) assert.ok(existsSync(path), 'Executable missing: ' + path);
assert.ok(process.env.UI_BROWSER, 'Set UI_BROWSER to the pinned Chromium executable');
const directory = await mkdtemp(join(process.env.TMPDIR || tmpdir(), 'agent-web-retirement-'));
const errors = [];
let server, browser;
const tabs = [];

async function until(fn, message) {
  const deadline = Date.now() + 20_000;
  while (Date.now() < deadline) {
    if (await fn()) return;
    await new Promise(resolve => setTimeout(resolve, 60));
  }
  throw new Error(message);
}

async function stopServer() {
  if (server?.exitCode === null && server.signalCode === null) {
    const exited = once(server, 'exit');
    server.kill();
    await exited;
  }
  server = null;
}

async function newOrigin() {
  const probe = createServer();
  probe.listen(0, '127.0.0.1');
  await once(probe, 'listening');
  const port = probe.address().port;
  await new Promise(resolve => probe.close(resolve));
  return 'http://127.0.0.1:' + port;
}

async function start(binary, origin, data) {
  server = spawn(binary, [], { env: { ...process.env, PORT: new URL(origin).port, APP_DATA_DIR: data, SIWC_DATA_DIR: data, MODEL_PROVIDER: 'openai', OPENAI_API_KEY: '', OPENAI_BASE_URL: 'http://127.0.0.1:1' }, stdio: 'ignore' });
  await until(async () => {
    try { return (await fetch(origin + '/healthz')).ok; } catch { return false; }
  }, `Server did not start: ${binary}`);
}

async function newTab(debugURL, width) {
  const response = await fetch(debugURL + '/json/new?about:blank', { method: 'PUT' });
  assert.equal(response.status, 200);
  const target = await response.json();
  const socket = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((resolve, reject) => { socket.onopen = resolve; socket.onerror = reject; });
  let nextID = 0;
  const pending = new Map(), requests = [];
  socket.onmessage = event => {
    const data = JSON.parse(event.data);
    if (data.method === 'Runtime.exceptionThrown') errors.push(data.params.exceptionDetails.exception?.description || data.params.exceptionDetails.text);
    if (data.method === 'Network.requestWillBeSent') requests.push(new URL(data.params.request.url).pathname);
    const job = pending.get(data.id);
    if (!job) return;
    pending.delete(data.id); clearTimeout(job.timer);
    if (data.error) job.reject(new Error(data.error.message)); else job.resolve(data.result);
  };
  const cdp = (method, params = {}) => new Promise((resolve, reject) => {
    const id = ++nextID;
    const timer = setTimeout(() => { pending.delete(id); reject(new Error('CDP timeout: ' + method)); }, 20_000);
    pending.set(id, { resolve, reject, timer });
    socket.send(JSON.stringify({ id, method, params }));
  });
  const js = async expression => {
    const result = await cdp('Runtime.evaluate', { expression: '(async () => { return ' + expression + '; })()', awaitPromise: true, returnByValue: true });
    if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description || result.exceptionDetails.text);
    return result.result.value;
  };
  const wait = (expression, message) => until(async () => {
    try { return await js(expression); } catch (error) {
      if (/context|navigat/i.test(error.message)) return false;
      throw error;
    }
  }, message);
  const tab = { cdp, js, wait, requests, close() {
    socket.close();
    for (const job of pending.values()) clearTimeout(job.timer);
  } };
  tabs.push(tab);
  await cdp('Page.enable'); await cdp('Runtime.enable'); await cdp('Network.enable');
  await cdp('Emulation.setDeviceMetricsOverride', { width, height: 850, deviceScaleFactor: 1, mobile: width < 600 });
  return tab;
}

const signedIn = `document.querySelector('#chat-app')?.hidden === false`;
const settings = `document.querySelector('#settings-panel')?.hidden === false`;
const noWorker = `navigator.serviceWorker && !navigator.serviceWorker.controller && (await navigator.serviceWorker.getRegistrations()).length === 0`;
const noUpdatePaths = /^\/(?:sw\.js|version(?:\.json)?|manifest\.webmanifest|offline\.html|pwa-updates\.js)$/;

async function checkSettings(tab, version, width) {
  await tab.wait(`${signedIn} && ${settings}`, 'Signed-in Settings did not render');
  const card = await tab.js(`(() => {
    const card = document.querySelector('#settings-panel #current-version').closest('.settings-card');
    const bounds = card.getBoundingClientRect();
    return { title: card.querySelector('h2')?.textContent, content: card.textContent.trim(),
      hasAction: !!card.querySelector('a, button, input, [role="button"]'),
      fits: bounds.width > 0 && bounds.left >= 0 && bounds.right <= innerWidth && document.documentElement.scrollWidth <= innerWidth };
  })()`);
  assert.deepEqual(card, { title: 'Current version: ' + version, content: 'Current version: ' + version, hasAction: false, fits: true });
  if (process.env.UI_SCREENSHOTS) {
    const { data } = await tab.cdp('Page.captureScreenshot', { format: 'png' });
    await writeFile(join(process.env.UI_SCREENSHOTS, `agent-current-version-${width}.png`), Buffer.from(data, 'base64'));
  }
}

try {
  const profile = join(directory, 'browser');
  browser = spawnTestBrowser(process.env.UI_BROWSER, ['--headless=new', '--disable-gpu', '--no-first-run', '--no-default-browser-check', '--disable-extensions', '--remote-debugging-port=0', '--user-data-dir=' + profile, 'about:blank'], { stdio: 'ignore' });
  const portText = await waitForTestBrowser(browser, profile);
  const debugURL = 'http://127.0.0.1:' + portText.split('\n')[0];
  for (const width of [1280, 390]) {
    const origin = await newOrigin();
    const data = join(directory, 'data-' + width);
    const first = await newTab(debugURL, width);
    const second = await newTab(debugURL, width);
    await start(binaries[1], origin, data);
    const version = (await (await fetch(origin + '/version')).text()).trim();
    assert.ok(version);
    await first.cdp('Page.navigate', { url: origin });
    await first.wait(`document.querySelector('#auth-gate')?.hidden === false`, 'Signed-out page did not render');
    assert.equal(await first.js(`(await fetch('/api/auth/register', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({username:'retirement-browser',password:'synthetic-browser-fixture-only'})})).status`), 201);
    assert.equal(await first.js(`(await fetch('/api/auth/me')).status`), 200, 'Browser session cookie was not accepted');
    await first.cdp('Page.reload');
    try {
      await first.wait(signedIn, 'Real account session was not restored');
    } catch (error) {
      const state = await first.js(`({origin: location.origin, ready: document.readyState, authGateHidden: document.querySelector('#auth-gate')?.hidden, chatAppHidden: document.querySelector('#chat-app')?.hidden, user: document.querySelector('#current-username')?.textContent, me: (await fetch('/api/auth/me')).status})`);
      throw new Error(`${error.message}: ${JSON.stringify({ state, errors, requests: first.requests })}`, { cause: error });
    }
    assert.equal(await first.js(`document.querySelector('#message-input').getBoundingClientRect().height > 0`), true, 'Authenticated conversation workspace is not rendered');
    await first.js(`document.querySelector('#settings-button').click()`);
    await checkSettings(first, version, width);
    assert.equal(await first.js(noWorker), true, 'Fresh pages must not install a worker');
    assert.deepEqual(await first.js('caches.keys()'), []);
    assert.equal(await first.js(`!!document.querySelector('link[rel="icon"]') && !document.querySelector('link[rel="manifest"], link[rel="apple-touch-icon"], meta[name^="apple-mobile-web-app"]')`), true);
    assert.deepEqual(first.requests.filter(path => noUpdatePaths.test(path)), [], 'Fresh page requested update or install assets');
    console.log(`PASS ${width}px fresh production Settings has the current version and no PWA behavior`);

    await stopServer();
    await start(binaries[0], origin, data);
    await first.cdp('Page.navigate', { url: origin + '/?legacy=first' });
    await first.wait(`navigator.serviceWorker.controller && ${signedIn}`, 'Legacy page did not take control');
    await second.cdp('Page.navigate', { url: origin + '/?legacy=second' });
    await second.wait(`navigator.serviceWorker.controller && ${signedIn}`, 'Second legacy tab is not controlled');
    for (const [index, tab] of [first, second].entries()) {
      await tab.js(`(() => {
        window.retirementSentinel = ${index};
        document.querySelector('#message-input').value = 'Draft ${index}';
        sessionStorage.setItem('retirement-session', '${index}');
      })()`);
    }
    await first.js(`(async () => {
      localStorage.setItem('retirement-local', 'keep');
      await (await caches.open('unrelated-offline-v1')).put('/sentinel', new Response('keep'));
      await caches.open('agent-pwa-offline-older');
      await new Promise((resolve, reject) => {
        const request = indexedDB.open('retirement-db', 1);
        request.onerror = () => reject(request.error);
        request.onupgradeneeded = () => request.result.createObjectStore('sentinels').put('keep', 'key');
        request.onsuccess = () => { request.result.close(); resolve(); };
      });
    })()`);
    const cacheKeys = await first.js('caches.keys()');
    assert.equal(cacheKeys.filter(name => name.startsWith('agent-pwa-offline-')).length, 2);
    assert.equal(await first.js(`(await caches.match('/offline.html')).ok`), true, 'Missing legacy offline fixture');

    await stopServer();
    await start(binaries[1], origin, data);
    const retired = await first.js(`(async () => {
      const registration = await navigator.serviceWorker.getRegistration();
      if (!registration?.active) throw Error('Legacy registration missing');
      const old = registration.active;
      const activated = new Promise((resolve, reject) => {
        registration.addEventListener('updatefound', () => {
          const replacement = registration.installing;
          if (!replacement || replacement === old) return reject(Error('No replacement worker'));
          const changed = () => {
            if (replacement.state === 'activated') resolve(replacement.scriptURL);
            if (replacement.state === 'redundant') reject(Error('Retirement worker became redundant'));
          };
          replacement.addEventListener('statechange', changed);
          changed();
        }, { once: true });
      });
      const [, scriptURL] = await Promise.all([registration.update(), activated]);
      return scriptURL;
    })()`);
    assert.equal(retired, origin + '/sw.js');
    await first.wait(`(await navigator.serviceWorker.getRegistrations()).length === 0`, 'Retired registration still listed');
    assert.deepEqual(await first.js('caches.keys()'), ['unrelated-offline-v1']);
    assert.equal(await first.js(`(await (await caches.match('/sentinel')).text())`), 'keep');
    assert.equal(await first.js(`new Promise((resolve, reject) => {
      const request = indexedDB.open('retirement-db');
      request.onerror = () => reject(request.error);
      request.onsuccess = () => {
        const db = request.result;
        const read = db.transaction('sentinels').objectStore('sentinels').get('key');
        read.onerror = () => reject(read.error);
        read.onsuccess = () => { db.close(); resolve(read.result); };
      };
    })`), 'keep');
    for (const [index, tab] of [first, second].entries()) {
      assert.deepEqual(await tab.js(`[window.retirementSentinel, document.querySelector('#message-input').value, sessionStorage.getItem('retirement-session'), localStorage.getItem('retirement-local')]`), [index, `Draft ${index}`, String(index), 'keep'], 'Retirement reloaded a tab or erased its data');
    }

    // Real connection loss also affects the worker target (not just the page).
    await stopServer();
    const offline = await second.cdp('Page.navigate', { url: origin + '/?offline-probe' });
    assert.match(offline.errorText ?? '', /^net::ERR_/);
    await start(binaries[1], origin, data);
    first.requests.length = 0;
    await first.cdp('Page.navigate', { url: origin + '/?online#settings' });
    await checkSettings(first, version, width);
    assert.equal(await first.js(noWorker), true, 'Online navigation retained a worker');
    await first.js(`window.beforeHardReload = true`);
    await first.cdp('Page.reload', { ignoreCache: true });
    await first.wait(`!window.beforeHardReload && ${signedIn} && ${settings}`, 'Hard refresh did not restore Settings');
    assert.equal(await first.js(noWorker), true, 'Hard refresh installed a worker');
    assert.deepEqual(first.requests.filter(path => noUpdatePaths.test(path)), []);
    console.log(`PASS ${width}px legacy worker retired in two live tabs without reload or data loss; offline navigation fails and online refresh works`);
    await stopServer();
  }
  assert.deepEqual(errors, [], 'Browser runtime errors');
} finally {
  for (const tab of tabs) tab.close();
  await stopTestBrowser(browser);
  await stopServer();
  await rm(directory, { recursive: true, force: true, maxRetries: 15, retryDelay: 200 });
}
