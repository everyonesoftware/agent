// Production Agent server + SQLite + Chromium. Model HTTP is an isolated fixture;
// this test makes no live inference and uses no real keys. Public requests are
// disabled unless RESEARCH_WEB_LIVE=1 explicitly enables example.com retrieval.
// Build Agent first, then: node tests/research-browser.mjs <executable>
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { spawnTestBrowser, waitForTestBrowser, stopTestBrowser } from './browser-launcher.mjs';
import { existsSync } from 'node:fs';
import { mkdtemp, rm } from 'node:fs/promises';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

assert.equal(process.argv.length, 3, 'Supply a built Agent executable');
const executable = resolve(process.argv[2]);
assert.ok(existsSync(executable), 'Agent executable missing');
const browserPath = process.env.UI_BROWSER || [
  'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
  'C:/Program Files/Google/Chrome/Application/chrome.exe',
  '/usr/bin/google-chrome', '/usr/bin/chromium', '/usr/bin/chromium-browser',
].find(existsSync);
assert.ok(browserPath, 'Set UI_BROWSER to an installed Chromium executable');
const directory = await mkdtemp(join(process.env.TMPDIR || tmpdir(), 'agent-research-'));
const profile = join(directory, 'browser');
const reply = 'Isolated research fixture response, not live model inference.';
const providerRequests = [];
let blockProvider = false, releaseProvider, liveToolMode = false;
const provider = createServer(async (req, res) => {
  assert.equal(req.url, '/v1/chat/completions');
  let text = ''; for await (const chunk of req) text += chunk;
  const payload = JSON.parse(text);
  providerRequests.push(payload);
  if (liveToolMode && payload.messages.at(-1).role === 'user') {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({choices:[{message:{role:'assistant',content:null,tool_calls:[{id:'live-public-page',type:'function',function:{name:'web_fetch',arguments:'{"url":"https://example.com/"}'}}]},finish_reason:'tool_calls'}]}));
    return;
  }
  if (blockProvider) await new Promise(resolve => { releaseProvider = resolve; });
  if (res.destroyed) return;
  res.writeHead(200, { 'Content-Type': 'application/json' });
  res.end(JSON.stringify({ choices: [{ message: { role: 'assistant', content: reply }, finish_reason: 'stop' }], usage: { prompt_tokens: 20, completion_tokens: 10, total_tokens: 30 } }));
});
await new Promise(resolve => provider.listen(0, '127.0.0.1', resolve));
const probe = createServer();
await new Promise(resolve => probe.listen(0, '127.0.0.1', resolve));
const port = probe.address().port;
await new Promise(resolve => probe.close(resolve));
const origin = 'http://127.0.0.1:' + port;
let server, browser, socket, nextID = 0;
const pending = new Map(), runtimeErrors = [];
async function until(fn, message, timeout = 20000) {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    if (await fn()) return;
    await new Promise(resolve => setTimeout(resolve, 50));
  }
  throw new Error(message);
}
async function stop(child) {
  if (!child || child.exitCode !== null) return;
  await new Promise(resolve => { child.once('exit', resolve); child.kill(); });
}
function cdp(method, params = {}) {
  return new Promise((resolve, reject) => {
    const id = ++nextID;
    const timer = setTimeout(() => { pending.delete(id); reject(new Error('CDP timeout: ' + method)); }, 20000);
    pending.set(id, { resolve, reject, timer }); socket.send(JSON.stringify({ id, method, params }));
  });
}
async function js(expression) {
  const result = await cdp('Runtime.evaluate', { expression: '(async () => { return ' + expression + '; })()', awaitPromise: true, returnByValue: true });
  if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description || result.exceptionDetails.text);
  return result.result.value;
}
const eventual = (expression, message) => until(() => js(`(() => { try { return (${expression}); } catch { return false; } })()`), message);
const click = selector => js(`document.querySelector(${JSON.stringify(selector)}).click()`);
const api = (path, body, method = 'POST') => js(`fetch(${JSON.stringify(path)}, {method:${JSON.stringify(method)},headers:{'Content-Type':'application/json'},${method === 'GET' ? '' : 'body:JSON.stringify(' + JSON.stringify(body) + '),'}cache:'no-store'}).then(async r=>({status:r.status,cache:r.headers.get('Cache-Control'),body:await r.json()}))`);
async function compose(content, research = true) {
  await eventual("!document.querySelector('#send-button').disabled", 'Composer did not become ready');
  await js(`(() => { document.querySelector('#message-input').value=${JSON.stringify(content)}; const toggle=document.querySelector('#research-toggle'); toggle.checked=${research}; toggle.dispatchEvent(new Event('change',{bubbles:true})); document.querySelector('#chat-form').requestSubmit(); })()`);
}
const pass = message => console.log('PASS ' + message);
try {
  server = spawn(executable, [], {
    env: { ...process.env, PORT: String(port), TZ: 'UTC', APP_DATA_DIR: join(directory, 'data'), SIWC_DATA_DIR: join(directory, 'data'),
      LLM_BASE_URL: 'http://127.0.0.1:' + provider.address().port + '/v1', LLM_MODEL: 'fixture-model', LLM_API_KEY: '', BRAVE_SEARCH_API_KEY: '' },
    stdio: 'ignore',
  });
  await until(async () => { try { return (await fetch(origin + '/healthz')).ok; } catch { return false; } }, 'Agent did not start');
  browser = spawnTestBrowser(browserPath, ['--headless=new', '--disable-gpu', '--no-first-run', '--no-default-browser-check', '--disable-extensions', '--remote-debugging-port=0', '--user-data-dir=' + profile, 'about:blank'], { stdio: 'ignore' });
  const portText = await waitForTestBrowser(browser, profile);
  const targets = await (await fetch('http://127.0.0.1:' + portText.split('\n')[0] + '/json/list')).json();
  socket = new WebSocket(targets.find(t => t.type === 'page').webSocketDebuggerUrl);
  await new Promise((resolve, reject) => { socket.onopen = resolve; socket.onerror = reject; });
  socket.onmessage = event => {
    const data = JSON.parse(event.data);
    if (data.method === 'Runtime.exceptionThrown') runtimeErrors.push(data.params.exceptionDetails.exception?.description || data.params.exceptionDetails.text);
    const job = pending.get(data.id); if (!job) return;
    pending.delete(data.id); clearTimeout(job.timer);
    if (data.error) job.reject(new Error(data.error.message)); else job.resolve(data.result);
  };
  await cdp('Runtime.enable'); await cdp('Page.enable');
  await cdp('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false });
  await cdp('Page.navigate', { url: origin });
  await eventual("!!document.querySelector('#account-form')", 'Login page missing');
  assert.equal((await api('/api/auth/register', { username: 'research-browser', password: 'synthetic-research-only' })).status, 201);
  await cdp('Page.reload');
  await eventual("document.querySelector('#model-select')?.value==='fixture-model' && !document.querySelector('#chat-app').hidden", 'Authenticated model selection missing');
  assert.ok(await js("!!document.querySelector('#research-toggle')"), 'Research requires an explicit opt-in control');
  assert.equal(await js("document.querySelector('#research-toggle').checked"), false);
  const config = await api('/api/research', null, 'GET');
  assert.equal(config.status, 200); assert.equal(config.cache, 'no-store');
  assert.equal(config.body.search_available, false, 'Fixture does not configure a search key');
  pass('Explicit research opt-in defaults off; unconfigured search is reported honestly');

  await js(`(() => {
    const original = window.fetch;
    window.researchRequests = [];
    window.fetch = function(path, init) {
      window.researchRequests.push({path,method:init?.method || 'GET'});
      return original.call(this,path,init);
    };
  })()`);
  await compose('Search for a public fixture topic.');
  await eventual("!document.querySelector('#send-button').disabled && document.querySelector('#notice').textContent.includes('Brave Search')", 'Unconfigured web search did not explain the missing key');
  assert.equal(providerRequests.length, 0, 'An unconfigured opt-in must not fall back to ordinary chat or legacy research');
  assert.equal(await js("document.querySelector('#message-input').value"), 'Search for a public fixture topic.');
  const network = await js("window.researchRequests.filter(r=>r.method==='POST')");
  assert.deepEqual(network,[{path:'/api/research/tasks?mode=search',method:'POST'}]);
  assert.equal(await js("document.querySelector('#research-consent').hidden"),true);
  pass('Unconfigured opt-in uses only the search route and preserves the draft without sending a model or Brave request');

  await compose('Answer this without external research.', false);
  await eventual("!document.querySelector('#send-button').disabled && document.querySelector('#messages').textContent.includes('Isolated research fixture response')", 'Ordinary chat did not answer');
  assert.equal(providerRequests.length, 1); assert.ok(!providerRequests[0].tools?.length, 'Ordinary chat does not provide model tools');
  await click('#settings-button');
  await eventual("document.querySelector('#permissions-status').textContent.includes('No saved')",'A new account should have no saved search permissions');
  await click('#back-to-chat');
  pass('Ordinary chat is unchanged and Settings reads an authoritative empty grant list');

  // Exercise approval matching and ownership through the production HTTP router.
  const immutable = { messages: [{ role: 'user', content: 'Public task https://example.com' }], model: 'fixture-model', conversation_id: '', run_id: 'a2222222-2222-4222-8222-222222222222', omitted_messages: 0 };
  const created = await api('/api/research/tasks', immutable);
  assert.equal(created.status, 201);
  const taskID = created.body.task.id;
  const beforeSecurity = providerRequests.length;
  const unapproved = await api('/api/chat', { ...immutable, research_task_id: taskID });
  assert.ok(unapproved.status >= 400); assert.equal(providerRequests.length, beforeSecurity);
  const stranger = await fetch(origin + '/api/auth/register', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username: 'research-stranger', password: 'synthetic-stranger-only' }) });
  assert.equal(stranger.status, 201);
  const cookie = stranger.headers.get('set-cookie').split(';')[0];
  for (const [suffix, method] of [['', 'GET'], ['/approve', 'POST'], ['/stop', 'POST'], ['/revoke', 'POST']]) {
    const foreign = await fetch(origin + '/api/research/tasks/' + taskID + suffix, { method, headers: { Cookie: cookie, 'Content-Type': 'application/json' }, ...(method === 'POST' ? { body: '{}' } : {}) });
    assert.equal(foreign.status, 404, 'Foreign task access must look missing: ' + suffix);
  }
  assert.equal((await api('/api/research/tasks/' + taskID + '/approve', {})).status, 200);
  const changed = await api('/api/chat', { ...immutable, messages: [{ role: 'user', content: 'Changed task must not reuse consent' }], research_task_id: taskID });
  assert.ok(changed.status >= 400); assert.equal(providerRequests.length, beforeSecurity);
  const authorized = await api('/api/chat', { ...immutable, research_task_id: taskID });
  assert.equal(authorized.status, 200); assert.equal(providerRequests.length, beforeSecurity + 1);
  const replay = await api('/api/chat', { ...immutable, research_task_id: taskID });
  assert.ok(replay.status >= 400); assert.equal(providerRequests.length, beforeSecurity + 1);
  pass('Real router enforces approval, immutable task binding, single-use grants and user isolation');

  if (process.env.RESEARCH_WEB_LIVE === '1') {
    // Public-page retrieval remains a separate, explicit legacy API capability.
    // The web sender must never fall back to it or grant it via search consent.
    const beforeLive = providerRequests.length;
    const liveRequest = {...immutable,run_id:'a3333333-3333-4333-8333-333333333333',messages:[{role:'user',content:'Read the public page https://example.com/ and explain its purpose.'}]};
    const liveTask = (await api('/api/research/tasks', liveRequest)).body.task;
    assert.equal((await api('/api/research/tasks/' + liveTask.id + '/approve', {})).status, 200);
    liveToolMode = true;
    assert.equal((await api('/api/chat', {...liveRequest,research_task_id:liveTask.id})).status, 200);
    liveToolMode = false;
    assert.equal(providerRequests.length, beforeLive + 2, 'A tool call must be followed by model synthesis');
    const continuation = providerRequests.at(-1).messages.at(-1);
    assert.equal(continuation.role, 'tool');
    const page = JSON.parse(continuation.content);
    assert.equal(page.url, 'https://example.com/');
    assert.match(page.title, /Example Domain/); assert.match(page.content, /documentation/);
    const liveTrace = await api('/api/runs/' + liveRequest.run_id, null, 'GET');
    assert.equal(liveTrace.body.run.tool_calls.length, 1);
    assert.equal(liveTrace.body.run.tool_calls[0].state, 'completed');
    assert.equal(liveTrace.body.run.model_calls.length, 2);
    pass('Explicit opt-in live HTTPS retrieval still works through the separate legacy API (model remains a fixture)');
  }

  // Preserve real-server cancellation during an already dispatched model call,
  // separately from cancellation while a search awaits user consent.
  for (const action of ['stop', 'revoke']) {
    const request = {...immutable,run_id:action==='stop'?'a4444444-4444-4444-8444-444444444444':'a5555555-5555-4555-8555-555555555555'};
    const {id} = (await api('/api/research/tasks', request)).body.task;
    assert.equal((await api('/api/research/tasks/' + id + '/approve', {})).status, 200);
    blockProvider = true; releaseProvider = null;
    await js(`(() => {window.blockedChat=fetch('/api/chat',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(${JSON.stringify({...request,research_task_id:id})})}).then(r=>r.status);return true;})()`);
    await until(() => !!releaseProvider, 'Provider was not entered');
    const count = providerRequests.length;
    const result = await api('/api/research/tasks/' + id + '/' + action, {});
    assert.equal(result.body.task.status, action === 'stop' ? 'cancelled' : 'revoked');
    const task = await api('/api/research/tasks/' + id, null, 'GET');
    assert.equal(task.body.task.status, result.body.task.status);
    assert.ok(await js('window.blockedChat') >= 400);
    releaseProvider(); releaseProvider = null; blockProvider = false;
    assert.equal(providerRequests.length, count, 'Stopped/revoked tasks must not make another model request');
  }
  pass('Real router Stop and Revoke cancel blocked tasks without starting another model call');
  assert.deepEqual(runtimeErrors, []);
  console.log('PASS production research consent integration (isolated model fixture; no live inference/search)');
} finally {
  if (releaseProvider) releaseProvider();
  if (socket) socket.close();
  for (const job of pending.values()) { clearTimeout(job.timer); job.reject(new Error('Browser closed')); }
  pending.clear();
  await stopTestBrowser(browser); await stop(server);
  provider.closeAllConnections(); await new Promise(resolve => provider.close(resolve));
  await rm(directory, { recursive: true, force: true, maxRetries: 20, retryDelay: 200 });
}
