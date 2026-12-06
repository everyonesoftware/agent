// Dependency-free browser regression test for the actual embedded production page.
// Run with Node 22+ and UI_BROWSER pointing to a Chromium executable.
// All API data is confined to this local test server, never production storage.
import assert from 'node:assert/strict';
import './codex-connection-ui.mjs';
import './compact-chatgpt-ui.mjs';
import { spawnTestBrowser, waitForTestBrowser, stopTestBrowser } from './browser-launcher.mjs';
import { inspectRun } from './inspect-run.mjs';
import { existsSync } from 'node:fs';
import { readFile, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../', import.meta.url));
const browserPath = process.env.UI_BROWSER || [
  'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
  'C:/Program Files/Google/Chrome/Application/chrome.exe',
  '/usr/bin/google-chrome', '/usr/bin/chromium', '/usr/bin/chromium-browser',
].find(existsSync);
assert.ok(browserPath, 'Set UI_BROWSER to an installed Chromium executable');
const htmlSource = await readFile(join(root, 'page.go'), 'utf8');
const html = htmlSource.slice(htmlSource.indexOf('`') + 1, htmlSource.lastIndexOf('`')).replaceAll('{{APP_VERSION}}', '42');
const profile = await mkdtemp(join(process.env.TMPDIR || tmpdir(), 'agent-ui-'));
let authenticated = false;
let authCheckGate = null;
let authCheckStarted = 0;
let authCheckNetworkFailure = false;
let authFailure = true;
let listFailure = false;
let loadFailure = false;
let chatFailure = false;
let chatErrorAction = 'manage_usage';
let logoutFailure = false;
let passwordFailure = false;
let chatDelay = 0;
let prepareChatGate = null;
let chatReplyGate = null;
let loadDelay = 0;
let activeProfile = 'p1';
let profileFailure = false;
let disconnectFailure = false;
let connectionStatusFailure = false;
let configuredLocalURL = 'http://127.0.0.1:8182';
let profilesFailure = false;
let modelsFailure = false;
let connectionDelay = 0;
let authorizationFailure = false;
let authorizationDelay = 0;
let authorizationAutoApprove = true;
function approveDevice(id) {
  const target=providerProfiles.find(p=>p.id===id), record=usageRecords.get(id);
  Object.assign(target,{connected:true,oauth_selected:true,plan_usage_enabled:true,registration_pending:false});
  Object.assign(record,{state:'connected',identity:{email:target.email || 'fixture@example.com',plan_type:'Fixture plan'},snapshot:{fetched_at:Math.floor(Date.now()/1000),stale:false,windows:[{id:'custom',label:'Custom quota window',used_percent:32,window_minutes:180,reset_at:1900000000}]}});
  delete record.login; activeProfile=id;
}
let modelsDelay = 0;
let remoteRevoked = true;
let runReadFailure = false;
const runs = new Map();
function fixtureRun(id, state = 'completed', messages = [{role:'user',content:'Plan a quiet week.'}]) {
  return {
    id, state, conversation_id:'one', started_at:'2026-11-11T18:00:00-08:00',
    finished_at:state === 'running' ? '' : '2026-11-11T18:00:02.400-08:00', duration_ms:2400,
    provider:'Isolated fixture provider', model:'test-one', retries:0, http_status:state==='failed'?429:200,
    context:{current_date:'2026-11-11', timezone:'America/Los_Angeles', utc_offset:'-08:00', instructions_version:'baseline-v1',
      instructions:'Missing knowledge is not evidence that an event has not happened. No live retrieval is available.',
      messages:[{role:'system',content:'Current date: 2026-11-11. No tools available.'},...messages], omitted_messages:0, tools:[]},
    events:[{name:'Context prepared',detail:'Server-supplied date and baseline instructions.',at:'2026-11-11T18:00:00-08:00',state:'completed'},
      {name:state==='failed'?'Provider failed':state==='running'?'Waiting for response':'Response received',detail:'Fixture event only.',at:'2026-11-11T18:00:02.400-08:00',state:state==='failed'?'failed':state==='running'?'running':'completed'}],
    ...(state === 'completed' ? {timings:[{stage:'search_permission',offset_ms:200,duration_ms:700,state:'completed'},
      {stage:'codex_turn_setup',offset_ms:900,duration_ms:0,state:'completed'},
      {stage:'codex_model_wait',offset_ms:900,duration_ms:5,state:'completed'},
      {stage:'web_search',offset_ms:905,duration_ms:0,state:'completed'},
      {stage:'brave_headers',offset_ms:905,duration_ms:0,state:'failed'},
      {stage:'codex_tool_result',offset_ms:905,duration_ms:0,state:'completed'},
      {stage:'codex_tool_write',offset_ms:905,duration_ms:1,state:'completed'},
      {stage:'codex_first_answer',offset_ms:906,duration_ms:1000,state:'completed'},
      {stage:'codex_answer_completion',offset_ms:1906,duration_ms:300,state:'completed'},
      {stage:'codex_tool_result',offset_ms:2207,duration_ms:0,state:'failed'},
      {stage:'codex_after_tool_wait',offset_ms:2208,duration_ms:80,state:'failed'}]} : {}),
    request:{model:'test-one',messages:[{role:'system',content:'Current date: 2026-11-11.'},...messages]},
    response:state==='running'?undefined:{text:'<script>window.traceExecuted=true</script> <img src=x onerror=alert(1)>'},
    error:state==='failed'?'Fixture provider failure.':undefined,
    request_truncated:false,response_truncated:false,
  };
}
runs.set('history-run', fixtureRun('history-run'));
const providerProfiles = [
  { id: 'p1', label: 'Personal', email: 'personal@example.com', connected: true, plan_usage_enabled: true, oauth_selected: true },
  { id: 'p2', label: 'Other', email: 'other@example.com', connected: true, plan_usage_enabled: true, oauth_selected: true },
];
const calls = [];
let usageAvailable = true, usageDelay = 0, usageMutationDelay = 0, usageRefreshFailure = false, usageStatusFailure = false, devicePollGate = null;
const usageRecords = new Map();
let resetRequestGate, resetFailure = false;
const usageStatus = id => structuredClone(usageRecords.get(id) || {profile_id:id,available:usageAvailable,state:usageAvailable?(providerProfiles.find(p=>p.id===id)?.connected?'connected':'disconnected'):'unavailable',connection_id:'',identity_match:'unverified'});

let conversations = [
  { id: 'one', title: 'A quieter week', updated_at: Math.floor(Date.now() / 1000) },
  { id: 'two', title: 'Dinner ideas', updated_at: Math.floor(Date.now() / 1000) - 86400 },
  { id: 'unsafe', title: '<img src=x onerror=alert(1)>', updated_at: 1 },
];
const history = new Map([
  ['one', [{ role: 'user', content: 'Plan a quiet week.' }, { role: 'assistant', content: 'Leave two evenings open.', run_id:'history-run' }]],
  ['two', [{ role: 'user', content: 'Suggest dinner.' }, { role: 'assistant', content: 'Try rice and roasted vegetables.' }]],
  ['unsafe', [{ role: 'assistant', content: '<script>window.unexpectedExecution=true</script>' }]],
]);
const server = createServer(async (req, res) => {
  const url = new URL(req.url, 'http://localhost');
  const call = { path: url.pathname, method: req.method, query: url.search };
  calls.push(call);
  const json = (status, body) => { call.status = status; res.writeHead(status, { 'Content-Type': 'application/json' }); res.end(JSON.stringify(body)); };
  if (url.pathname === '/') { res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' }); res.end(html); return; }
  const assetType = { '/daemon-themes.css': 'text/css', '/daemon-appearance.js': 'text/javascript' }[url.pathname]
    || (/^\/icons\/(?:agent|daemon-[a-z-]+)\.svg$/.test(url.pathname) ? 'image/svg+xml' : null);
  if (assetType) { res.writeHead(200, { 'Content-Type': assetType }); res.end(await readFile(new URL('../pwa' + url.pathname, import.meta.url))); return; }
  if (url.pathname === '/favicon.ico') { res.writeHead(204); res.end(); return; }
  if (['/api/auth/login', '/api/auth/register'].includes(url.pathname)) {
    // Drain but never record credentials, even though test values are synthetic.
    for await (const _ of req) {}
    if (authFailure) { json(401, { error: 'Test sign-in rejected. Please try again.' }); return; }
    authenticated = true; json(200, { id: 'demo-user', username: 'Browser Test' }); return;
  }
  if (url.pathname === '/api/auth/me') {
    authCheckStarted++;
    if (authCheckGate) await authCheckGate;
    if (authCheckNetworkFailure) { res.destroy(); return; }
    json(authenticated ? 200 : 401, authenticated ? { id: 'demo-user', username: 'Browser Test' } : { error: 'Sign in to continue.' }); return;
  }
  if (!authenticated) { json(401, { error: 'Sign in to continue.' }); return; }
  if (url.pathname === '/api/research/settings') {
    json(200, {settings:{configured:false,provider:'Brave Search',key_suffix:'',revision:'',verified_at:'',last_checked_at:'',status:'not_configured'}}); return;
  }
  if (url.pathname === '/api/auth/password') {
    for await (const _ of req) {}
    json(passwordFailure ? 401 : 200, passwordFailure ? { error: 'Current password is incorrect.' } : { password_changed: true }); return;
  }
  if (url.pathname === '/api/auth/logout') {
    if (logoutFailure) { json(500, { error: 'Test sign-out failure.' }); return; }
    authenticated = false; json(200, {}); return;
  }
  if (url.pathname === '/auth/start') {
    let text = ''; for await (const chunk of req) text += chunk;
    const payload = text ? JSON.parse(text) : {};
    if (req.method !== 'POST') { json(405, { error: 'Use POST.' }); return; }
    call.payload = { keys: Object.keys(payload), expected_active_profile_id: payload.expected_active_profile_id };
    if ('password' in payload) { json(400, { error: 'Authorization must not submit an Agent password.' }); return; }
    await new Promise(resolve => setTimeout(resolve, authorizationDelay));
    if (authorizationFailure) { json(503, { error: 'Test authorization start unavailable.' }); return; }
    let target = providerProfiles.find(p => p.id === (url.searchParams.get('profile_id') || activeProfile));
    if (url.searchParams.get('mode') === 'add') { target = { id: 'p3', label: 'Added', email: 'added@example.com',registration_pending:true }; providerProfiles.push(target); }
    if (!target) { target={id:'first',label:'First account',registration_pending:true}; providerProfiles.push(target); }
    const login={profile_id:target.id,connection_id:'u-'+target.id,login_id:'login-'+target.id,verification_url:'https://auth.openai.com/codex/device',user_code:'TEST-CODE',expires_at:Math.floor(Date.now()/1000)+600};
    usageRecords.set(target.id,{profile_id:target.id,available:true,state:'pending',connection_id:login.connection_id,login});
    json(200,login);
    if(authorizationAutoApprove) setTimeout(()=>approveDevice(target.id),50);
    return;
  }
  if (url.pathname === '/api/auth/status') {
    await new Promise(resolve => setTimeout(resolve, connectionDelay));
    const selected = providerProfiles.find(p => p.id === activeProfile);
    json(connectionStatusFailure ? 503 : 200, connectionStatusFailure ? { error: 'Fixture status unavailable' } : { connected: selected?.connected || false, oauth_selected: selected?.oauth_selected || false, plan_usage_enabled: selected?.plan_usage_enabled || false, local_url: configuredLocalURL }); return;
  }
  if (url.pathname === '/api/auth/profiles') { json(profilesFailure ? 503 : 200, profilesFailure ? { error: 'Fixture profiles unavailable' } : { active_profile_id: activeProfile, profiles: providerProfiles }); return; }
  if (url.pathname === '/api/auth/profiles/active') {
    let text = ''; for await (const chunk of req) text += chunk;
    const payload = JSON.parse(text);
    if (payload.password !== 'synthetic-test-only') { json(401, { error: 'Agent password is incorrect.' }); return; }
    if (profileFailure) { json(500, { error: 'Test profile change failed.' }); return; }
    activeProfile = payload.profile_id;
    json(200, {}); return;
  }
  if (url.pathname === '/api/auth/disconnect') {
    let text = ''; for await (const chunk of req) text += chunk;
    const payload = text ? JSON.parse(text) : {};
    call.payload = { profile_id: payload.profile_id };
    if (payload.password !== 'synthetic-test-only') { json(401, { error: 'Agent password is incorrect.' }); return; }
    if (call.payload.profile_id !== activeProfile) { json(409, { error: 'Active account changed.' }); return; }
    if (!disconnectFailure) { const selected = providerProfiles.find(p => p.id === activeProfile); if (selected) Object.assign(selected, { connected: false, oauth_selected: false, plan_usage_enabled: false }); usageRecords.delete(activeProfile); }
    json(disconnectFailure ? 500 : 200, disconnectFailure ? { error: 'Test disconnect failure.' } : { remote_revocation_confirmed: remoteRevoked }); return;
  }
  if (url.pathname === '/api/usage/resets/consume') {
    let text = ''; for await (const chunk of req) text += chunk;
    const payload = call.payload = JSON.parse(text);
    const record = usageRecords.get(payload.profile_id);
    const next = record?.resets?.next;
    if (payload.profile_id !== activeProfile || payload.connection_id !== record?.connection_id || !next || payload.credit_id !== next.credit_id ||
        payload.confirmed_count !== record.resets.available_count || payload.confirmed_expires_at !== next.expires_at ||
        (next.pending_attempt_id && payload.attempt_id !== next.pending_attempt_id)) {
      json(409, {error:'The reset target changed.'}); return;
    }
    if (resetRequestGate) await resetRequestGate;
    if (resetFailure === 'pending') {
      record.resets = {...record.resets, next:{...next,pending_attempt_id:payload.attempt_id}};
      json(503, {error:'Reset result unavailable.'}); return;
    }
    if (resetFailure === 'nothingToReset' || resetFailure === 'noCredit') {
      const {pending_attempt_id, ...unreserved} = next;
      record.resets = {...record.resets, next:unreserved};
      json(200, {outcome:resetFailure, status:record}); return;
    }
    const previous = record.resets;
    record.resets = {...previous, available_count:0, expirations:[], next:undefined,
      history:[...previous.history, {kind:'used', at:Math.floor(Date.now()/1000)}]};
    json(200, {outcome:'reset', status:record}); return;
  }
  if (url.pathname.startsWith('/api/usage/')) {
    const action = url.pathname.split('/').pop();
    if (!['status','refresh','cancel'].includes(action)) { json(404,{error:'Only the unified ChatGPT connection is available.'}); return; }
    let payload = {};
    if (req.method === 'POST') { let text=''; for await (const chunk of req) text+=chunk; payload=JSON.parse(text); }
    const id = payload.profile_id || url.searchParams.get('profile_id');
    call.payload = {...payload}; delete call.payload.password; call.payloadKeys=Object.keys(payload);
    if (action !== 'status') await new Promise(r=>setTimeout(r,usageMutationDelay));
    if (action === 'status' && usageStatusFailure) { json(503,{error:'Fixture usage status unavailable.'}); return; }
    if (action === 'status') { const result=usageStatus(id); if (url.searchParams.has('connection_id') && devicePollGate) await devicePollGate; await new Promise(r=>setTimeout(r,usageDelay)); json(200,result); return; }
    if (id !== activeProfile && action!=='cancel') { json(409,{error:'Active account changed.'}); return; }
    const record=usageStatus(id);
    if ((payload.expected_connection_id ?? payload.connection_id) !== record.connection_id) { json(409,{error:'Usage connection changed.'}); return; }

    if (action === 'cancel') { assert.equal(payload.login_id,record.login.login_id); Object.assign(record,{state:'disconnected',connection_id:''}); delete record.login; }
    if (action === 'refresh' && !usageRefreshFailure) record.snapshot = {fetched_at:Math.floor(Date.now()/1000),stale:false,windows:[{id:'custom',label:'Custom quota window',used_percent:32,window_minutes:180,reset_at:1900000000}]};
    if (action === 'refresh' && usageRefreshFailure) { Object.assign(record,{error:'Fixture usage refresh failed.',snapshot:{...record.snapshot,stale:true}}); usageRecords.set(id,record); json(200,record); return; }
    if (action === 'refresh') delete record.error;

    usageRecords.set(id,record); json(200,record); return;
  }
  if (url.pathname === '/api/models') {
    await new Promise(resolve => setTimeout(resolve, modelsDelay));
    json(modelsFailure ? 503 : 200, modelsFailure ? { error: 'Fixture models unavailable' } : { models: [{ id: 'test-one', name: 'Test model one' }, { id: 'test-two', name: 'Test model two' }] }); return;
  }
  if (url.pathname.startsWith('/api/runs/')) {
    const run = runs.get(decodeURIComponent(url.pathname.split('/').pop()));
    json(runReadFailure ? 503 : run ? 200 : 404, runReadFailure ? {error:'Trace read failed.'} : run ? {run} : {error:'Run not found.'}); return;
  }
  if (url.pathname === '/api/conversations') {
    json(listFailure ? 500 : 200, listFailure ? { error: 'Test history unavailable.' } : { conversations }); return;
  }
  if (url.pathname.startsWith('/api/conversations/')) {
    const snapshotFailure = loadFailure;
    await new Promise(resolve => setTimeout(resolve, loadDelay));
    json(snapshotFailure ? 500 : 200, snapshotFailure ? { error: 'Test load failure.' } : { messages: history.get(decodeURIComponent(url.pathname.split('/').pop())) || [] }); return;
  }
  if (url.pathname === '/api/research/tasks' && req.method === 'POST') {
    let text = ''; for await (const chunk of req) text += chunk;
    call.payload = JSON.parse(text);
    if (url.search !== '?mode=auto') { json(400,{error:'Expected automatic preparation.'}); return; }
    if (prepareChatGate) await prepareChatGate;
    json(200,{task:null}); return;
  }
  if (url.pathname === '/api/chat') {
    let text = ''; for await (const chunk of req) text += chunk;
    const payload = JSON.parse(text);
    call.payload = payload;
    if (payload.run_id) runs.set(payload.run_id, fixtureRun(payload.run_id, 'running', payload.messages));
    if (chatReplyGate) await chatReplyGate;
    await new Promise(resolve => setTimeout(resolve, chatDelay));
    if (payload.run_id) runs.set(payload.run_id, fixtureRun(payload.run_id, chatFailure ? 'failed' : 'completed', payload.messages));
    if (chatFailure) { json(429, { error: 'Test plan allowance reached.', action: chatErrorAction, run_id:payload.run_id }); return; }
    const id = payload.conversation_id || 'created';
    const message = payload.messages.at(-1);
    const reply = 'A real UI response from the isolated test fixture.\n\n## A formatted reply\n\nKeep **two evenings** open.\n\n'
      + '| Goal | Source | Why start there |\n|---|---|---|\n'
      + '| Use AI in everyday work | [Google AI Essentials](https://example.com/) | Beginner-friendly practice with prompting, productivity, and responsible use. |\n'
      + '| Understand how AI works without coding | Elements of AI | A plain-language introduction to what AI can and can’t do. |\n'
      + '| Build an app with an AI model | Hugging Face Learn | Hands-on courses for working with open-source tools. |\n'
      + '| Learn machine learning from the ground up | Machine Learning Crash Course | Interactive exercises on core concepts like classification and evaluation. |\n'
      + '| Train deep learning models in Python | fast.ai | A project-first course for people who already know some Python. |';
    history.set(id, [...(history.get(id) || []), message, { role: 'assistant', content: reply, run_id:payload.run_id }]);
    if (!conversations.some(item => item.id === id)) conversations.unshift({ id, title: message.content, updated_at: Math.floor(Date.now() / 1000) });
    json(200, { reply, conversation_id: id, run_id:payload.run_id }); return;
  }
  json(404, { error: 'Unexpected test endpoint: ' + url.pathname });
});
await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
const origin = 'http://127.0.0.1:' + server.address().port;
const child = spawnTestBrowser(browserPath, ['--headless=new', '--disable-gpu', '--no-first-run', '--no-default-browser-check', '--disable-extensions', '--remote-debugging-port=0', '--user-data-dir=' + profile, 'about:blank'], { stdio: 'ignore' });
let socket;
let nextId = 0;
const pending = new Map();
const runtimeErrors = [];
async function until(fn, message, timeout = 10000) {
  const start = Date.now();
  while (Date.now() - start < timeout) {
    const result = await fn();
    if (result) return result;
    await new Promise(resolve => setTimeout(resolve, 40));
  }
  throw new Error(message);
}
function cdp(method, params = {}) {
  return new Promise((resolve, reject) => {
    const id = ++nextId;
    const timer = setTimeout(() => { pending.delete(id); reject(new Error('CDP timeout: ' + method)); }, 10000);
    pending.set(id, { resolve, reject, timer });
    socket.send(JSON.stringify({ id, method, params }));
  });
}
async function js(expression) {
  const result = await cdp('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
  if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description || result.exceptionDetails.text);
  return result.result.value;
}
const click = selector => js(`document.querySelector(${JSON.stringify(selector)}).click()`);
const visible = selector => js(`(() => { const e=document.querySelector(${JSON.stringify(selector)}); return !!e && e.getClientRects().length>0; })()`);
const session = title => js(`Array.from(document.querySelectorAll('#conversation-list button')).find(b=>b.textContent.includes(${JSON.stringify(title)}))?.click()`);
const expectEventually = (expression, message) => until(() => js(`(() => { try { return (${expression}); } catch { return false; } })()`), message);
async function confirmChange(password = 'synthetic-test-only') {
  await expectEventually("document.querySelector('#disconnect-dialog').open && !document.querySelector('#confirm-disconnect').disabled", 'Password confirmation did not open');
  await js(`document.querySelector('#connection-password').value=${JSON.stringify(password)}`);
  await click('#confirm-disconnect');
}
async function changeAccount(id) {
  const pendingRegistration = await js(`document.querySelector('#account-select option[value="${id}"]')?.dataset.registrationPending==='true'`);
  await js(`document.querySelector('#account-select').value=${JSON.stringify(id)};document.querySelector('#account-select').dispatchEvent(new Event('change'))`);
  if (!pendingRegistration) await confirmChange();
}
async function viewport(width, height) {
  await cdp('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 600 });
  // Let responsive media-query handlers settle before clicking mobile controls.
  await js('new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))');
}
async function screenshot(name) {
  if (!process.env.UI_SCREENSHOTS) return;
  await js('new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))');
  const { data } = await cdp('Page.captureScreenshot', { format: 'png' });
  await writeFile(join(process.env.UI_SCREENSHOTS, name + '.png'), Buffer.from(data, 'base64'));
}
async function hover(selector) {
  const { x, y } = await js(`(() => { const r=document.querySelector(${JSON.stringify(selector)}).getBoundingClientRect(); return {x:r.x+r.width/2,y:r.y+r.height/2}; })()`);
  await cdp('Input.dispatchMouseEvent', { type: 'mouseMoved', x, y });
  return {x, y};
}
async function drag(selector, dx, dy) {
  const { x, y } = await hover(selector);
  await cdp('Input.dispatchMouseEvent', { type: 'mousePressed', x, y, button: 'left', buttons: 1, clickCount: 1 });
  await cdp('Input.dispatchMouseEvent', { type: 'mouseMoved', x: x+dx, y: y+dy, buttons: 1 });
  await cdp('Input.dispatchMouseEvent', { type: 'mouseReleased', x: x+dx, y: y+dy, button: 'left', clickCount: 1 });
}
function ok(condition, message) { assert.ok(condition, message); console.log('PASS ' + message); }
try {
  const portText = await waitForTestBrowser(child, profile);
  const port = portText.split('\n')[0];
  const tabs = await (await fetch('http://127.0.0.1:' + port + '/json/list')).json();
  socket = new WebSocket(tabs.find(tab => tab.type === 'page').webSocketDebuggerUrl);
  await new Promise((resolve, reject) => { socket.onopen = resolve; socket.onerror = reject; });
  socket.onmessage = event => {
    const data = JSON.parse(event.data);
    if (data.method === 'Runtime.exceptionThrown') runtimeErrors.push(data.params.exceptionDetails.exception?.description || data.params.exceptionDetails.text);
    if (!data.id) return;
    const job = pending.get(data.id); if (!job) return;
    clearTimeout(job.timer); pending.delete(data.id);
    if (data.error) job.reject(new Error(data.error.message)); else job.resolve(data.result);
  };
  await cdp('Page.enable'); await cdp('Runtime.enable');
  await viewport(1280, 850);
  await cdp('Emulation.setScriptExecutionDisabled', { value: true });
  await cdp('Page.navigate', { url: origin });
  await until(() => visible('#auth-loading'), 'Initial HTML loading state missing');
  ok(!(await visible('#auth-gate')) && !(await visible('#chat-app')), 'Initial HTML hides login and conversation before JavaScript runs');
  await cdp('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-reduced-motion', value: 'reduce' }] });
  ok(await js("getComputedStyle(document.querySelector('.auth-loading-spinner')).animationName==='none'"), 'Loading respects reduced-motion preferences');
  await cdp('Emulation.setEmulatedMedia', { features: [] });
  await cdp('Emulation.setScriptExecutionDisabled', { value: false });
  for (const state of ['signed-in', 'signed-out', 'network-failure']) {
    authenticated = state === 'signed-in';
    authCheckNetworkFailure = state === 'network-failure';
    let release;
    authCheckGate = new Promise(resolve => { release = resolve; });
    const started = authCheckStarted;
    await viewport(state === 'signed-out' ? 390 : 1280, 850);
    await cdp('Page.navigate', { url: origin });
    await until(() => authCheckStarted > started, 'Session check did not start');
    try {
      ok(await visible('#auth-loading'), state + ': neutral loading is visible while session check is pending');
      ok(!(await visible('#auth-gate')) && !(await visible('#chat-app')), state + ': neither login nor conversation flashes before session check completes');
      ok(await js("document.querySelector('#auth-loading [role=status]').textContent.trim()==='Loading Daemon…' && document.querySelector('#auth-loading').getAttribute('aria-busy')==='true' && document.documentElement.scrollWidth===innerWidth"), state + ': accessible loading copy fits the viewport');
      await screenshot('agent-loading-' + state);
    } finally { authCheckGate = null; release(); }
    await until(() => visible(state === 'signed-in' ? '#chat-app' : '#auth-gate'), state + ': session result did not appear');
    ok(!(await visible('#auth-loading')), state + ': loading disappears after session resolution');
    ok(!(await visible(state === 'signed-in' ? '#auth-gate' : '#chat-app')), state + ': only the correct destination appears');
  }
  authenticated = false;
  authCheckNetworkFailure = false;
  await viewport(1280, 850);
  await cdp('Page.navigate', { url: origin });
  await until(() => visible('#auth-gate'), 'Login missing');
  ok(await js("document.title==='Daemon' && document.querySelector('.auth-header .brand').textContent==='Daemon' && document.querySelector('.auth-header .mark').textContent==='' && getComputedStyle(document.querySelector('.auth-header .mark')).backgroundImage.includes('/icons/daemon-fox.svg')"), 'Login uses the Daemon name and default Red fox mark');
  ok(await js("!document.body.textContent.includes('EveryoneAgent') && document.querySelector('#account-mode-label').textContent==='New to Daemon?'"), 'Login copy uses the new display name');
  ok(await js(`['Your personal conversation space', 'Connect your ChatGPT account after signing in.', 'Agent · Your own space'].every(text => !document.querySelector('#auth-gate').textContent.includes(text))`), 'Login omits supplementary header and footer copy');
  ok(await visible('#toggle-password'), 'Quiet entry has password visibility control');
  ok(await js("getComputedStyle(document.documentElement).backgroundColor === 'rgb(36, 32, 31)'"), 'Red fox palette applied');
  await screenshot('agent-login-desktop');
  await click('#toggle-account-mode');
  ok(await js("document.querySelector('#password-input').autocomplete==='new-password' && !document.querySelector('#password-hint').hidden"), 'Account creation preserves password requirements');
  ok(await js("document.querySelector('#auth-intro').textContent==='Create your personal Daemon account.'"), 'Create-account mode uses Daemon branding');
  await click('#toggle-account-mode'); await click('#toggle-password');
  ok(await js("document.querySelector('#password-input').type==='text'"), 'Password visibility toggles');
  await click('#toggle-password');
  // Generated dummy details belong only to this browser fixture.
  await js("document.querySelector('#username-input').value='ui-test';document.querySelector('#password-input').value='synthetic-test-only';document.querySelector('#account-form').requestSubmit()");
  await expectEventually("document.querySelector('#auth-error').textContent.includes('Test sign-in rejected')", 'Login error was not shown');
  ok(await visible('#auth-gate'), 'Rejected sign-in stays in Quiet entry and shows real API error');
  authFailure = false;
  await click('#toggle-account-mode');
  await js("document.querySelector('#username-input').value='ui-test';document.querySelector('#password-input').value='synthetic-test-only';document.querySelector('#account-form').requestSubmit()");
  await expectEventually("!document.querySelector('#chat-app').hidden && document.querySelectorAll('#conversation-list button').length>=3", 'Signed-in history missing');
  ok(calls.some(call => call.path === '/api/auth/register'), 'Create-account form uses the existing registration API');
  ok(await js("document.querySelector('.sidebar .brand').textContent==='Daemon' && getComputedStyle(document.querySelector('.sidebar .mark')).backgroundImage.includes('/icons/daemon-fox.svg') && document.querySelector('#message-input').placeholder==='Message Daemon'"), 'Chat sidebar and composer use Daemon branding');
  const newChatInHeader = `(() => {
    const button = document.querySelector('#new-chat');
    const search = document.querySelector('#conversation-search-toggle');
    if (!search) return false;
    const brand = document.querySelector('#session-sidebar .brand').getBoundingClientRect();
    const sidebar = document.querySelector('#session-sidebar').getBoundingClientRect();
    const target = button.getBoundingClientRect();
    const lens = search.getBoundingClientRect();
    return button.textContent.trim() === '+' && button.getAttribute('aria-label') === 'New conversation' &&
      target.width >= 44 && target.height >= 44 && target.left >= brand.right &&
      Math.abs((target.top + target.bottom) - (brand.top + brand.bottom)) <= 2 &&
      lens.width >= 44 && lens.height >= 44 && lens.left >= target.right && lens.right <= sidebar.right &&
      Math.abs((lens.top + lens.bottom) - (target.top + target.bottom)) <= 2 &&
      search.getAttribute('aria-label') === 'Search conversations' && search.title === 'Search conversations';
  })()`;
  ok(await js(newChatInHeader), 'Desktop sidebar puts Search after the accessible New conversation plus');
  ok(!(await visible('#conversation-search')) && await js("document.querySelector('#conversation-search-toggle').getAttribute('aria-expanded')==='false'"), 'Conversation search starts collapsed');
  const searchIcon = () => js("document.querySelector('#conversation-search-toggle svg').outerHTML");
  const closedIcon = await searchIcon();
  const searchColor = () => js("getComputedStyle(document.querySelector('#conversation-search-toggle')).color");
  const closedColor = await searchColor();
  const fullHistory = await js("document.querySelectorAll('#conversation-list .session').length");
  const searchClosed = `document.querySelector('#conversation-search-toggle').getAttribute('aria-expanded') === 'false' && document.querySelector('#conversation-search').value === '' && document.querySelectorAll('#conversation-list .session').length === ${fullHistory}`;
  const escape = async () => {
    for (const type of ['keyDown', 'keyUp']) await cdp('Input.dispatchKeyEvent',{type,key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  };
  await drag('#conversation-search-toggle', 0, 0);
  await cdp('Input.dispatchMouseEvent',{type:'mouseMoved',x:1,y:1});
  ok(await visible('#conversation-search') && await js(`(() => {
    const trigger = document.querySelector('#conversation-search-toggle');
    const field = document.querySelector('#conversation-search');
    return trigger.getAttribute('aria-expanded') === 'true' && document.getElementById(trigger.getAttribute('aria-controls')).contains(field) &&
      document.activeElement === field && field.getBoundingClientRect().top >= trigger.getBoundingClientRect().bottom;
  })()`), 'Clicking Search reveals and focuses the field below the header');
  ok(await searchIcon() === closedIcon && await searchColor() !== closedColor, 'Expanded Search highlights the same magnifier without swapping icons');
  await cdp('Input.insertText',{text:'dinner'});
  ok(await js("[...document.querySelectorAll('#conversation-list .session-title')].map(el=>el.textContent).join() === 'Dinner ideas'"), 'Session search filters the sidebar');
  await screenshot('agent-sidebar-search-desktop');
  await drag('#conversation-search-toggle', 0, 0);
  ok(!(await visible('#conversation-search')) && await js(`${searchClosed} && document.activeElement.id === 'conversation-search-toggle'`), 'Clicking the same icon closes search, clears the filter and restores focus');
  await cdp('Input.dispatchKeyEvent',{type:'keyDown',key:'Enter',code:'Enter',windowsVirtualKeyCode:13,text:'\r'});
  await cdp('Input.dispatchKeyEvent',{type:'keyUp',key:'Enter',code:'Enter',windowsVirtualKeyCode:13});
  ok(await visible('#conversation-search') && await js("document.activeElement.id==='conversation-search'"), 'Enter on the magnifier opens and focuses Search');
  await cdp('Input.insertText',{text:'nothingmatches'});
  ok(await js("document.querySelector('#conversation-list').textContent.includes('No matching conversations.')"), 'Empty search has feedback');
  await escape();
  ok(!(await visible('#conversation-search')) && await js(`${searchClosed} && document.activeElement.id === 'conversation-search-toggle'`), 'Escape closes Search even with a query and restores the full history');
  await session('A quieter week');
  await expectEventually("document.querySelector('.message.assistant .message-text')?.textContent==='Leave two evenings open.'", 'Conversation layout fixture missing');
  ok(!(await visible('.workspace-header')) && !(await visible('#notice')), 'Saved chats use the full desktop workspace without a title bar or Saved notice');
  ok(await js("document.querySelector('#chat-thread').getBoundingClientRect().top === document.querySelector('.workspace').getBoundingClientRect().top"), 'The desktop thread starts at the top of the workspace');
  await screenshot('agent-sidebar-header-desktop');
  for (const [width, height] of [[390,844],[320,640]]) {
    await viewport(width,height);
    ok(await visible('#sidebar-toggle') && !(await visible('#conversation-title')) && !(await visible('#conversation-save-status')), `Only the navigation control remains in the chat header at ${width}px`);
    await click('#sidebar-toggle');
    ok(await visible('#session-sidebar'), `Conversation history remains reachable at ${width}px`);
    ok(await js(newChatInHeader), `${width}px phone sidebar keeps both actions beside the Agent logo`);
    ok(await js("document.activeElement.id==='new-chat'"), 'Opening the phone menu focuses navigation, not the search textbox');
    await drag('#conversation-search-toggle', 0, 0);
    ok(await visible('#conversation-search') && await js("document.activeElement.id==='conversation-search'"), 'Phone magnifier opens and focuses Search');
    await cdp('Input.insertText',{text:'dinner'});
    if (width === 320) await screenshot('agent-sidebar-search-phone');
    ok(await js(`(() => {
      const field = document.querySelector('#conversation-search');
      const event = new KeyboardEvent('keydown', {key:'Escape', isComposing:true, bubbles:true, cancelable:true});
      return field.dispatchEvent(event) && field.value === 'dinner' && document.activeElement === field;
    })()`) && await visible('#session-sidebar') && await visible('#conversation-search'), 'Escape during text composition leaves phone search and navigation open');
    await escape();
    ok(await visible('#session-sidebar') && !(await visible('#conversation-search')) && await js(`${searchClosed} && document.activeElement.id==='conversation-search-toggle'`), 'First Escape closes Search without closing the phone sidebar');
    if (width === 320) {
      await screenshot('agent-sidebar-header-phone');
      await cdp('Input.dispatchKeyEvent',{type:'keyDown',key:'Tab',code:'Tab',windowsVirtualKeyCode:9,modifiers:8});
      await cdp('Input.dispatchKeyEvent',{type:'keyUp',key:'Tab',code:'Tab',windowsVirtualKeyCode:9,modifiers:8});
      await cdp('Input.dispatchKeyEvent',{type:'keyDown',key:'Enter',code:'Enter',windowsVirtualKeyCode:13,text:'\r'});
      await cdp('Input.dispatchKeyEvent',{type:'keyUp',key:'Enter',code:'Enter',windowsVirtualKeyCode:13});
      ok(await visible('#welcome') && !(await visible('#session-sidebar')), 'Enter on the phone plus starts a new conversation and closes navigation');
    } else {
      await escape();
      ok(!(await visible('#session-sidebar')) && await js("document.activeElement.id==='sidebar-toggle'"), 'Second Escape closes the phone sidebar');
    }
  }
  await viewport(1280,850);
  await session('A quieter week');
  await expectEventually("document.querySelector('.message.assistant .message-text')?.textContent==='Leave two evenings open.'", 'Saved chat reload after starting a conversation failed');
  ok(await js("getComputedStyle(document.querySelector('.message.assistant .sender'),'::before').backgroundImage.includes('/icons/daemon-fox.svg') && getComputedStyle(document.querySelector('.message.assistant .sender'),'::before').content==='\"\"'"), 'Assistant messages use the selected logo without retired e1 text');
  const replyActions = '.message.assistant .sender .inspect-run';
  const copyReply = '.message.assistant .sender .copy-reply';
  ok(await visible(copyReply) && await visible(replyActions) && !(await visible('.message.assistant .message-actions-toggle')), 'Saved replies have direct Copy and Inspect actions instead of a menu');
  for (const [selector,label] of [[copyReply,'Copy response'],[replyActions,'Inspect run']]) {
    await hover(selector);
    const tip = JSON.stringify(selector + ' .reply-tooltip');
    await expectEventually(`(() => {const e=document.querySelector(${tip});return e?.textContent===${JSON.stringify(label)} && getComputedStyle(e).visibility==='visible';})()`, label + ' mouse tooltip did not appear');
  }
  await cdp('Input.dispatchMouseEvent',{type:'mouseMoved',x:1,y:1});
  ok(await js("getComputedStyle(document.querySelector('.inspect-run .reply-tooltip')).visibility==='hidden'"), 'The tooltip disappears when the pointer leaves');
  await cdp('Browser.grantPermissions',{origin,permissions:['clipboardReadWrite','clipboardSanitizedWrite']});
  await drag(copyReply, 0, 0);
  await expectEventually("navigator.clipboard.readText().then(text=>text==='Leave two evenings open.')", 'Copy did not put the saved response on the clipboard');
  ok(await js("document.querySelector('.copy-reply').hasAttribute('data-copied')"), 'Copy confirms success on the response button');
  ok(!(await visible('#run-inspector')), 'Inspector starts closed without taking chat space');
  await viewport(320,640);
  ok(await js("[...document.querySelectorAll('.message.assistant .sender button')].length===2 && [...document.querySelectorAll('.message.assistant .sender button')].every(item=>{const r=item.getBoundingClientRect();return r.width>=44 && r.height>=44 && r.left>=0 && r.right<=innerWidth && item.contains(document.elementFromPoint(r.x+r.width/2,r.y+r.height/2));})"), 'Both direct reply actions are reachable at 320px');
  await js(`document.querySelector(${JSON.stringify(replyActions)}).focus()`);
  await cdp('Input.dispatchKeyEvent',{type:'keyDown',key:'Enter',code:'Enter',text:'\r',windowsVirtualKeyCode:13});
  await cdp('Input.dispatchKeyEvent',{type:'keyUp',key:'Enter',code:'Enter',windowsVirtualKeyCode:13});
  await viewport(1280,850);
  await expectEventually("document.querySelector('#run-inspector')?.textContent.includes('Context prepared')", 'Inspector timeline missing');
  ok(await js("document.querySelector('#run-state').textContent==='Completed'"), 'Inspector shows server-recorded state');
  const timingRows = await js("[...document.querySelectorAll('#run-timing-values dt,#run-timing-values dd')].map(n=>n.textContent)");
  assert.deepEqual(timingRows, [
    'Waiting for search approval', '700 ms · +200 ms',
    'Codex setup through turn-start acknowledgment', '0 ms · +900 ms',
    'Waiting for Codex turn events', '5 ms · +900 ms',
    'Web search tool', '0 ms · +905 ms',
    'Brave request to response headers', '0 ms · +905 ms · Failed',
    'Codex tool result handoff to local queue', '0 ms · +905 ms · Queue accepted',
    'Tool result queue to local Codex pipe write', '1 ms · +905 ms',
    'Local write to first observed answer text', '1.00 s · +906 ms',
    'First observed answer text to turn completion', '300 ms · +1.91 s',
    'Codex tool result handoff to local queue', '0 ms · +2.21 s · Failed',
    'Waiting for next Codex tool call or turn outcome', '80 ms · +2.21 s · Failed',
  ]);
  ok(await visible('#run-copy-timeline'), 'Timeline has a copy icon');
  await cdp('Browser.grantPermissions',{origin,permissions:['clipboardReadWrite','clipboardSanitizedWrite']});
  await drag('#run-copy-timeline', 0, 0);
  await expectEventually("document.querySelector('#run-copy-timeline-status').textContent==='Timeline copied.'", 'Timeline did not copy');
  ok(await js("(() => {const b=document.querySelector('#run-copy-timeline'), plate=getComputedStyle(b,'::before'); return b.hasAttribute('data-copied') && getComputedStyle(b.querySelector('.run-copy-check')).opacity==='1' && plate.width==='24px' && plate.opacity==='1' && b.getBoundingClientRect().width===44;})()"), 'Confirmed copy shows a checkmark on a compact fill without shrinking the target');
  await expectEventually("document.querySelector('#run-copy-timeline .run-copy-check').getAnimations().some(a=>a.effect.getTiming().duration===780)", 'Checkmark did not begin the slow crossfade');
  ok(await js("(() => {const b=document.querySelector('#run-copy-timeline'), animations=[...b.querySelectorAll('.run-copy-glyph,.run-copy-check')].flatMap(n=>n.getAnimations()); if(animations.length!==2)return false; for(const a of animations){a.pause();a.currentTime=390;} const both=[...b.querySelectorAll('.run-copy-glyph,.run-copy-check')].every(n=>{const x=Number(getComputedStyle(n).opacity);return x>0&&x<1;}); for(const a of animations)a.finish(); return both;})()"), 'Both marks are visible midway through the 780 ms crossfade');
  const readInspectorClipboard = async () => (await js('navigator.clipboard.readText()')).replaceAll('\r\n', '\n');
  const timelineCopy = await readInspectorClipboard();
  assert.match(timelineCopy, /^Run Inspector — Timeline\n[\s\S]*Context prepared[\s\S]*0 tools available/);
  assert.match(timelineCopy, /Server timings[\s\S]*Waiting for search approval[\s\S]*700 ms[\s\S]*Web search tool[\s\S]*0 ms[\s\S]*Brave request to response headers[\s\S]*Failed/);
  assert.match(timelineCopy, /Tool result queue to local Codex pipe write[\s\S]*Local write to first observed answer text[\s\S]*First observed answer text to turn completion/);
  assert.doesNotMatch(timelineCopy, /View context|Sanitized response|Plan a quiet week\./);
  await click('#run-tab-context');
  ok(await js("document.querySelector('#run-view-context').textContent.includes('2026-11-11') && document.querySelector('#run-view-context').textContent.includes('America/Los_Angeles') && document.querySelector('#run-view-context').textContent.includes('Missing knowledge')"), 'Context tab exposes server date, timezone, and baseline instructions');
  ok(await visible('#run-copy-context'), 'Context has a Copy button');
  await js("document.querySelector('#run-copy-context').focus()");
  await cdp('Input.dispatchKeyEvent',{type:'keyDown',key:'Enter',code:'Enter',text:'\r',windowsVirtualKeyCode:13});
  await cdp('Input.dispatchKeyEvent',{type:'keyUp',key:'Enter',code:'Enter',windowsVirtualKeyCode:13});
  await expectEventually("document.querySelector('#run-copy-context-status').textContent==='Context copied.'", 'Copy did not write to the clipboard');
  const contextCopy = await readInspectorClipboard();
  assert.match(contextCopy, /Current date: 2026-11-11/);
  assert.match(contextCopy, /Tools: None available/);
  assert.match(contextCopy, /Baseline instructions\n.*Missing knowledge/);
  assert.match(contextCopy, /Memory\n[\s\S]*Messages included in the model context\n[\s\S]*USER\nPlan a quiet week\./);
  assert.doesNotMatch(contextCopy, /<script>|Sanitized response/);
  await js("navigator.clipboard.writeText=async()=>{throw new Error('Fixture clipboard denied')}");
  await click('#run-copy-context');
  await expectEventually("document.querySelector('#run-copy-context-status').textContent.includes('Could not copy')", 'Clipboard failure is disclosed');
  ok(await js("!document.querySelector('#run-copy-context').hasAttribute('data-copied')"), 'A failed copy does not show success');
  await js('delete navigator.clipboard.writeText');
  await viewport(320,640);
  ok(await js("(() => {const b=document.querySelector('#run-copy-context').getBoundingClientRect(), p=document.querySelector('#run-view-context').getBoundingClientRect();return b.right<=p.right && Math.abs(b.right-p.right)<2 && b.height>=44;})()"), 'Copy stays at the top right with a touch-sized target');
  await viewport(1280,850);
  await click('#run-tab-model');
  ok(!(await visible('#run-copy-context')), 'Copy context is not offered from the Model call tab');
  ok(await js("Array.from(document.querySelectorAll('.run-panel-copy')).length===3 && Array.from(document.querySelectorAll('.run-panel-copy')).every(b=>b.textContent.trim()==='' && b.getAttribute('aria-label') && b.querySelector('svg[aria-hidden=true]'))"), 'All three copy controls are icon-only with accessible names');
  await cdp('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:'reduce'}]});
  await drag('#run-copy-model', 0, 0);
  await expectEventually("document.querySelector('#run-copy-model-status').textContent==='Model call copied.'", 'Model call did not copy');
  ok(await js("(() => {const b=document.querySelector('#run-copy-model');return b.hasAttribute('data-copied')&&getComputedStyle(b.querySelector('.run-copy-check')).transitionDuration==='0s';})()"), 'Reduced motion keeps the checkmark and removes its transition');
  await expectEventually("!document.querySelector('#run-copy-model').hasAttribute('data-copied')", 'Reduced-motion checkmark did not reset');
  await cdp('Emulation.setEmulatedMedia',{features:[]});
  const modelCopy = await readInspectorClipboard();
  assert.match(modelCopy, /^Run Inspector — Model call\n[\s\S]*Provider:[\s\S]*Sanitized request\n[\s\S]*Plan a quiet week\.[\s\S]*Sanitized response\n[\s\S]*<script>/);
  assert.doesNotMatch(modelCopy, /Messages included in the model context|Context prepared/);
  ok(await js("!document.querySelector('#run-request').open && !document.querySelector('#run-response').open"), 'Copy includes both payloads without opening either disclosure');
  await click('#run-request summary');
  await click('#run-response summary');
  ok(await js("document.querySelector('#run-request pre').textContent.includes('Plan a quiet week.') && document.querySelector('#run-response pre').textContent.includes('<script>') && !document.querySelector('#run-inspector script, #run-inspector img') && !window.traceExecuted"), 'Request and response disclosures preserve text without interpreting HTML');
  ok(await js("document.querySelector('#run-view-model').textContent.includes('Not reported') && document.querySelector('#run-view-model').textContent.includes('Not available')"), 'Missing token usage and cost are explicit rather than fabricated');
  await click('#run-close');
  runs.set('history-run',{...fixtureRun('history-run'), request_truncated:true, context:{...fixtureRun('history-run').context,omitted_messages:8,capture_omitted_messages:2,truncated:true,memory:{enabled:true,entries:[{category:'project',content:'A synthetic project preference.'}]}}});
  await inspectRun(js);
  await expectEventually("document.querySelector('#run-state').textContent==='Completed'", 'Truncated trace missing');
  await click('#run-tab-context');
  ok(await visible('#run-truncation') && await js("document.querySelector('#run-context-values').textContent.includes('Excluded before inference8') && document.querySelector('#run-context-values').textContent.includes('Excluded from capture2')"), 'Context warns about incomplete capture and distinguishes inference omissions from trace-only omissions');
  await click('#run-copy-context');
  await expectEventually("document.querySelector('#run-copy-context-status').textContent==='Context copied.'", 'Truncated context did not copy');
  const truncatedCopy = await readInspectorClipboard();
  assert.match(truncatedCopy, /Excluded before inference: 8\nExcluded from capture: 2/);
  assert.match(truncatedCopy, /Some context was omitted from the captured trace/);
  assert.match(truncatedCopy, /Project\nA synthetic project preference\./);
  await cdp('Browser.resetPermissions');
  await click('#run-close');
  runs.set('history-run',fixtureRun('history-run'));
  runs.set('history-run',fixtureRun('history-run','running'));
  await inspectRun(js);
  await expectEventually("document.querySelector('#run-state').textContent==='Running'", 'Running focus fixture missing');
  await viewport(390,844);
  await js("document.querySelector('#run-tab-timeline').focus()");
  for (let i=0;i<3;i++) {
    await cdp('Input.dispatchKeyEvent',{type:'keyDown',key:'Tab',code:'Tab',windowsVirtualKeyCode:9});
    await cdp('Input.dispatchKeyEvent',{type:'keyUp',key:'Tab',code:'Tab',windowsVirtualKeyCode:9});
  }
  ok(await js("document.activeElement.matches('#run-events button')"), 'Timeline actions can be reached with real keyboard navigation');
  runs.get('history-run').events[0].detail = 'Updated by the next server poll.';
  await expectEventually("document.querySelector('#run-events').textContent.includes('Updated by the next server poll.')", 'Running trace did not refresh');
  ok(await js("document.activeElement.matches('#run-events button') && document.querySelector('#run-inspector').contains(document.activeElement)"), 'Polling preserves keyboard focus inside the inspector');
  await click('#run-close');
  runs.set('history-run',fixtureRun('history-run'));
  await viewport(1280,850);
  await inspectRun(js);
  await expectEventually("document.querySelector('#run-state').textContent==='Completed'", 'Trace restore missing');
  await click('#run-tab-model');
  for (const [width,height] of [[1440,900],[1024,600],[760,600],[390,844],[320,640]]) {
    await viewport(width,height);
    ok(await js("(() => {const p=document.querySelector('#run-inspector'),r=p.getBoundingClientRect();return document.documentElement.scrollWidth<=innerWidth && document.documentElement.scrollHeight<=innerHeight && p.scrollWidth<=p.clientWidth && r.right<=innerWidth && r.bottom<=innerHeight && document.querySelector('#run-close').getBoundingClientRect().top>=0;})()"), `Inspector stays bounded at ${width}x${height}`);
    if (width<701) ok(await js("document.querySelector('#run-close').getBoundingClientRect().height>=44 && document.querySelector('#run-tab-model').getBoundingClientRect().height>=44"), 'Phone inspector has accessible touch targets');
    await screenshot('agent-run-inspector-'+width);
  }
  await viewport(760,640);
  ok(await js("document.querySelector('#run-inspector').getAttribute('aria-modal')==='true' && document.querySelector('#session-sidebar').inert && document.querySelector('#chat-thread').inert"), 'Resizing an open inspector from phone to tablet keeps the background inert');
  await viewport(390,844);
  await cdp('Input.dispatchKeyEvent',{type:'keyDown',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  await cdp('Input.dispatchKeyEvent',{type:'keyUp',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  ok(!(await visible('#run-inspector')) && await js(`document.activeElement.matches(${JSON.stringify(replyActions)})`), 'Escape closes inspection and restores focus to the reply actions');
  await viewport(1280,850);
  runReadFailure = true;
  await inspectRun(js);
  await expectEventually("document.querySelector('#run-feedback').textContent.includes('could not')", 'Trace read failure not shown');
  runReadFailure = false;
  await click('#run-retry');
  await expectEventually("document.querySelector('#run-state').textContent==='Completed'", 'Trace retry failed');
  await click('#run-close');
  runs.delete('history-run');
  await inspectRun(js);
  await expectEventually("document.querySelector('#run-feedback').textContent.includes('no longer available')", 'Expired trace state missing');
  await click('#run-close');
  runs.set('history-run',fixtureRun('history-run'));
  ok(await js("document.querySelector('#message-input').getBoundingClientRect().height===42"), 'Composer starts compact while retaining its resize control');
  for (const [width, height] of [[1440,900],[1280,850],[390,844],[320,640]]) {
    await viewport(width,height);
    ok(await js(`(() => {
      const user=document.querySelector('.message.user'), answer=document.querySelector('.message.assistant');
      const text=user.querySelector('.message-text'), box=text.getBoundingClientRect(), thread=answer.getBoundingClientRect();
      const style=getComputedStyle(text);
      return style.backgroundColor==='rgb(73, 48, 46)' && style.borderTopLeftRadius==='12px'
        && getComputedStyle(answer).backgroundColor==='rgba(0, 0, 0, 0)'
        && Math.abs(box.right-thread.right)<2 && box.width<thread.width*.9
        && thread.width<=740 && document.documentElement.scrollWidth<=innerWidth;
    })()`), `Red fox prompts align right while answers stay flat at ${width}px`);
    if (width < 700) await click('#sidebar-toggle');
    ok(await js(`(() => {
      const title=document.querySelector('.session-title'), button=title.closest('button');
      const original=title.textContent;
      title.textContent=original.repeat(30);
      const fits=title.getBoundingClientRect().height<=parseFloat(getComputedStyle(title).lineHeight)*2+1;
      title.textContent=original;
      return fits && title.getBoundingClientRect().height>0 && button.title===original;
    })()`), `Long session titles stay within two lines in the sidebar at ${width}px`);
    if (width < 700) await click('#sidebar-backdrop');
  }
  await viewport(1280,850);
  const plainHistory = history.get('one');
  const formattedAnswer = 'I’d keep the quiet palette and give the conversation a clearer rhythm.\n\n## Start with the reading experience\n\n- Keep **lines comfortably short**.\n- Render *formatting* and `inline code`.\n\n### Quiet the surrounding interface\n\n1. Use a short title.\n2. Keep the composer compact.\n\n> Prompts and answers should feel distinct.\n\n```js\nconst literal = "<img src=x onerror=alert(1)>";\n' + 'x'.repeat(500) + '\n```\n\n[Safe link](https://example.com/) [Unsafe link](javascript:alert) [Data link](data:text/html,evil)\n\n<script>window.unexpectedExecution=true</script>\n<img src=x onerror="window.unexpectedExecution=true">';
  const tableEdgeCases = '\n\nMetric | Value | Detail\n:--- | ---: | :---:\n'
    + '`a\\|b` | **42** | <img src=x>\n'
    + '| Short row | [Blocked](javascript:alert) |\n'
    + 'This prose is not a row.\n\n'
    + '| Too | many | headers |\n| --- | --- |\n| Leave | this literal |\n\n'
    + '```text\n| Code | Sample |\n| --- | --- |\n```';
  history.set('one', [{role:'user',content:'Please keep **my wording** literal.\n' + 'longword'.repeat(70)}, {role:'assistant',content:formattedAnswer + tableEdgeCases}]);
  await session('A quieter week');
  await expectEventually("!!document.querySelector('.message.assistant h2')", 'Assistant Markdown was not rendered');
  ok(await js(`(() => {
    const answer=document.querySelector('.message.assistant .message-text');
    return answer.querySelector('h2').textContent==='Start with the reading experience'
      && answer.querySelector('strong').textContent==='lines comfortably short'
      && answer.querySelector('em').textContent==='formatting'
      && answer.querySelectorAll('ul li').length===2 && answer.querySelectorAll('ol li').length===2
      && answer.querySelector('blockquote') && answer.querySelector('pre code').textContent.includes('<img src=x')
      && answer.querySelectorAll('a').length===1 && answer.querySelector('a').href==='https://example.com/'
      && answer.querySelector('a').rel==='noopener noreferrer' && answer.querySelector('a').target==='_blank'
      && !answer.querySelector('script,img,iframe,svg') && !window.unexpectedExecution
      && document.querySelector('.message.user .message-text').textContent.includes('**my wording**')
      && !document.querySelector('.message.user strong');
  })()`), 'Assistant formatting is semantic, user text stays literal, and unsafe HTML/URLs stay inert');
  ok(await js(`(() => {
    const answer = document.querySelector('.message.assistant .message-text');
    const table = answer.querySelector('table');
    const [first, short] = table.tBodies[0].rows;
    return answer.querySelectorAll('table').length === 1 && table.tHead.rows[0].cells.length === 3
      && first.cells[0].querySelector('code')?.textContent === 'a|b'
      && getComputedStyle(first.cells[1]).textAlign === 'right'
      && getComputedStyle(first.cells[2]).textAlign === 'center'
      && first.cells[1].querySelector('strong')?.textContent === '42' && first.cells[2].textContent === '<img src=x>'
      && short.cells[1].textContent === '[Blocked](javascript:alert)' && short.cells[2].textContent === ''
      && [...answer.querySelectorAll('p')].some(p => p.textContent === 'This prose is not a row.')
      && [...answer.querySelectorAll('p')].some(p => p.textContent.startsWith('| Too | many | headers |'))
      && [...answer.querySelectorAll('pre')].some(pre => pre.textContent.startsWith('| Code | Sample |'));
  })()`), 'Table parsing preserves escaped pipes, inline formatting, alignment, and surrounding text without enabling raw HTML or unsafe links');
  for (const [width,height] of [[1280,900],[390,844],[320,640]]) {
    await viewport(width,height);
    ok(await js("document.documentElement.scrollWidth<=innerWidth && document.querySelector('#messages').scrollWidth<=document.querySelector('#messages').clientWidth && document.querySelector('.message.user').getBoundingClientRect().left>=0"), `Long prompts and code blocks do not overflow the thread at ${width}px`);
    await js("document.querySelector('#messages').scrollTop=0");
    await screenshot('agent-soft-bubbles-stress-'+width);
  }
  history.set('one', [{role:'user',content:'How could we make this conversation easier to read?'}, {role:'assistant',content:'I’d keep the quiet, dark palette and give the conversation a clearer rhythm. The biggest improvement is **making the answer—not the interface—the focus.**\n\n## Start with the reading experience\n\n- **Keep lines comfortably short.** Use a focused reading column.\n- **Render the formatting.** Headings, bold text, and lists should be easy to scan.\n- **Separate the speakers.** Prompts get a subtle green bubble; answers stay open.\n\n## Quiet the surrounding interface\n\nUse short conversation titles, move the saved status into the header, and keep the composer compact until more space is needed.'}]);
  await viewport(1280,900);
  await session('A quieter week');
  await expectEventually("document.querySelector('.message.assistant strong')?.textContent==='making the answer—not the interface—the focus.'", 'Visual sample missing');
  await js("document.querySelector('#messages').scrollTop=0");
  await screenshot('agent-soft-bubbles-desktop');
  await viewport(390,844);
  await js("document.querySelector('#messages').scrollTop=0");
  await screenshot('agent-soft-bubbles-phone');
  history.set('one', plainHistory);
  await viewport(1280,850);
  await session('A quieter week');
  await expectEventually("document.querySelector('.message.assistant .message-text')?.textContent==='Leave two evenings open.'", 'Plain conversation restore failed');
  await click('#message-input');
  await cdp('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9 });
  await cdp('Input.dispatchKeyEvent', { type: 'keyUp', key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9 });
  await js("document.querySelector('#message-input').focus()");
  ok(await js("document.activeElement.id==='message-input' && getComputedStyle(document.activeElement).outlineStyle==='none' && getComputedStyle(document.activeElement).boxShadow==='none'"), 'Focused message textbox has no decorative outline or shadow');
  await cdp('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9 });
  await cdp('Input.dispatchKeyEvent', { type: 'keyUp', key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9 });
  ok(await js("document.activeElement.matches('button, select') && getComputedStyle(document.activeElement).outlineStyle==='solid'"), 'Other composer controls retain their keyboard focus indicator');
  await js('document.activeElement.blur()');
  ok(await js("document.querySelector('#current-username').textContent==='Browser Test'"), 'Bottom-left profile shows authenticated user');
  ok(await visible('#app-version') && await js("document.querySelector('#app-version').textContent==='Version 42' && document.querySelector('#app-version').getBoundingClientRect().top >= document.querySelector('.account-row').getBoundingClientRect().bottom"), 'Build version is visible underneath the logged-in user');
  ok(!calls.some(c=>c.path.startsWith('/api/usage/')), 'Usage is not loaded during login or ordinary chat');
  await inspectRun(js);
  assert.ok(await visible('#run-inspector'));
  await click('#settings-button');
  ok(!(await visible('#run-inspector')), 'Settings closes inspection and stops trace activity');
  await click('#back-to-chat');
  ok(await visible('#settings-button'), 'Gear button is available beside the profile');
  ok(await visible('#sidebar-resize'), 'Desktop sidebar has a resize handle');
  await drag('#sidebar-resize', 100, 0);
  ok(await js("Math.abs(document.querySelector('#session-sidebar').getBoundingClientRect().width-332)<2"), 'Dragging the sidebar edge makes it wider');
  await drag('#sidebar-resize', -200, 0);
  ok(await js("document.querySelector('#session-sidebar').getBoundingClientRect().width===180"), 'Sidebar shrinking stops at a usable minimum');
  ok(await js(newChatInHeader), 'The 180px sidebar fits both 44px header controls');
  await js("document.querySelector('#sidebar-resize').dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowRight',bubbles:true}))");
  ok(await js("document.querySelector('#session-sidebar').getBoundingClientRect().width===196"), 'Sidebar supports keyboard resizing');
  await drag('#sidebar-resize', 36, 0);
  await drag('#sidebar-resize', 500, 0);
  ok(await js("document.querySelector('#session-sidebar').getBoundingClientRect().width===480"), 'Sidebar growth leaves room for the conversation');
  await drag('#sidebar-resize', -248, 0);
  ok(await visible('#composer-resize'), 'Composer has a custom resize handle');
  assert.deepEqual(await js(`(() => {
    const handle = document.querySelector('#composer-resize'), icon = handle.querySelector('svg');
    const bounds = handle.getBoundingClientRect(), graphic = icon.getBoundingClientRect();
    return { cursor: getComputedStyle(handle).cursor, width: bounds.width, height: bounds.height,
      iconWidth: graphic.width, iconHeight: graphic.height, color: getComputedStyle(handle).color,
      strokeWidth: icon.getAttribute('stroke-width'), path: icon.querySelector('path').getAttribute('d') };
  })()`), { cursor: 'nesw-resize', width: 44, height: 44, iconWidth: 13, iconHeight: 13,
    color: 'rgb(127, 139, 130)', strokeWidth: '1.25', path: 'M3.5 3.5l9 9M7.5 3.5l5 5M11.5 3.5l1 1' },
  'Composer uses the approved small corner texture with a diagonal cursor and generous grab target');
  ok(await js(`(() => { const r=document.querySelector('#composer-resize').getBoundingClientRect(), t=document.querySelector('#message-input').getBoundingClientRect(); return r.top<=t.top+8 && r.right>=t.right-8 && getComputedStyle(document.querySelector('#message-input')).resize==='none'; })()`), 'Resize grip is at the top-right and replaces the native bottom-right grip');
  const composerHeight = await js("document.querySelector('#message-input').getBoundingClientRect().height");
  await js("document.querySelector('#message-input').value='Keep this draft'");
  await drag('#composer-resize', 0, -100);
  ok(await js("document.querySelector('#message-input').getBoundingClientRect().height") > composerHeight+90, 'Dragging the top-right grip upward expands the text box');
  await drag('#composer-resize', 0, 100);
  ok(await js("document.querySelector('#message-input').getBoundingClientRect().height") === composerHeight, 'Dragging the grip downward shrinks the text box');
  ok(await js("document.querySelector('#message-input').value==='Keep this draft'"), 'Resizing preserves the message draft');
  await js("document.querySelector('#composer-resize').dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowUp',bubbles:true}))");
  ok(await js("document.querySelector('#message-input').getBoundingClientRect().height") === composerHeight+16, 'Message box supports keyboard resizing');
  await screenshot('agent-resize-controls-desktop');
  await js("document.querySelector('#composer-resize').dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowDown',bubbles:true}))");
  await js("document.querySelector('#message-input').value=''");
  ok(await js("document.querySelector('#settings-button').getBoundingClientRect().left >= document.querySelector('#account-menu-toggle').getBoundingClientRect().right"), 'Gear sits to the right of the logged-in user');
  await click('#settings-button');
  ok(await visible('#settings-panel') && await visible('#settings-title') && !(await visible('#messages')) && !(await visible('#chat-form')), 'The named Settings screen replaces the main conversation panel');
  ok(await js("location.hash==='#settings'"), 'Opening Settings updates the browser URL');
  assert.deepEqual(await js("[...document.querySelectorAll('#daemon-themes label span')].map(node => node.textContent)"), ['Red fox', 'Pine marten', 'Arctic hare', 'Snow leopard', 'Mottled cat', 'Barn owl']);
  const appearance = await js("Promise.all([...document.querySelectorAll('#daemon-themes img')].map(async image => { await image.decode(); return image.naturalWidth; }))");
  assert.ok(appearance.length === 6 && appearance.every(width => width > 0), 'Every theme icon decodes in Chromium');
  await click('#daemon-themes label:has([value="barn-owl"])');
  ok(await js("document.documentElement.dataset.daemonTheme==='barn-owl' && getComputedStyle(document.querySelector('.sidebar .mark')).backgroundImage.includes('/icons/daemon-barn-owl.svg') && document.querySelector('link[rel=icon]').href.endsWith('/icons/daemon-barn-owl.svg') && getComputedStyle(document.documentElement).backgroundColor==='rgb(41, 39, 30)'"), 'Theme changes palette, app mark and favicon in place');
  await js('history.back()');
  await expectEventually("location.hash==='' && document.querySelector('#settings-panel').hidden", 'Browser Back did not restore chat');
  await js('history.forward()');
  await expectEventually("location.hash==='#settings' && !document.querySelector('#settings-panel').hidden", 'Browser Forward did not restore Settings');
  await cdp('Page.reload');
  await expectEventually("!document.querySelector('#chat-app')?.hidden && document.querySelector('#settings-button')?.getAttribute('aria-pressed')==='true'", 'Settings URL did not survive reload');
  ok(await js("document.documentElement.dataset.daemonTheme==='barn-owl' && document.querySelector('#daemon-themes input:checked').value==='barn-owl'"), 'Theme restores after reload');
  await click('#daemon-themes label:has([value="fox"])');
  ok(await visible('#logout-button') && !(await js("!!document.querySelector('#account-menu #logout-button')")), 'Sign out lives only in Settings');
  ok(await js("!!document.querySelector('#settings-panel #account-select') && !!document.querySelector('#settings-panel #connect-chatgpt') && !!document.querySelector('#settings-panel #disconnect-chatgpt')"), 'ChatGPT connection management lives in Settings');
  await expectEventually("document.querySelector('#connection-badge')?.textContent==='Connected'", 'Connected subscription badge missing');
  ok(await js("document.querySelector('#connection-title').textContent==='ChatGPT connection' && !document.querySelector('#connection-title').closest('.settings-card').textContent.includes('This connection is separate') && !document.querySelector('#connection-note')"), 'Option A keeps one concise connection explanation without repetitive notes');
  ok(await js("document.querySelector('.connection-heading #check-chatgpt')?.tagName==='BUTTON' && !!document.querySelector('#check-chatgpt #connection-badge') && !!document.querySelector('#check-chatgpt svg') && !document.querySelector('.provider-actions #check-chatgpt')"), 'Refresh is part of the top-right status pill, not a separate action');
  ok(await js("document.querySelector('#check-chatgpt').getAttribute('aria-label').includes('Refresh') && document.querySelector('#check-chatgpt').title.includes('Refresh')"), 'Status pill announces its refresh action');
  ok(await js("document.querySelector('#connection-status').hidden"), 'Ready local connection does not repeat the selected account or Connected badge');
  ok(await js("!document.querySelector('#local-connection-address') && !document.querySelector('#usage-connect') && !document.querySelector('#usage-disconnect')"), 'One connection replaces localhost guidance and separate usage controls');
  authorizationAutoApprove=false;
  Object.assign(providerProfiles[0],{connected:false,plan_usage_enabled:false});
  await click('#check-chatgpt');
  await expectEventually("!document.querySelector('#connect-chatgpt').hidden && !document.querySelector('#connect-chatgpt').disabled", 'Unified reconnect unavailable');
  authorizationDelay=200;
  const usageStartsBefore=calls.filter(c=>c.path==='/auth/start').length;
  await click('#connect-chatgpt'); await click('#connect-chatgpt');
  await expectEventually("document.querySelector('#usage-code').textContent==='TEST-CODE' && !document.querySelector('#usage-cancel').disabled", 'Unified device-code start missing');
  authorizationDelay=0;
  ok(calls.filter(c=>c.path==='/auth/start').length===usageStartsBefore+1 && !calls.findLast(c=>c.path==='/auth/start').payload.keys.includes('password'), 'Device start suppresses duplicates and never submits an Agent password');
  ok(await js("!document.querySelector('#disconnect-dialog').open && document.querySelector('#usage-verification').href==='https://auth.openai.com/codex/device' && document.querySelector('#account-select').disabled && document.querySelector('#connect-chatgpt').disabled"), 'Device approval locks competing mutations without an Agent password');
  await click('#usage-cancel');
  await expectEventually("document.querySelector('#usage-device').hidden && !document.querySelector('#connect-chatgpt').disabled", 'Device cancel did not restore Connect');
  ok(calls.findLast(c=>c.path==='/api/usage/cancel').payload.login_id==='login-p1', 'Cancel submits the exact device login');
  await click('#connect-chatgpt');
  await expectEventually("document.querySelector('#usage-code').textContent==='TEST-CODE' && !document.querySelector('#usage-cancel').disabled", 'Second device start failed');
  usageRecords.get('p1').state='checking';
  await expectEventually("document.querySelector('#device-feedback').textContent.includes('Checking')", 'Device approval checking phase missing');
  approveDevice('p1'); authorizationAutoApprove=true;
  await expectEventually("document.querySelector('#usage-device').hidden && document.querySelector('#usage-windows [role=meter]')?.getAttribute('aria-valuenow')==='68' && document.querySelector('#connection-badge').textContent==='Connected'", 'Approval polling did not refresh connection, models and allowance');
  ok(!calls.some(c=>c.path==='/api/usage/connect'), 'Unified authentication never requires a second usage sign-in');
  ok(await js("document.querySelector('#usage-panel').closest('.settings-card').querySelector('#connection-title') && !document.querySelector('#usage-panel .connection-heading') && document.querySelector('#usage-updated').title.endsWith(' ET')"), 'Allowance is integrated with exact Eastern freshness available on demand');
  ok(await js("document.querySelector('#account-select-label').classList.contains('visually-hidden') && document.querySelector('#account-select').labels[0].textContent==='Active ChatGPT account' && document.querySelector('#usage-message').hidden && document.querySelector('#usage-badge').classList.contains('visually-hidden') && !document.querySelector('#usage-identity') && !document.querySelector('[aria-labelledby=connection-title]').innerText.includes('Powered by Codex')"), 'Compact connected card removes redundant copy while preserving the accessible account name');
  await js("document.querySelector('#settings-panel').scrollTop=0");
  await screenshot('agent-allowance-integrated-desktop');
  for (const [width,height] of [[1280,850],[390,640],[320,640]]) {
    await viewport(width,height);
    ok(await js("Array.from(document.querySelectorAll('.quota-window')).every(row=>{const label=row.querySelector('.quota-label').getBoundingClientRect(),renewal=row.querySelector('.quota-reset');return (innerWidth<400 || Math.abs(label.top-renewal.getBoundingClientRect().top)<8) && row.querySelector('.quota-label strong').textContent==='68% remaining' && renewal.textContent.startsWith('Renews ') && renewal.title.includes(' ET');}) && document.querySelector('#usage-history-open-chatgpt').getBoundingClientRect().top>=document.querySelector('#usage-windows').getBoundingClientRect().bottom && document.querySelector('#usage-refresh').getBoundingClientRect().height>=44"), `Compact allowance rows, renewals and history fit ${width}px`);
    ok(await js("document.querySelector('#disconnect-chatgpt').getBoundingClientRect().height>=44 && document.querySelector('#settings-panel').scrollWidth<=document.querySelector('#settings-panel').clientWidth && document.documentElement.scrollWidth<=innerWidth"), `Unified Disconnect and allowance fit ${width}px`);
    await js("document.querySelector('#usage-panel').scrollIntoView({block:'start'})");
    await screenshot('agent-allowance-connected-'+width);
  }
  await viewport(1280,850);
  await expectEventually("document.querySelector('#reset-balance')?.textContent.includes('unavailable') && document.querySelector('#use-reset').disabled", 'Missing reset evidence must display unavailable, not zero');
  const resetWrites = () => calls.filter(c => c.path === '/api/usage/resets/consume');
  const resetExpiry = Date.parse('2031-12-02T04:59:00Z') / 1000;
  const resetRecord = () => usageRecords.get('p1');
  const completeResets = {available_count:1, expirations:[{count:1,expires_at:resetExpiry}], details_complete:true,
    next:{credit_id:'credit-earliest',expires_at:resetExpiry}, history:[{kind:'expired',at:1810000000},{kind:'used',at:1820000000}]};
  resetRecord().resets = {...completeResets, available_count:2, details_complete:false, next:undefined};
  await click('#usage-refresh');
  await expectEventually("document.querySelector('#reset-balance').textContent.includes('2 resets available') && !document.querySelector('#reset-details-note').hidden && document.querySelector('#use-reset').disabled", 'Partial details show the confirmed count without enabling a reset');
  resetRecord().resets = completeResets;
  await click('#usage-refresh');
  await expectEventually("document.querySelector('#reset-balance').textContent.includes('1 reset available') && !document.querySelector('#use-reset').disabled", 'Current reset balance should enable use');
  ok(await js("!document.querySelector('#reset-history').open && document.querySelector('#reset-expirations time').innerText==='Dec 1, 2031 at 11:59 PM ET'"), 'Eastern expiration is distinct from collapsed reset history');
  await click('#reset-history summary');
  ok(await js("Array.from(document.querySelectorAll('#reset-events li strong'), e=>e.textContent).join(',') === '1 reset used,1 reset expired'"), 'Agent-recorded reset history is newest first');
  resetRecord().snapshot.stale = true;
  await js("window.dispatchEvent(new Event('focus'))");
  await expectEventually("document.querySelector('#reset-balance').textContent.includes('unavailable') && document.querySelector('#reset-expirations').hidden && document.querySelector('#use-reset').disabled", 'Stale evidence must not expose an actionable balance');
  resetRecord().snapshot.stale = false;
  await js("window.dispatchEvent(new Event('focus'))");
  await expectEventually("!document.querySelector('#use-reset').disabled", 'Current reset balance was not restored');
  await click('#use-reset');
  resetRecord().resets = {...completeResets,next:{...completeResets.next,credit_id:'credit-changed'}};
  await js("window.dispatchEvent(new Event('focus'))");
  await expectEventually("!document.querySelector('#reset-dialog').open && document.querySelector('#reset-error').innerText.includes('no longer current')", 'A changed earliest credit invalidates the captured confirmation');
  ok(resetWrites().length === 0, 'A refresh cannot retarget a reset confirmation');
  resetRecord().resets = completeResets;
  await click('#usage-refresh');
  await expectEventually("!document.querySelector('#use-reset').disabled", 'Original fixture credit did not return');
  await viewport(320,640);
  await js("document.querySelector('#reset-panel').scrollIntoView({block:'center'})");
  ok(await js("document.querySelector('#reset-panel').scrollWidth <= document.querySelector('#reset-panel').clientWidth && document.querySelector('#use-reset').getBoundingClientRect().height >= 44"), 'Resets fit at 320px with a touch-sized action');
  await screenshot('agent-resets-320');
  await click('#use-reset');
  ok(await js("document.activeElement.id==='cancel-reset' && document.querySelector('#reset-warning').innerText.includes('personal@example.com') && document.querySelector('#reset-warning').innerText.includes('0 resets left') && document.querySelector('#reset-dialog').getBoundingClientRect().right <= innerWidth"), 'Narrow reset confirmation identifies account and remaining balance and focuses Cancel');
  await screenshot('agent-reset-confirm-320');
  await click('#cancel-reset');
  ok(resetWrites().length === 0 && await js("!document.querySelector('#reset-dialog').open && document.activeElement.id==='use-reset'"), 'Cancel sends no write and restores focus');
  await click('#use-reset');
  await cdp('Input.dispatchKeyEvent',{type:'keyDown',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  await cdp('Input.dispatchKeyEvent',{type:'keyUp',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  await expectEventually("!document.querySelector('#reset-dialog').open && document.activeElement.id==='use-reset'", 'Escape dismisses reset confirmation and restores focus');
  ok(resetWrites().length === 0, 'Escape sends no write');
  await viewport(1280,850);
  resetFailure = 'pending';
  await click('#use-reset'); await click('#confirm-reset');
  await expectEventually("document.querySelector('#reset-error').innerText.includes('Reset result unavailable.') && !document.querySelector('#use-reset').disabled", 'Failed confirmation must reconcile with a read and surface the error');
  ok(resetWrites().length === 1, 'A failed reset never replays automatically');
  await js('window.beforeResetReload = true');
  await cdp('Page.reload');
  await expectEventually("!window.beforeResetReload && document.querySelector('#use-reset')?.disabled === false", 'Pending reset cannot be reconfirmed after reload');
  ok(resetWrites().length === 1, 'Reload reads the reservation without replaying the write');
  await click('#use-reset');
  ok(await js("document.querySelector('#reset-warning').innerText.includes('retry that same attempt') && document.activeElement.id==='cancel-reset'"), 'Pending recovery still requires explicit confirmation');
  const pendingAttempt = resetRecord().resets.next.pending_attempt_id;
  resetRecord().resets.next.pending_attempt_id = 'c3b21870-e8a9-4718-99fa-f70429b1c6d5';
  await js("window.dispatchEvent(new Event('focus'))");
  await expectEventually("!document.querySelector('#reset-dialog').open && document.querySelector('#reset-error').innerText.includes('no longer current')", 'A changed reservation invalidates confirmation even when the credit and count match');
  ok(resetWrites().length === 1, 'Changing a reservation does not submit a write');
  resetRecord().resets.next.pending_attempt_id = pendingAttempt;
  await click('#usage-refresh');
  await expectEventually("!document.querySelector('#use-reset').disabled", 'Original pending reservation did not return');
  resetFailure = false;
  let releaseReset;
  resetRequestGate = new Promise(resolve => { releaseReset=resolve; });
  try {
    await click('#use-reset'); await click('#confirm-reset'); await click('#confirm-reset');
    await until(()=>resetWrites().length === 2 && resetWrites().at(-1).payload, 'Reset confirmation request missing');
    const submission = resetWrites().at(-1);
    assert.equal(submission.method,'POST');
    const {attempt_id, ...scope} = submission.payload;
    assert.deepEqual(scope, {profile_id:'p1',connection_id:resetRecord().connection_id,credit_id:'credit-earliest',confirmed_count:1,confirmed_expires_at:resetExpiry});
    assert.match(submission.payload.attempt_id,/^[\da-f]{8}-[\da-f]{4}-4[\da-f]{3}-[89ab][\da-f]{3}-[\da-f]{12}$/i);
    assert.equal(submission.payload.attempt_id,resetWrites()[0].payload.attempt_id,'An explicit retry of an ambiguous result reuses its original key');
    ok(await js("document.querySelector('#confirm-reset').disabled && document.querySelector('#reset-balance').textContent.includes('1 reset available')"), 'No duplicate submission or optimistic deduction');
  } finally { releaseReset(); resetRequestGate=undefined; }
  await expectEventually("!document.querySelector('#reset-dialog').open && document.querySelector('#reset-balance').textContent.includes('0 resets available') && document.querySelector('#reset-expirations').hidden && document.activeElement.id==='resets'", 'Acknowledged reset updates balance without expiry rows and restores focus to the heading');
  ok(resetWrites().length === 2 && await js("document.querySelectorAll('#reset-events li').length===3"), 'Only explicit confirmations write; server history covers the new event');
  resetRecord().resets = {...completeResets, expirations:[{count:1,expires_at:null}], next:{credit_id:'credit-undated',expires_at:null}};
  await click('#usage-refresh');
  await expectEventually("!document.querySelector('#use-reset').disabled", 'Undated credit did not load');
  for (const [outcome, message] of [['nothingToReset','no allowance to reset'], ['noCredit','no longer available']]) {
    resetFailure = outcome;
    await click('#use-reset');
    ok(await js("document.querySelector('#reset-warning').innerText.includes('expiration is unavailable')"), 'Confirmation identifies an undated credit');
    await click('#confirm-reset');
    await expectEventually(`!document.querySelector('#reset-dialog').open && document.querySelector('#reset-error').innerText.includes(${JSON.stringify(message)}) && !document.querySelector('#use-reset').disabled`, 'Definitive no-op did not report its outcome and restore eligibility');
    assert.equal(resetWrites().at(-1).payload.confirmed_expires_at, null);
    assert.equal(resetWrites().at(-1).payload.confirmed_count, 1);
    ok(await js("document.querySelector('#reset-balance').textContent.includes('1 reset available') && document.querySelectorAll('#reset-events li').length===2"), 'A definitive no-op does not invent consumption or history');
  }
  assert.equal(resetWrites().length, 4);
  assert.notEqual(resetWrites()[2].payload.attempt_id, resetWrites()[3].payload.attempt_id, 'An explicit confirmation after a definitive no-op uses a new key');
  resetFailure = false;
  delete resetRecord().resets;
  usageRefreshFailure=true; usageMutationDelay=200;
  const refreshBefore=calls.filter(c=>c.path==='/api/usage/refresh').length;
  await click('#usage-refresh'); await click('#usage-refresh');
  ok(await js("document.querySelector('#usage-refresh').getAttribute('aria-busy')==='true' && document.querySelector('#usage-refresh svg') && document.querySelector('#usage-refresh').disabled"), 'Usage refresh pill is busy and blocks duplicate mutations');
  await expectEventually("document.querySelector('#usage-badge').textContent==='Last known' && !document.querySelector('#usage-refresh').disabled", 'Failed usage refresh did not preserve stale quota');
  ok(calls.filter(c=>c.path==='/api/usage/refresh').length===refreshBefore+1 && await js("document.querySelector('#usage-windows [role=meter]').getAttribute('aria-valuenow')==='68' && document.querySelector('#usage-updated').textContent.includes('stale') && document.querySelector('#connection-badge').textContent==='Connected' && !document.querySelector('#send-button').disabled"), 'Failed refresh preserves last-known quota and leaves chat connected');
  usageRefreshFailure=false; usageMutationDelay=0;
  await click('#usage-refresh'); await expectEventually("document.querySelector('#usage-badge').textContent==='Connected' && !document.querySelector('#usage-refresh').disabled", 'Usage refresh recovery failed');
  // account/read can fail while the backend retains the last successful quota.
  const retainedUsage=usageStatus('p1');
  async function loadRetainedUsage(state, stale, identityMatch='unverified') {
    const error=`Fixture retained quota: ${state}/${stale}/${identityMatch}`;
    usageRecords.set('p1',{...structuredClone(retainedUsage),state,identity_match:identityMatch,error,snapshot:{...structuredClone(retainedUsage.snapshot),stale}});
    await click('#check-chatgpt');
    await expectEventually(`document.querySelector('#usage-error').textContent===${JSON.stringify(error)} && document.querySelector('#usage-refresh').getAttribute('aria-busy')==='false'`, 'Retained usage status did not load');
  }
  await loadRetainedUsage('unavailable',true);
  ok(await js("document.querySelector('#usage-windows [role=meter]')?.getAttribute('aria-valuenow')==='68'"), 'Unavailable status retains stale allowance meters');
  ok(await js("document.querySelector('#usage-badge').textContent==='Last known' && document.querySelector('#usage-message').textContent.includes('last-known') && document.querySelector('#usage-windows').classList.contains('usage-stale') && document.querySelector('#usage-windows [role=meter]').getAttribute('aria-label').includes('last known') && document.querySelector('#usage-updated').textContent.includes('stale')"), 'Unavailable retained allowance is explicitly last-known, never live');
  ok(await js("!document.querySelector('#usage-refresh').disabled && !document.querySelector('#disconnect-chatgpt').disabled && document.querySelector('#connection-badge').textContent==='Connected' && !document.querySelector('#send-button').disabled"), 'Unavailable retained quota leaves refresh, unified disconnect, and chat usable');
  const retainedStatusBefore=calls.filter(c=>c.path==='/api/usage/status').length;
  await click('#usage-refresh');
  await expectEventually("document.querySelector('#usage-refresh').getAttribute('aria-busy')==='false'", 'Unavailable status refresh did not finish');
  ok(calls.filter(c=>c.path==='/api/usage/status').length===retainedStatusBefore+1 && await js("!!document.querySelector('#usage-windows [role=meter]')"), 'Unavailable refresh retries status and preserves the stale meter');
  for (const [state,stale,identityMatch] of [['unavailable',false,'unverified'],...['disconnected','expired','pending','checking','unsupported'].map(state=>[state,true,'unverified'])]) {
    await loadRetainedUsage(state,stale,identityMatch);
    ok(await js("document.querySelector('#usage-windows').childElementCount===0"), `Retained quota remains hidden for ${state}/${stale}/${identityMatch}`);

    if (!stale) ok(await js("document.querySelector('#usage-badge').textContent==='Unavailable'"), 'Unavailable non-stale snapshot is not presented as live allowance');
  }
  usageRecords.set('p1',retainedUsage);
  await click('#check-chatgpt');
  await expectEventually("document.querySelector('#usage-badge').textContent==='Connected' && !document.querySelector('#usage-refresh').disabled", 'Retained quota fixture did not restore connected usage');
  ok(await js("!document.querySelector('#usage-dialog') && !!document.querySelector('#disconnect-dialog')"), 'One password-protected account disconnect owns both conversations and allowance');
  usageRecords.delete('p1'); usageAvailable=false;
  await click('#check-chatgpt');
  await expectEventually("document.querySelector('#usage-badge').textContent==='Unavailable'", 'Missing dependency state not rendered');
  ok(await js("!document.querySelector('#usage-windows [role=meter]') && document.querySelector('#usage-message').textContent.includes('dependency') && document.querySelector('#usage-message').textContent.includes('conversations')"), 'Missing Codex dependency explicitly affects both conversations and allowance without invented quota');
  usageAvailable=true; usageStatusFailure=true;
  await click('#check-chatgpt');
  await expectEventually("document.querySelector('#usage-error').textContent.includes('status unavailable')", 'Usage status transport failure missing');
  ok(await js("!document.querySelector('#usage-refresh').disabled && document.querySelector('#connection-badge').textContent==='Connected'"), 'Unavailable allowance status offers retry without a second sign-in');
  usageStatusFailure=false;
  await click('#usage-refresh'); await expectEventually("document.querySelector('#usage-badge').textContent==='Connected' && !document.querySelector('#usage-refresh').disabled", 'Usage status retry did not recover');
  usageRecords.set('p1',{profile_id:'p1',available:true,state:'expired',connection_id:'expired-p1',identity_match:'unverified'});
  Object.assign(providerProfiles[0],{connected:false,plan_usage_enabled:false});
  authorizationAutoApprove=false;
  await click('#check-chatgpt');
  await expectEventually("document.querySelector('#connect-chatgpt').textContent.includes('Reconnect') && !document.querySelector('#connect-chatgpt').disabled", 'Expired unified reconnect missing');
  await click('#connect-chatgpt'); await expectEventually("!document.querySelector('#usage-device').hidden && !document.querySelector('#usage-cancel').disabled", 'Expired reconnect did not start device flow');
  await js("Object.defineProperty(navigator,'clipboard',{configurable:true,value:{writeText:async value=>{window.copiedUsageCode=value;}}})");
  await click('#usage-copy'); await expectEventually("window.copiedUsageCode==='TEST-CODE' && document.querySelector('#device-feedback').textContent==='Code copied.'", 'Device copy feedback missing');
  await js("navigator.clipboard.writeText=async()=>{throw new Error('Fixture clipboard denied')}"); await click('#usage-copy');
  await expectEventually("document.querySelector('#device-feedback').textContent.includes('manually')", 'Device copy fallback missing');
  const unsafeLogin=usageRecords.get('p1').login;
  unsafeLogin.verification_url='https://auth.openai.com.evil.invalid/codex/device';
  await click('#usage-cancel');
  await expectEventually("document.querySelector('#usage-device').hidden && !document.querySelector('#check-chatgpt').disabled", 'Cancel before unsafe restoration failed');
  usageRecords.set('p1',{profile_id:'p1',available:true,state:'pending',connection_id:'u-p1',login:unsafeLogin});
  await click('#check-chatgpt');
  await expectEventually("!document.querySelector('#usage-panel').hidden && !document.querySelector('#usage-device').hidden && !document.querySelector('#check-chatgpt').disabled && document.querySelector('#usage-refresh').getAttribute('aria-busy')==='false'", 'Unsafe verification fixture did not load');
  ok(await js("document.querySelector('#usage-verification').hidden && !document.querySelector('#usage-verification').hasAttribute('href') && document.querySelector('#usage-code').textContent==='TEST-CODE'"), 'Untrusted verification URLs are never made clickable');
  unsafeLogin.verification_url='https://auth.openai.com/codex/device';
  const pendingUsageCalls=calls.filter(c=>c.path==='/api/usage/status').length;
  await click('#back-to-chat'); await new Promise(r=>setTimeout(r,2250));
  ok(calls.filter(c=>c.path==='/api/usage/status').length===pendingUsageCalls, 'Pending usage polling stops outside Settings');
  approveDevice('p1'); authorizationAutoApprove=true;
  await click('#settings-button');
  await expectEventually("document.querySelector('#usage-device').hidden && document.querySelector('#usage-badge').textContent==='Connected'", 'Foreground device approval did not restore the unified connection');
  const mismatched=usageRecords.get('p1');
  mismatched.identity_match='unverified'; mismatched.identity.email='<img src=x onerror=alert(1)>';
  mismatched.snapshot.windows[0].used_percent=null;
  await click('#check-chatgpt');
  await expectEventually("document.querySelector('#usage-windows').textContent.includes('Unavailable')", 'Null quota was treated as full allowance');
  ok(await js("!document.querySelector('#usage-windows [role=meter]') && !document.querySelector('#usage-identity') && !document.querySelector('#usage-panel img') && !document.querySelector('#usage-panel').textContent.includes('<img')"), 'Invalid percent remains unavailable and unused identity payload is never rendered');
  // A delayed status from Personal must never replace Other after a switch.
  usageDelay=900;
  await click('#check-chatgpt');
  await until(()=>calls.some(c=>c.path==='/api/usage/status' && !c.status), 'Delayed usage read did not start');
  usageDelay=0;
  await changeAccount('p2');
  await expectEventually("document.querySelector('#account-select').value==='p2' && !document.querySelector('#check-chatgpt').disabled && !document.querySelector('#usage-refresh').disabled", 'Switch with delayed usage read failed');
  await new Promise(r=>setTimeout(r,1000));
  ok(await js("!document.querySelector('#usage-identity') && !document.querySelector('#usage-windows [role=meter]') && document.querySelector('#usage-badge').textContent==='Connected'"), 'Delayed allowance response cannot replace another account');
  await changeAccount('p1'); await expectEventually("document.querySelector('#account-select').value==='p1' && !document.querySelector('#check-chatgpt').disabled", 'Restore Personal usage failed');
  await click('#disconnect-chatgpt');
  activeProfile='p2'; await js("window.dispatchEvent(new PageTransitionEvent('pageshow',{persisted:true}))");
  ok(await js("document.querySelector('#account-select').value==='p1' && document.querySelector('#disconnect-dialog').open"), 'Restored-page refresh cannot retarget an open account confirmation');
  await confirmChange();
  await expectEventually("!document.querySelector('#provider-error').hidden && !document.querySelector('#disconnect-dialog').open && !document.querySelector('#check-chatgpt').disabled", 'Stale unified disconnect target not rejected');
  ok(calls.findLast(c=>c.path==='/api/auth/disconnect').payload.profile_id==='p1' && calls.findLast(c=>c.path==='/api/auth/disconnect').status===409, 'Unified confirmation keeps immutable profile ID across background account refresh');
  await changeAccount('p1'); await expectEventually("document.querySelector('#account-select').value==='p1' && !document.querySelector('#check-chatgpt').disabled", 'Restore first profile failed');
  const beforePasswordSwitch = calls.filter(call => call.path === '/api/auth/profiles/active').length;
  await js("document.querySelector('#account-select').value='p2';document.querySelector('#account-select').dispatchEvent(new Event('change'))");
  ok(await js("document.querySelector('#disconnect-dialog').open && document.querySelector('#connection-password').type==='password'"), 'Switching a connection asks for the Agent password');
  ok(calls.filter(call => call.path === '/api/auth/profiles/active').length === beforePasswordSwitch, 'Opening password confirmation does not change the account');
  await click('#cancel-disconnect');
  await expectEventually("!document.querySelector('#disconnect-dialog').open && !document.querySelector('#account-select').disabled", 'Canceled connection change did not unlock');
  ok(await js("document.querySelector('#account-select').value==='p1' && document.querySelector('#connection-password').value===''"), 'Cancel restores the active selection and clears the password');
  await js("document.querySelector('#account-select').value='p2';document.querySelector('#account-select').dispatchEvent(new Event('change'))");
  await click('#confirm-disconnect');
  ok(calls.filter(call => call.path === '/api/auth/profiles/active').length === beforePasswordSwitch, 'Empty password is not submitted');
  await confirmChange('wrong-synthetic-only');
  await expectEventually("!document.querySelector('#connection-confirm-error').hidden && !document.querySelector('#confirm-disconnect').disabled", 'Wrong password did not show inline error');
  ok(activeProfile === 'p1' && await js("document.querySelector('#disconnect-dialog').open && document.querySelector('#connection-password').value===''"), 'Wrong password leaves connection unchanged and clears the input for retry');
  await click('#cancel-disconnect');
  await expectEventually("!document.querySelector('#account-select').disabled", 'Wrong-password cancel did not unlock');
  ok(!(await visible('#password-form')), 'Password security fields are collapsed by default');
  await click('#security-toggle');
  ok(await visible('#password-form'), 'Reset password expands the existing form');
  await js("document.querySelector('#current-password').value='synthetic-test-only';document.querySelector('#new-password').value='synthetic-new-only';document.querySelector('#confirm-password').value='different-test-only';document.querySelector('#password-form').requestSubmit()");
  ok(await js("document.querySelector('#password-status').textContent.includes('match')"), 'Password confirmation mismatch is shown');
  ok(!calls.some(call => call.path === '/api/auth/password'), 'Mismatched passwords are not submitted');
  passwordFailure = true;
  await js("document.querySelector('#confirm-password').value='synthetic-new-only';document.querySelector('#password-form').requestSubmit()");
  await expectEventually("document.querySelector('#password-status').textContent.includes('Current password is incorrect.') && !document.querySelector('#password-submit').disabled", 'Password failure not recoverable');
  passwordFailure = false;
  await js("document.querySelector('#password-form').requestSubmit()");
  await expectEventually("document.querySelector('#password-status').textContent.includes('Password updated')", 'Password success missing');
  ok(await js("Array.from(document.querySelectorAll('#password-form input')).every(e=>e.value==='')"), 'Successful password change clears sensitive inputs');
  await click('#security-toggle');
  await js("document.querySelector('#settings-panel').scrollTop=0");
  for (const [width,height] of [[1920,920],[1280,850],[390,640]]) {
    await viewport(width,height);
    ok(await js('document.documentElement.scrollWidth<=innerWidth && document.documentElement.scrollHeight<=innerHeight'), `Settings fits ${width}x${height}`);
    ok(await js(`(() => {
      const panel = document.querySelector('#settings-panel');
      const bounds = panel.getBoundingClientRect();
      const content = document.querySelector('.settings-content').getBoundingClientRect();
      const left = content.left - bounds.left;
      const right = bounds.left + panel.clientWidth - content.right;
      return Math.abs(left - right) <= 1 && content.width <= 600 && panel.scrollWidth <= panel.clientWidth;
    })()`), `Settings content is horizontally centered in the main panel at ${width}x${height}`);
    ok(await visible('#logout-button'), 'Settings sign-out remains reachable');
    await screenshot('agent-settings-' + width);
  }
  await viewport(1280,850);
  await click('#back-to-chat');
  ok(await visible('#messages') && !(await visible('#settings-panel')), 'Back to conversation restores chat');
  ok(await js("location.hash===''"), 'Returning to chat clears the Settings URL');
  await js("document.querySelector('#message-input').value='Unsent draft'");
  await click('#settings-button'); await click('#back-to-chat');
  ok(await js("document.querySelector('#message-input').value==='Unsent draft'"), 'Settings preserves the unsent conversation draft');
  await click('#settings-button'); await session('A quieter week');
  await expectEventually("!document.querySelector('#messages').hidden && document.querySelector('#messages').textContent.includes('Leave two evenings open.')", 'Session selection did not leave Settings');
  await click('#settings-button'); await click('#new-chat');
  ok(!(await visible('#settings-panel')) && await visible('#welcome'), 'New conversation leaves Settings');
  await viewport(390,640); await click('#sidebar-toggle'); await click('#settings-button');
  ok(!(await visible('#sidebar-resize')), 'Sidebar resizing stays hidden on phones');
  ok(await visible('#settings-panel') && await visible('#settings-title') && !(await visible('#session-sidebar')), 'Phone gear opens the named Settings screen and closes the sidebar');
  await expectEventually("!document.querySelector('#usage-panel').hidden && !document.querySelector('#usage-refresh').disabled", 'Phone usage load unfinished');
  await js("document.querySelector('#settings-panel').scrollTop=document.querySelector('#settings-panel').scrollHeight");
  ok(await js("document.querySelector('#logout-button').getBoundingClientRect().bottom<=innerHeight && document.querySelector('#logout-button').getBoundingClientRect().top>=60"), 'Phone settings scroll exposes the sign-out button');
  await click('#back-to-chat'); await viewport(1280,850);
  ok(!(await js("!!document.querySelector('#conversation-list img')")), 'Conversation titles are text, not injected HTML');
  await session('A quieter week');
  await expectEventually("document.querySelector('#messages').textContent.includes('Leave two evenings open.')", 'Saved conversation did not load');
  ok(await js("document.querySelector('.message.assistant .sender').firstChild.textContent==='Daemon' && document.querySelector('.message.user .sender').firstChild.textContent==='You' && !!document.querySelector('.message.user .sender .message-actions-toggle')"), 'Saved messages display Daemon and preserve You beside the compact action menu');
  ok(await js("document.querySelector('#conversation-list [aria-current=\"true\"] .session-title')?.textContent==='A quieter week'"), 'The selected saved conversation keeps its title in the sidebar');

  await click('#account-menu-toggle');
  ok(await visible('#account-menu'), 'Account menu retains a Settings shortcut');
  await click('#manage-connections');
  await expectEventually("!document.querySelector('#account-select').disabled && !document.querySelector('#check-chatgpt').disabled", 'Settings connection refresh unfinished');
  ok(!(await visible('#account-menu')), 'Settings shortcut closes the old account popup');
  ok(await visible('#account-select'), 'Connected provider account selector remains available');
  profileFailure = true;
  await changeAccount('p2');
  await expectEventually("!document.querySelector('#provider-error').hidden && !document.querySelector('#account-select').disabled", 'Provider change failure not recoverable');
  ok(await visible('#provider-error'), 'Provider selection failure stays next to account controls');
  profileFailure = false;
  await changeAccount('p2');
  await expectEventually("document.querySelector('#account-select').value==='p2' && !document.querySelector('#account-select').disabled", 'Provider selection retry failed');
  ok(activeProfile === 'p2', 'Provider selection retry refreshes the actual selected account');
  disconnectFailure = true;
  const disconnectCalls = () => calls.filter(call => call.path === '/api/auth/disconnect').length;
  const beforeDisconnect = disconnectCalls();
  await click('#disconnect-chatgpt');
  ok(await js("document.querySelector('#disconnect-dialog').open && document.querySelector('#disconnect-account').textContent.includes('Other · other@example.com')"), 'Disconnect confirmation names the active account');
  ok(await js("document.activeElement.id==='cancel-disconnect' && document.querySelector('#account-select').disabled"), 'Confirmation focuses Cancel and locks account switching');
  await click('#cancel-disconnect');
  await expectEventually("!document.querySelector('#disconnect-chatgpt').disabled", 'Cancel did not unlock controls');
  ok(disconnectCalls() === beforeDisconnect, 'Cancel performs no disconnect request');
  await click('#disconnect-chatgpt');
  await cdp('Input.dispatchKeyEvent', {type:'keyDown',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  await cdp('Input.dispatchKeyEvent', {type:'keyUp',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  await expectEventually("!document.querySelector('#disconnect-dialog').open && !document.querySelector('#disconnect-chatgpt').disabled", 'Escape did not cancel disconnect');
  ok(disconnectCalls() === beforeDisconnect, 'Escape performs no disconnect request');
  await click('#disconnect-chatgpt');
  activeProfile = 'p1'; // Another browser tab changes the active account after confirmation opens.
  await confirmChange();
  await expectEventually("document.querySelector('#provider-error').textContent.includes('account changed') && document.querySelector('#account-select').value==='p1' && !document.querySelector('#account-select').disabled", 'Stale account confirmation did not recover');
  ok(providerProfiles.every(p => p.connected), 'Stale named confirmation disconnects neither account');
  // A real in-flight chat reauthorization refresh must not retarget an open confirmation.
  disconnectFailure = false;
  chatFailure = true; chatErrorAction = 'reauthorize'; chatDelay = 800;
  const chatsBeforeConfirmation = calls.filter(call => call.path === '/api/chat').length;
  await js("document.querySelector('#message-input').value='Refresh during disconnect confirmation';document.querySelector('#chat-form').requestSubmit()");
  await until(() => calls.filter(call => call.path === '/api/chat').length > chatsBeforeConfirmation, 'Background chat request did not start');
  await click('#disconnect-chatgpt');
  ok(await js("document.querySelector('#disconnect-dialog').open && document.querySelector('#disconnect-account').textContent.includes('Personal · personal@example.com')"), 'Background-refresh confirmation initially names Personal');
  activeProfile = 'p2'; // Another tab changes the server selection before reauthorization refreshes it.
  await expectEventually("document.querySelector('#account-select').value==='p2' && !document.querySelector('#send-button').disabled", 'Chat reauthorization did not refresh the account while confirmation was open');
  ok(await js("document.querySelector('#disconnect-dialog').open && document.querySelector('#disconnect-account').textContent.includes('Personal · personal@example.com')"), 'Background refresh leaves the confirmed account name unchanged');
  chatFailure = false; chatErrorAction = 'manage_usage'; chatDelay = 0;
  const profilesBeforeConfirmation = calls.filter(call => call.path === '/api/auth/profiles').length;
  const disconnectsBeforeConfirmation = disconnectCalls();
  await confirmChange();
  await until(() => disconnectCalls() > disconnectsBeforeConfirmation && calls.findLast(call => call.path === '/api/auth/disconnect').status, 'Background-refresh confirmation was not submitted');
  const refreshedConfirmation = calls.findLast(call => call.path === '/api/auth/disconnect');
  assert.equal(refreshedConfirmation.payload.profile_id, 'p1', 'Background refresh must submit Personal (p1), not the refreshed Other (p2)');
  ok(refreshedConfirmation.status === 409 && providerProfiles.every(p => p.connected), 'Background-refresh stale confirmation returns 409 and leaves both accounts connected');
  await expectEventually("document.querySelector('#provider-error').textContent.includes('account changed') && document.querySelector('#account-select').value==='p2' && !document.querySelector('#account-select').disabled", 'Background-refresh conflict did not recover the Settings UI');
  ok(calls.filter(call => call.path === '/api/auth/profiles').length > profilesBeforeConfirmation, 'Background-refresh conflict reloads the account state');
  // Cancel a new Other confirmation, then reopen Personal: no previous target may leak.
  await click('#disconnect-chatgpt');
  ok(await js("document.querySelector('#disconnect-account').textContent.includes('Other · other@example.com')"), 'Reopened confirmation names the refreshed account');
  await click('#cancel-disconnect');
  await expectEventually("!document.querySelector('#account-select').disabled", 'Reopened confirmation cancel did not unlock account switching');
  await changeAccount('p1');
  await expectEventually("document.querySelector('#account-select').value==='p1' && !document.querySelector('#account-select').disabled", 'Could not select Personal after cancel');
  disconnectFailure = true;
  await click('#disconnect-chatgpt');
  ok(await js("document.querySelector('#disconnect-account').textContent.includes('Personal · personal@example.com')"), 'Cancel and reopen resets the named confirmation target');
  await confirmChange();
  await expectEventually("document.querySelector('#provider-error').textContent.includes('disconnect failure') && !document.querySelector('#account-select').disabled", 'Reopened confirmation failure did not recover');
  ok(calls.findLast(call => call.path === '/api/auth/disconnect').payload.profile_id === 'p1' && providerProfiles.every(p => p.connected), 'Cancel and reopen submits only the newly confirmed account');
  await changeAccount('p2');
  await expectEventually("document.querySelector('#account-select').value==='p2' && !document.querySelector('#account-select').disabled", 'Could not restore second account');
  await click('#disconnect-chatgpt');
  await confirmChange();
  await expectEventually("!document.querySelector('#provider-error').hidden && !document.querySelector('#disconnect-chatgpt').disabled", 'Disconnect failure not recoverable');
  ok(await visible('#disconnect-chatgpt'), 'Failed provider disconnect preserves the retry action');
  disconnectFailure = false;
  remoteRevoked = false;
  await click('#disconnect-chatgpt'); await confirmChange();
  await expectEventually("document.querySelector('#provider-feedback').textContent.includes('remote revocation was not confirmed') && !document.querySelector('#connect-chatgpt').disabled", 'Remote revocation warning missing');
  ok(calls.findLast(call => call.path === '/api/auth/disconnect').payload.profile_id === 'p2', 'Disconnect submits the exact confirmed account');
  ok(await js("document.querySelector('#connection-badge').textContent==='Not connected' && document.querySelector('#disconnect-chatgpt').hidden && !document.querySelector('#connect-chatgpt').hidden"), 'Successful local disconnect removes connected indicators and offers reconnect');
  ok(providerProfiles[0].connected && authenticated, 'Disconnect preserves the other account and Agent sign-in');
  authorizationFailure = true;
  authorizationDelay = 200;
  const startsBeforeFailure = calls.filter(call => call.path === '/auth/start').length;
  await click('#connect-chatgpt');
  ok(await js("!document.querySelector('#disconnect-dialog').open && document.querySelector('#connect-chatgpt').disabled && document.querySelector('#check-chatgpt').disabled"), 'Local authorization starts directly without a password dialog and locks overlapping actions');
  await click('#connect-chatgpt');
  await expectEventually("document.querySelector('#provider-error').textContent.includes('authorization start unavailable') && !document.querySelector('#connect-chatgpt').disabled", 'Authorization failure was not shown inline for retry');
  ok(calls.filter(call => call.path === '/auth/start').length === startsBeforeFailure + 1, 'Double-clicking connect cannot create duplicate authorization starts');
  authorizationFailure = false;
  authorizationDelay = 0;
  await click('#connect-chatgpt');
  await expectEventually("document.querySelector('#usage-device').hidden && document.querySelector('#connection-badge').textContent==='Connected' && !document.querySelector('#check-chatgpt').disabled", 'Reconnection approval did not refresh the connection');
  ok(calls.some(call => call.path === '/auth/start' && call.query === ''), 'Reconnect uses the existing ChatGPT authorization route');
  await click('#settings-button');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Settings refresh unfinished');
  connectionDelay = 750;
  const checksBeforeKeyboard = calls.filter(call => call.path === '/api/auth/status').length;
  await cdp('Page.bringToFront');
  await js("document.querySelector('#check-chatgpt').focus()");
  await cdp('Input.dispatchKeyEvent',{type:'keyDown',key:'Enter',code:'Enter',windowsVirtualKeyCode:13,text:'\r',unmodifiedText:'\r'});
  await cdp('Input.dispatchKeyEvent',{type:'keyUp',key:'Enter',code:'Enter',windowsVirtualKeyCode:13});
  await expectEventually("document.querySelector('#check-chatgpt').disabled", 'Keyboard Enter did not start refreshing the pill');
  ok(await js("document.querySelector('#check-chatgpt').disabled && document.querySelector('#check-chatgpt').textContent==='Checking…' && document.querySelector('#check-chatgpt').getAttribute('aria-busy')==='true' && !!document.querySelector('#check-chatgpt svg') && document.querySelector('#disconnect-chatgpt').disabled"), 'Keyboard refresh shows a busy pill and prevents overlapping account mutations');
  await click('#check-chatgpt');
  await expectEventually("document.querySelector('#provider-feedback').textContent==='Connection status refreshed.' && !document.querySelector('#check-chatgpt').disabled", 'Connection check did not finish');
  ok(calls.filter(call => call.path === '/api/auth/status').length === checksBeforeKeyboard + 1, 'Repeated activation while refreshing sends only one status request');
  connectionDelay = 0;
  const statusCallsBeforeRestore = calls.filter(call => call.path === '/api/auth/status').length;
  await js("window.dispatchEvent(new PageTransitionEvent('pageshow',{persisted:true}))");
  await until(() => calls.filter(call => call.path === '/api/auth/status').length > statusCallsBeforeRestore, 'Restored page did not refresh its status');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Restored page did not recheck sign-in and unlock connection controls');
  modelsDelay = 400;
  const modelsBeforeCheck = calls.filter(call=>call.path==='/api/models').length;
  await click('#check-chatgpt');
  await until(()=>calls.filter(call=>call.path==='/api/models').length > modelsBeforeCheck, 'Model refresh did not start');
  ok(await js("document.querySelector('#account-select').disabled && document.querySelector('#disconnect-chatgpt').disabled"), 'Account mutations remain locked through the model-loading phase of a connection check');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Delayed model refresh stuck');
  modelsDelay = 0;
  connectionStatusFailure = true;
  await click('#check-chatgpt');
  await expectEventually("document.querySelector('#connection-badge').textContent==='Unavailable' && !document.querySelector('#provider-error').hidden && !document.querySelector('#check-chatgpt').disabled", 'Status failure did not replace success badge');
  connectionStatusFailure = false; profilesFailure = true;
  await click('#check-chatgpt');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Profile failure check stuck');
  ok(await js("document.querySelector('#connection-badge').textContent==='Unavailable' && document.querySelector('#account-select').hidden"), 'Profile list failure has no false connected badge or selectable stale account');
  profilesFailure = false; modelsFailure = true;
  await click('#check-chatgpt');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Model failure check stuck');
  ok(await js("document.querySelector('#model-select').disabled && document.querySelector('#connection-status').textContent.includes('model list could not be loaded')"), 'Model failure is distinguished from authorization failure');
  modelsFailure = false;
  Object.assign(providerProfiles[1], {connected:false, oauth_selected:true, plan_usage_enabled:false});
  await click('#check-chatgpt');
  await expectEventually("document.querySelector('#connection-badge').textContent==='Sign-in required' && !document.querySelector('#check-chatgpt').disabled", 'Expired connection not shown');
  ok(await js("document.querySelector('#connect-chatgpt').textContent.includes('Reconnect')"), 'Expired authorization offers reconnect');
  Object.assign(providerProfiles[1], {connected:true, plan_usage_enabled:false});
  await click('#check-chatgpt');
  await expectEventually("document.querySelector('#connection-badge').textContent==='Permission required' && !document.querySelector('#check-chatgpt').disabled", 'Missing plan permission not shown');
  ok(await js("document.querySelector('#connect-chatgpt').textContent.includes('permissions')"), 'Missing plan permission offers permission review');
  Object.assign(providerProfiles[1], {connected:true, plan_usage_enabled:true});
  await click('#check-chatgpt');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Connection recovery stuck');
  const savedProfiles = providerProfiles.splice(0);
  activeProfile = '';
  await click('#check-chatgpt');
  await expectEventually("document.querySelector('#connection-badge').textContent==='Not connected' && !document.querySelector('#check-chatgpt').disabled", 'Empty subscription state missing');
  ok(await js("document.querySelector('#usage-panel').hidden"), 'Allowance is hidden without an active conversation profile');
  ok(await js("document.querySelector('#account-select').hidden && document.querySelector('#add-chatgpt-account').hidden && !document.querySelector('#connect-chatgpt').hidden"), 'First-time connection offers authorization without a stale selector');
  authorizationAutoApprove=false;
  await click('#connect-chatgpt');
  await expectEventually("!document.querySelector('#usage-device').hidden && document.querySelector('#usage-code').textContent==='TEST-CODE' && !document.querySelector('#usage-cancel').disabled", 'First-time login did not show its device code before active profile selection');
  ok(activeProfile==='' && await js("document.querySelector('#usage-panel').hidden && document.querySelector('#usage-device').getClientRects().length>0 && !document.querySelector('#usage-device').closest('#usage-panel')"), 'First device code remains visible independently of the hidden Allowance section');
  const firstQuery='?profile_id=first&connection_id=u-first';
  const firstReads=calls.filter(c=>c.path==='/api/usage/status' && c.query===firstQuery).length;
  let releaseDevicePoll;
  devicePollGate=new Promise(resolve=>{releaseDevicePoll=resolve;});
  try {
    await until(()=>calls.filter(c=>c.path==='/api/usage/status' && c.query===firstQuery).length>firstReads,'First-time device polling must target the captured pending profile and connection');
    ok(await js("document.querySelector('#usage-cancel').disabled"), 'Device cancellation stays locked while its status read is in flight');
  } finally { releaseDevicePoll(); devicePollGate=null; }
  await expectEventually("!document.querySelector('#usage-cancel').disabled", 'First-time device poll did not finish');
  await click('#usage-cancel');
  await expectEventually("document.querySelector('#usage-device').hidden && !document.querySelector('#check-chatgpt').disabled", 'First-time device cancel failed');
  ok(calls.findLast(c=>c.path==='/api/usage/cancel').payload.profile_id==='first' && activeProfile==='', 'First-time cancellation uses the pending profile without selecting another account');
  providerProfiles.splice(0); usageRecords.delete('first'); authorizationAutoApprove=true;
  providerProfiles.push(...savedProfiles); activeProfile = 'p2';
  await click('#check-chatgpt');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Restored profiles check stuck');
  activeProfile = '';
  await click('#check-chatgpt');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'No-active profile check stuck');
  ok(await js("document.querySelector('#connection-badge').textContent==='Not connected'"), 'Saved accounts without an active account are not falsely labeled as pending authorization');
  activeProfile = 'p2';
  await click('#check-chatgpt');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Active profile check stuck');
  await click('#add-chatgpt-account');
  await expectEventually("document.querySelector('#account-select')?.value==='p3' && !document.querySelector('#check-chatgpt').disabled", 'Add-account route handoff failed');
  ok(calls.some(call => call.path === '/auth/start' && call.query === '?mode=add'), 'Add account uses the dedicated authorization mode');
  providerProfiles.push({id:'pending',label:'Incomplete',registration_pending:true,oauth_selected:true}, {id:'pending-two',label:'Other incomplete',registration_pending:true,oauth_selected:true});
  activeProfile = '';
  await click('#settings-button');
  await expectEventually("document.querySelector('#account-select').options.length===6 && !document.querySelector('#account-select').disabled", 'Pending account not loaded');
  ok(await js("document.querySelector('#connection-badge').textContent==='Awaiting sign-in'"), 'Incomplete registrations are explicitly labeled pending');
  const beforeResume = calls.filter(call=>call.path==='/auth/start').length;
  await click('#connect-chatgpt');
  await expectEventually("document.querySelector('#provider-error')?.textContent.includes('Select the incomplete')", 'Ambiguous pending authorization must request account selection');
  ok(calls.filter(call=>call.path==='/auth/start').length === beforeResume, 'Multiple incomplete accounts do not resume an arbitrary registration');
  await changeAccount('pending');
  await expectEventually("document.querySelector('#account-select')?.value==='pending' && !document.querySelector('#check-chatgpt').disabled", 'Pending account resume failed');
  ok(calls.some(call => call.path === '/auth/start' && call.query === '?mode=retry&profile_id=pending'), 'Incomplete account resumes its exact authorization without selecting it prematurely');
  ok(calls.filter(call => call.path === '/auth/start').every(call => call.method === 'POST' && !call.query.includes('password') && !call.payload.keys.includes('password')), 'Every local authorization start uses POST without submitting an Agent password');
  remoteRevoked = true;
  await click('#settings-button');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Settings refresh unfinished');
  await click('#disconnect-chatgpt'); await confirmChange();
  await expectEventually("document.querySelector('#provider-feedback').textContent==='Disconnected from ChatGPT on this host.' && !document.querySelector('#check-chatgpt').disabled", 'Confirmed disconnect success missing');
  ok(await js("!document.querySelector('#provider-feedback').classList.contains('warning')"), 'Confirmed remote revocation shows success rather than a warning');
  await click('#connect-chatgpt');
  await expectEventually("document.querySelector('#account-select')?.value==='pending' && !document.querySelector('#check-chatgpt').disabled", 'Reconnect after confirmed disconnect failed');
  await click('#new-chat');
  ok(await visible('#welcome'), 'New conversation resets the conversation view');
  ok(!(await visible('#conversation-save-status')), 'An unsaved new conversation does not claim to be saved');
  let releasePrepare, releaseChatReply;
  prepareChatGate = new Promise(resolve => { releasePrepare = resolve; });
  chatReplyGate = new Promise(resolve => { releaseChatReply = resolve; });
  try {
    await js("document.querySelector('#message-input').value='A test conversation';document.querySelector('#model-select').value='test-two';document.querySelector('#model-select').dispatchEvent(new Event('change'));document.querySelector('#chat-form').requestSubmit()");
    await expectEventually("document.querySelector('#send-button').disabled && document.querySelector('#notice').textContent.includes('Preparing response')", 'Preparation loading state missing');
    ok(await js("!document.querySelector('.inspect-run')"), 'Preparation does not claim an inference run has started');
    releasePrepare();
    await until(() => {
      const call = calls.findLast(call => call.path === '/api/chat' && call.payload?.messages.at(-1)?.content === 'A test conversation');
      return call && runs.has(call.payload.run_id);
    }, 'The fixture did not start the prepared chat run');
    await expectEventually("!!document.querySelector('.inspect-run')", 'Running chat did not render its inspector action');
    ok(await js("!document.querySelector('.message.assistant .copy-reply')"), 'A pending response can be inspected without offering to copy Thinking…');
    await inspectRun(js);
    await expectEventually("document.querySelector('#run-state').textContent==='Running'", 'Pending model call did not expose its real running trace');
    ok(await js("document.querySelector('#run-inspector').textContent.includes('Waiting for response')"), 'Inspector can monitor an in-flight request');
    await screenshot('agent-run-inspector-running');
    await click('#run-close');
    await click('#new-chat');
    await session('Dinner ideas');
  } finally {
    releasePrepare();
    releaseChatReply();
    prepareChatGate = null;
    chatReplyGate = null;
  }
  await expectEventually("document.querySelector('#messages').textContent.includes('A real UI response')", 'Chat response missing');
  await expectEventually("document.querySelector('#conversation-list [aria-current=\"true\"] .session-title')?.textContent==='A test conversation'", 'New chat title did not appear in the sidebar');
  ok(await js("document.querySelector('.message.user .message-text')?.textContent==='A test conversation'") && !(await visible('.workspace-header')) && !(await visible('#notice')), 'Newly saved chats keep the prompt without restoring the desktop title or Saved notice');
  ok(await js("document.querySelector('.message.assistant h2')?.textContent==='A formatted reply'"), 'New model replies use the same formatted renderer as saved conversations');
  const resourceTableRendered = `(() => {
    const table = document.querySelector('.message.assistant table');
    if (!table) return false;
    const headers = [...table.querySelectorAll('thead th[scope="col"]')].map(cell => cell.textContent);
    const rows = [...table.querySelectorAll('tbody tr')];
    return headers.join(',') === 'Goal,Source,Why start there' && rows.length === 5
      && rows.every(row => row.cells.length === 3)
      && rows[0].cells[1].querySelector('a')?.textContent === 'Google AI Essentials'
      && rows[4].cells[2].textContent === 'A project-first course for people who already know some Python.';
  })()`;
  ok(await js(resourceTableRendered), 'New assistant replies render Markdown resource tables with column headers and linked cells');
  const chatCall = calls.findLast(call => call.path === '/api/chat');
  const prepareCall = calls.findLast(call => call.path === '/api/research/tasks');
  assert.ok(calls.indexOf(prepareCall)<calls.indexOf(chatCall));
  assert.deepEqual(chatCall.payload,prepareCall.payload,'Ordinary chat sends the exact prepared payload without a task ID');
  ok(chatCall.payload.model === 'test-two' && chatCall.payload.conversation_id === '', 'Composer sends selected model and correct conversation identity');
  ok(typeof chatCall.payload.run_id==='string' && /^[a-f0-9-]{36}$/.test(chatCall.payload.run_id) && chatCall.payload.omitted_messages===0, 'Composer sends a bounded correlation ID and reports context omissions');
  await inspectRun(js);
  await expectEventually("document.querySelector('#run-state').textContent==='Completed'", 'Completed trace unavailable');
  await click('#run-close');
  ok(await js("!document.querySelector('#disconnect-dialog').open"), 'Ordinary model choice and chat do not ask for a connection password');
  ok(await js("!!document.querySelector('#conversation-list [aria-current=\"true\"]')"), 'Newly saved chat is selected in session history');
  await cdp('Page.reload');
  await expectEventually("document.querySelector('#model-select').value==='test-two'", 'Model preference missing after reload');
  await expectEventually("Array.from(document.querySelectorAll('#conversation-list .session')).some(button=>!button.disabled && button.textContent.includes('A test conversation'))", 'Saved conversation missing after reload');
  await session('A test conversation');
  await expectEventually("document.querySelector('#messages').textContent.includes('A real UI response')", 'Saved messages missing after reload');
  ok(await js("document.querySelector('.message.assistant strong')?.textContent==='two evenings'"), 'Formatting survives loading the saved original Markdown after reload');
  ok(await js(resourceTableRendered), 'Reopening a saved reply renders the same resource table');
  for (const [width, height] of [[1280, 850], [390, 844], [320, 640]]) {
    await viewport(width, height);
    ok(await js(`(() => {
      const table = document.querySelector('.message.assistant table');
      const scroller = table.parentElement;
      const thread = document.querySelector('#messages');
      return document.documentElement.scrollWidth <= innerWidth && thread.scrollWidth <= thread.clientWidth
        && getComputedStyle(scroller).overflowX === 'auto' && scroller.tabIndex === 0
        && (scroller.scrollWidth > scroller.clientWidth) === (innerWidth < 700);
    })()`), `Table overflow stays within a keyboard-accessible container at ${width}px`);
  }
  await js("document.querySelector('.message.assistant table').parentElement.focus()");
  await cdp('Input.dispatchKeyEvent', { type: 'keyDown', key: 'ArrowRight', code: 'ArrowRight', windowsVirtualKeyCode: 39 });
  await cdp('Input.dispatchKeyEvent', { type: 'keyUp', key: 'ArrowRight', code: 'ArrowRight', windowsVirtualKeyCode: 39 });
  await expectEventually("document.querySelector('.message.assistant table').parentElement.scrollLeft > 0", 'The focused table does not scroll with the keyboard');
  await viewport(1280, 850);
  ok(true, 'Model preference and saved conversation survive page reload');
  await inspectRun(js);
  await expectEventually("document.querySelector('#run-state').textContent==='Completed'", 'Trace association did not survive reload');
  await click('#run-close');
  listFailure = true;
  await cdp('Page.reload');
  await expectEventually("document.querySelector('#conversation-list').textContent.includes('Saved conversations could not be loaded.')", 'History failure not shown');
  listFailure = false;
  await js("Array.from(document.querySelectorAll('#conversation-list button')).find(b=>b.textContent==='Retry').click()");
  await expectEventually("document.querySelectorAll('#conversation-list .session').length===4", 'History retry failed');
  ok(true, 'History load failure exposes a working retry');
  loadFailure = true;
  await session('Dinner ideas');
  await expectEventually("document.querySelector('#notice').classList.contains('error')", 'Conversation error missing');
  loadFailure = false;
  await session('Dinner ideas');
  await expectEventually("document.querySelector('#messages').textContent.includes('Try rice')", 'Conversation retry failed');
  ok(true, 'Failed conversation load can be retried');
  loadDelay = 250;
  await session('A quieter week'); await click('#new-chat');
  await expectEventually("document.querySelector('#messages').textContent.includes('Leave two evenings open.')", 'Inflight selection lost');
  ok(!(await visible('#welcome')), 'In-flight conversation load cannot overwrite a new-chat reset');
  loadDelay = 0;
  chatFailure = true; await click('#new-chat');
  await js("document.querySelector('#message-input').value='Failure test';document.querySelector('#chat-form').requestSubmit()");
  await expectEventually("!!document.querySelector('#notice a')", 'Usage action missing');
  ok(await visible('#notice'), 'Request failures remain visible above the composer');
  ok(await js("document.querySelector('#notice a').href==='https://chatgpt.com/settings/usage'"), 'Provider usage errors retain the actionable usage link');
  await inspectRun(js);
  await expectEventually("document.querySelector('#run-state').textContent==='Failed'", 'Failed request trace unavailable');
  await click('#run-tab-model');
  ok(await js("!document.querySelector('#run-error').hidden && document.querySelector('#run-error').textContent.includes('Fixture provider failure') && !document.querySelector('#run-state').classList.contains('completed')"), 'Failed model calls remain inspectable without a success indicator');
  await screenshot('agent-run-inspector-failed');
  await click('#run-close');
  chatDelay = 0;
  chatFailure = false;
  await session('A test conversation');
  await expectEventually("document.querySelector('#messages').textContent.includes('A real UI response')", 'Saved chat missing');
  await screenshot('agent-chat-desktop');
  // Stress both independently scrolling panes with realistic long content.
  await js("for(let i=0;i<100;i++){const row=document.createElement('button');row.textContent='Additional session '+i;document.querySelector('#conversation-list').append(row)}for(let i=0;i<80;i++){const p=document.createElement('p');p.textContent='Long conversation content '.repeat(8);document.querySelector('#messages').append(p)}");
  for (const [width, height] of [[1280,850],[1024,600],[390,844],[390,640]]) {
    await viewport(width,height);
    ok(await js('document.documentElement.scrollWidth<=innerWidth && document.documentElement.scrollHeight<=innerHeight'), `Workspace has no outer overflow at ${width}x${height}`);
    ok(await js("document.querySelector('#send-button').getBoundingClientRect().bottom<=innerHeight"), `Composer remains visible at ${width}x${height}`);
  }
  await click('#sidebar-toggle');
  ok(await visible('#session-sidebar'), 'Phone menu opens session history');
  ok(await js("document.activeElement.id==='new-chat'"), 'Opening the phone menu focuses navigation, not the search textbox');
  await drag('#conversation-search-toggle', 0, 0);
  ok(await visible('#app-version') && await js("document.querySelector('#app-version').getBoundingClientRect().bottom <= innerHeight && document.querySelector('#app-version').getBoundingClientRect().top >= document.querySelector('.account-row').getBoundingClientRect().bottom"), 'Phone sidebar keeps the build version below the user and inside the viewport');
  ok(await js("document.querySelector('#sidebar-toggle').getAttribute('aria-expanded')==='true'"), 'Phone toggle announces expanded state');
  await screenshot('agent-chat-phone-menu');
  await click('#sidebar-backdrop');
  ok(!(await visible('#session-sidebar')), 'Phone backdrop closes session history');
  await click('#sidebar-toggle');
  await cdp('Input.dispatchKeyEvent',{type:'keyDown',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  await cdp('Input.dispatchKeyEvent',{type:'keyUp',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});
  ok(!(await visible('#session-sidebar')), 'Escape closes phone navigation');
  await click('#sidebar-toggle'); await session('Dinner ideas');
  await expectEventually("document.querySelector('#messages').textContent.includes('Try rice')", 'Mobile selection failed');
  ok(!(await visible('#session-sidebar')), 'Choosing a session closes the phone menu');
  await screenshot('agent-chat-phone');
  // An intercepted non-loopback origin exercises remote connection management without external services.
  const remoteCalls = [];
  socket.addEventListener('message', async event => {
    const data = JSON.parse(event.data);
    if (data.method !== 'Fetch.requestPaused') return;
    const {requestId, request} = data.params;
    const remoteURL = new URL(request.url);
    remoteCalls.push({path:remoteURL.pathname,method:request.method});
    try {
      const response = await fetch(origin + remoteURL.pathname + remoteURL.search, {
        method: request.method,
        headers: { 'Content-Type': request.headers['Content-Type'] || 'application/json' },
        body: request.method === 'GET' ? undefined : request.postData,
      });
      const body = Buffer.from(await response.arrayBuffer()).toString('base64');
      await cdp('Fetch.fulfillRequest', {requestId,responseCode:response.status,responseHeaders:[{name:'Content-Type',value:response.headers.get('content-type') || 'text/plain'}],body});
    } catch (error) { runtimeErrors.push(error.message); await cdp('Fetch.failRequest',{requestId,errorReason:'Failed'}); }
  });
  await cdp('Fetch.enable', {patterns:[{urlPattern:'http://agent.invalid/*',requestStage:'Request'}]});
  await viewport(1280,850);
  await cdp('Page.navigate',{url:'http://agent.invalid/'});
  await expectEventually("document.querySelector('#chat-app') && !document.querySelector('#chat-app').hidden && !document.querySelector('#check-chatgpt').disabled", 'Remote workspace did not load');
  await click('#settings-button');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Remote status refresh unfinished');
  ok(await js("document.querySelector('#connect-chatgpt').hidden && !document.querySelector('#add-chatgpt-account').hidden && !document.querySelector('#disconnect-chatgpt').hidden && !document.querySelector('#account-select').hidden && !document.querySelector('#remote-connection-help') && document.querySelector('#connection-status').hidden"), 'Remote connection exposes the same account actions without localhost guidance');
  authorizationAutoApprove=false;
  await click('#add-chatgpt-account');
  await expectEventually("!document.querySelector('#usage-device').hidden && !document.querySelector('#usage-cancel').disabled", 'Remote add-account start did not show device code');
  ok(remoteCalls.some(c=>c.path==='/auth/start' && c.method==='POST') && await js("!document.querySelector('#disconnect-dialog').open && document.querySelector('#usage-code').textContent==='TEST-CODE' && document.querySelector('#usage-verification').href==='https://auth.openai.com/codex/device'"), 'Remote device sign-in uses the same primary connection without an Agent password');
  await screenshot('agent-panel-remote-connected');
  for (const [width, height] of [[1280,850],[390,640],[320,640]]) {
    await viewport(width, height);
    ok(await js("document.querySelector('#settings-panel').scrollWidth<=document.querySelector('#settings-panel').clientWidth && document.documentElement.scrollWidth<=innerWidth && document.querySelector('#usage-cancel').getBoundingClientRect().height>=44 && !document.querySelector('#usage-device').closest('#usage-panel')"), `Remote device-code actions fit ${width}px and stay outside Allowance`);
    await screenshot('agent-connection-action-row-' + width);
  }
  await click('#usage-cancel'); authorizationAutoApprove=true;
  await expectEventually("document.querySelector('#usage-device').hidden && !document.querySelector('#check-chatgpt').disabled", 'Remote device cancel failed');
  await viewport(1280,850);
  connectionStatusFailure = true;
  await click('#check-chatgpt');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Status failure refresh stuck');
  ok(await js("document.querySelector('#connection-badge').textContent==='Unavailable' && !document.querySelector('#remote-connection-setup')"), 'Remote status failure is actionable without stale localhost guidance');
  await screenshot('agent-panel-unavailable');
  connectionStatusFailure = false;
  await click('#check-chatgpt');
  await expectEventually("!document.querySelector('#check-chatgpt').disabled", 'Remote status check stuck');
  ok(await js("!document.querySelector('#disconnect-dialog').open"), 'Remote status checks do not require password confirmation');
  await changeAccount('p1');
  await expectEventually("document.querySelector('#account-select').value==='p1' && !document.querySelector('#check-chatgpt').disabled", 'Remote password-confirmed switch did not finish');
  ok(activeProfile === 'p1' && remoteCalls.some(call => call.path === '/api/auth/profiles/active' && call.method === 'POST'), 'Remote password-confirmed switch uses the real UI request path');
  await click('#disconnect-chatgpt');
  await screenshot('agent-connection-confirmation-desktop');
  await viewport(390,640);
  ok(await js("document.querySelector('#disconnect-dialog').getBoundingClientRect().right<=innerWidth && document.querySelector('#confirm-disconnect').getBoundingClientRect().bottom<=innerHeight && document.documentElement.scrollWidth<=innerWidth"), 'Password confirmation fits the phone viewport with actions visible');
  await screenshot('agent-connection-confirmation-phone');
  await confirmChange();
  await expectEventually("document.querySelector('#disconnect-chatgpt').hidden && !document.querySelector('#check-chatgpt').disabled", 'Remote password-confirmed disconnect failed');
  ok(!providerProfiles.find(p => p.id === 'p1').connected && authenticated, 'Remote disconnect changes only the selected connection and preserves Agent sign-in');
  ok(await js("!document.querySelector('#connect-chatgpt').hidden && !document.querySelector('#provider-actions').hidden && !document.querySelector('#local-connection-address')"), 'Disconnected remote users can reconnect directly from their current device');
  await click('#connect-chatgpt');
  await expectEventually("document.querySelector('#usage-device').hidden && document.querySelector('#connection-badge').textContent==='Connected' && !document.querySelector('#check-chatgpt').disabled && !document.querySelector('#model-select').disabled && document.querySelector('#usage-windows [role=meter]')?.getAttribute('aria-valuenow')==='68'", 'Remote device approval did not restore conversations and allowance');
  ok(providerProfiles.find(p=>p.id==='p1').connected && await js("!document.querySelector('#model-select').disabled && document.querySelector('#usage-windows [role=meter]')?.getAttribute('aria-valuenow')==='68'"), 'Remote approval refreshes the model picker and allowance without navigating away');
  for (const [width,height] of [[1280,850],[390,640],[360,640]]) {
    await viewport(width,height);
    ok(await js("document.documentElement.scrollWidth<=innerWidth && document.documentElement.scrollHeight<=innerHeight && document.querySelector('#settings-panel').scrollWidth<=document.querySelector('#settings-panel').clientWidth"), `Remote setup remains inside the settings scroll pane at ${width}x${height}`);
    if (width < 600) ok(await js("document.querySelector('#check-chatgpt').getBoundingClientRect().height>=44"), 'Phone refresh pill retains a 44px touch target');
    await js("document.querySelector('#settings-panel').scrollTop=0");
    await screenshot('agent-panel-remote-setup-' + width);
    await js("document.querySelector('#settings-panel').scrollTop=document.querySelector('#settings-panel').scrollHeight");
    ok(await js("document.querySelector('#logout-button').getBoundingClientRect().bottom<=innerHeight"), 'Settings below the setup checklist remain reachable by scrolling');
  }
  ok(remoteCalls.some(call => call.path === '/auth/start') && !remoteCalls.some(call => call.path === '/api/usage/connect'), 'Remote management uses exactly one device-code connection path');
  await screenshot('agent-settings-remote');
  await cdp('Page.navigate',{url:origin});
  await expectEventually("document.querySelector('#chat-app') && !document.querySelector('#chat-app').hidden && !document.querySelector('#check-chatgpt').disabled", 'Return to local workspace failed');
  await cdp('Fetch.disable');
  await viewport(1280,850); logoutFailure = true;
  await click('#settings-button'); await click('#logout-button');
  await expectEventually("!document.querySelector('#chat-app').hidden && !document.querySelector('#logout-button').disabled", 'Failed logout lost workspace');
  ok(authenticated, 'Failed sign-out preserves authenticated session');
  logoutFailure = false; await click('#logout-button');
  await expectEventually("!document.querySelector('#auth-gate').hidden", 'Successful sign-out did not return to login');
  const signedOutUsageCount=calls.filter(c=>c.path.startsWith('/api/usage/')).length;
  await new Promise(r=>setTimeout(r,2100));
  ok(calls.filter(c=>c.path.startsWith('/api/usage/')).length===signedOutUsageCount, 'Sign-out stops all usage polling');
  for (const [width,height] of [[1280,850],[390,844],[390,640]]) {
    await viewport(width,height);
    ok(await js('document.documentElement.scrollWidth<=innerWidth'), `Login fits width ${width}x${height}`);
    ok(await visible('#account-submit'), `Login submit remains reachable at ${width}x${height}`);
  }
  await screenshot('agent-login-phone');
  assert.deepEqual(runtimeErrors, [], 'No unhandled JavaScript errors');
  console.log('PASS all Focus / Quiet entry browser regressions (isolated API fixture)');
} finally {
  if (socket) socket.close();
  await stopTestBrowser(child);
  server.closeAllConnections();
  await new Promise(resolve => server.close(resolve));
  await rm(profile, { recursive: true, force: true, maxRetries: 10, retryDelay: 150 });
}

// Keep task-scoped consent/control coverage in the established UI test command.
await import('./research-ui.mjs');
await import('./research-settings-browser-selection.mjs');
await import('./research-settings-ui.mjs');
