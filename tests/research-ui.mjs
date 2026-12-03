// Dependency-free browser regression test for the actual embedded production page.
// Run with Node 22+ and UI_BROWSER pointing to a Chromium executable.
// All API data is confined to this local test server, never production storage.
import assert from 'node:assert/strict';
import { spawnTestBrowser, waitForTestBrowser, stopTestBrowser } from './browser-launcher.mjs';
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
let authenticated = true;
let authFailure = true;
let listFailure = false;
let loadFailure = false;
let chatFailure = false;
let chatErrorAction = 'manage_usage';
let logoutFailure = false;
let passwordFailure = false;
let chatDelay = 0;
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
let modelsDelay = 0;
let holdModels = null;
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
let researchSequence = 0;
const researchTasks = new Map();
let stopFailure = false, stopDelay = 0, searchAvailable = true;
let holdApproval = null, dropApproval = false, holdStop = null, holdPoll = null, holdChat = null;
let grants = [], revokeAckLost = false;
const query = '<img src=x onerror=window.unsafeResearch=true> exact model query';

let usageAvailable = true, usageDelay = 0, usageMutationDelay = 0, usageRefreshFailure = false, usageStatusFailure = false, usageConnectFailureOnce = false;
const usageRecords = new Map();
const usageStatus = id => structuredClone(usageRecords.get(id) || {profile_id:id,available:usageAvailable,state:usageAvailable?'disconnected':'unavailable',connection_id:'',identity_match:'unverified'});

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

  if (url.pathname === '/favicon.ico') { res.writeHead(204); res.end(); return; }
  if (['/api/auth/login', '/api/auth/register'].includes(url.pathname)) {
    // Drain but never record credentials, even though test values are synthetic.
    for await (const _ of req) {}
    if (authFailure) { json(401, { error: 'Test sign-in rejected. Please try again.' }); return; }
    authenticated = true; json(200, { id: 'demo-user', username: 'Browser Test' }); return;
  }
  if (url.pathname === '/api/auth/me') { json(authenticated ? 200 : 401, authenticated ? { id: 'demo-user', username: 'Browser Test' } : { error: 'Sign in to continue.' }); return; }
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
    const login={profile_id:target.id,connection_id:'u-'+target.id,login_id:'login-'+target.id,verification_url:'https://auth.openai.com/codex/device',user_code:'TEST-CODE',expires_at:Math.floor(Date.now()/1000)+600};
    usageRecords.set(target.id,{profile_id:target.id,available:true,state:'pending',connection_id:login.connection_id,login});
    json(200,login); return;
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
    if (!disconnectFailure) { const selected = providerProfiles.find(p => p.id === activeProfile); if (selected) Object.assign(selected, { connected: false, oauth_selected: false, plan_usage_enabled: false }); }
    json(disconnectFailure ? 500 : 200, disconnectFailure ? { error: 'Test disconnect failure.' } : { remote_revocation_confirmed: remoteRevoked }); return;
  }
  if (url.pathname.startsWith('/api/usage/')) {
    const action = url.pathname.split('/').pop();
    let payload = {};
    if (req.method === 'POST') { let text=''; for await (const chunk of req) text+=chunk; payload=JSON.parse(text); }
    const id = payload.profile_id || url.searchParams.get('profile_id');
    call.payload = {...payload}; delete call.payload.password; call.payloadKeys=Object.keys(payload);
    if (action !== 'status') await new Promise(r=>setTimeout(r,usageMutationDelay));
    if (action === 'status' && usageStatusFailure) { json(503,{error:'Fixture usage status unavailable.'}); return; }
    if (action === 'status') { const result=usageStatus(id); await new Promise(r=>setTimeout(r,usageDelay)); json(200,result); return; }
    if (id !== activeProfile) { json(409,{error:'Active account changed.'}); return; }
    const record=usageStatus(id);
    if ((payload.expected_connection_id ?? payload.connection_id) !== record.connection_id) { json(409,{error:'Usage connection changed.'}); return; }
    if (action === 'connect') Object.assign(record,{state:'pending',connection_id:'u-'+id,login:{login_id:'login-'+id,verification_url:'https://auth.openai.com/codex/device',user_code:'TEST-CODE',expires_at:Math.floor(Date.now()/1000)+600}});
    if (action === 'connect' && usageConnectFailureOnce) { usageConnectFailureOnce=false; Object.assign(record,{state:'expired',connection_id:'recovered-'+id}); delete record.login; usageRecords.set(id,record); json(503,{error:'Fixture device start failed after saving connection.'}); return; }
    if (action === 'cancel') { assert.equal(payload.login_id,record.login.login_id); Object.assign(record,{state:'disconnected',connection_id:''}); delete record.login; }
    if (action === 'refresh' && !usageRefreshFailure) record.snapshot = {fetched_at:Math.floor(Date.now()/1000),stale:false,windows:[{id:'custom',label:'Custom quota window',used_percent:32,window_minutes:180,reset_at:1900000000}]};
    if (action === 'refresh' && usageRefreshFailure) { Object.assign(record,{error:'Fixture usage refresh failed.',snapshot:{...record.snapshot,stale:true}}); usageRecords.set(id,record); json(200,record); return; }
    if (action === 'refresh') delete record.error;
    if (action === 'disconnect') {
      if (payload.password !== 'synthetic-test-only') { json(401,{error:'Agent password is incorrect.'}); return; }
      Object.assign(record,{state:'disconnected',connection_id:'',error:'Removed here; remote revocation is not guaranteed.'}); delete record.snapshot; delete record.identity;
    }
    usageRecords.set(id,record); json(200,record); return;
  }
  if (url.pathname === '/api/research/permissions' && req.method === 'GET') { json(200,{grants}); return; }
  if (url.pathname === '/api/research/permissions/revoke' && req.method === 'POST') {
    let text=''; for await (const chunk of req) text+=chunk; call.payload=JSON.parse(text);
    grants=grants.filter(grant=>grant.id!==call.payload.id);
    if (revokeAckLost) { revokeAckLost=false; res.writeHead(200,{'Content-Type':'application/json'}); res.end('{'); return; }
    json(200,{grants}); return;
  }
  if (url.pathname === '/api/research/tasks' && req.method === 'POST') {
    let text=''; for await (const chunk of req) text+=chunk; call.payload=JSON.parse(text);
    if (url.search!=='?mode=auto') { json(400,{error:'Expected automatic search preparation.'}); return; }
    const content=call.payload.messages.at(-1).content;
    if (content==='Keep this draft after preparation fails') { json(503,{error:'Search preparation unavailable.'}); return; }
    if (!searchAvailable || content==='/remember The fixture only') { json(200,{task:null}); return; }
    const task={id:'task-'+(++researchSequence),status:'approved',search_available:true,scope:'public_web_search'};
    researchTasks.set(task.id,{task,release:null}); json(201,{task}); return;
  }
  if (url.pathname.startsWith('/api/research/tasks/')) {
    const [,id,action] = url.pathname.match(/tasks\/([^/]+)(?:\/(.*))?$/);
    const record=researchTasks.get(id);
    if (!record) { json(404,{error:'Task not found.'}); return; }
    const {task}=record;
    if (!action && req.method==='GET') {
      const snapshot=structuredClone(task);
      if (holdPoll && !holdPoll.release) await new Promise(resolve=>{ holdPoll.release=resolve; });
      json(200,{task:snapshot}); return;
    }
    let text=''; for await (const chunk of req) text+=chunk; call.payload=JSON.parse(text);
    if (action==='search') {
      if (holdApproval) await new Promise(resolve=>{ holdApproval.release=resolve; });
      if (task.status!=='running' || call.payload.id!==task.pending_search?.id) { json(409,{error:'Search is no longer pending.'}); return; }
      if (call.payload.scope==='always') grants.unshift({id:'all-grant',scope:'always'});
      if (call.payload.scope==='session') grants=[{id:'session-grant',scope:'session',conversation_id:'created',title:'<img src=x> Saved conversation'}];
      delete task.pending_search;
      record.release();
      if (dropApproval) { dropApproval=false; res.writeHead(200,{'Content-Type':'application/json'}); res.end('{'); return; }
      json(200,{task}); return;
    }
    if (action==='stop') {
      if (stopFailure) { json(503,{error:'Fixture stop unavailable.'}); return; }
      task.status='cancelled'; delete task.pending_search;
      record.release();
      if (holdStop) await new Promise(resolve=>{ holdStop.release=resolve; });
      await new Promise(r=>setTimeout(r,stopDelay)); json(200,{task}); return;
    }
    json(404,{error:'Unexpected research write: '+action}); return;
  }
  if (url.pathname === '/api/models') {
    if (holdModels) await new Promise(resolve=>{holdModels.release=resolve;});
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
  if (url.pathname === '/api/chat') {
    let text = ''; for await (const chunk of req) text += chunk;
    const payload = JSON.parse(text);
    call.payload = payload;
    if (payload.run_id) runs.set(payload.run_id, fixtureRun(payload.run_id, 'running', payload.messages));
    if (payload.research_task_id) {
      const record=researchTasks.get(payload.research_task_id);
      if (record.task.status!=='approved') { json(409,{error:'Task not approved.'}); return; }
      record.task.status='running';
      if (payload.messages.at(-1).content !== 'Tell me a joke') {
        record.task.pending_search={id:record.task.id+'-query',query};
        await new Promise(resolve=>{ record.release=resolve; });
      }
      if (record.task.status==='cancelled') { json(409,{error:'Research was stopped.'}); return; }
      if (holdChat) await new Promise(resolve=>{ holdChat.release=resolve; });
      record.task.status='completed';
    }
    await new Promise(resolve => setTimeout(resolve, chatDelay));
    if (payload.run_id) {
      const run = fixtureRun(payload.run_id, chatFailure ? 'failed' : 'completed', payload.messages);
      if (payload.research_task_id) {
        run.research = {task_id:payload.research_task_id,scope:'public_web_search',consent_basis:'search_permission_required',history_policy:'chat_context_for_model_query_only_for_search'};
        run.context.memory = {enabled:true,entries:[{category:'user',content:'Fixture context only for the model'}]};
        run.context.tools = [{type:'function',function:{name:'web_search'}}];
        run.events.push({name:'consent',detail:'Optional public search: each query requires a matching grant',at:run.started_at,state:'completed'});
      }
      if (payload.research_task_id && payload.messages.at(-1).content !== 'Tell me a joke') {
        run.model_calls = [
          {index:1,provider:'fixture',model:'test-one',state:'completed',request:{messages:[{role:'user',content:'initial research input'}]},response:{tool_calls:[{Name:'web_search',Arguments:'{"query":"fixture source"}'}]}},
          {index:2,provider:'fixture',model:'test-one',state:'completed',request:{messages:[{role:'tool',content:'retrieved fixture evidence'}]},response:{text:'fixture synthesis'}},
        ];
        run.tool_calls = [{id:'search-1',name:'web_search',state:'completed',consent_basis:'search_'+calls.findLast(c=>c.path==='/api/research/tasks/'+payload.research_task_id+'/search')?.payload?.scope,arguments:'{"query":"fixture source"}',result:'<script>window.unsafeResearch=true</script> retrieved fixture evidence',truncated:true}];
        run.capture_omitted_fields = 1;
      }
      runs.set(payload.run_id, run);
    }
    if (chatFailure) { json(429, { error: 'Test plan allowance reached.', action: chatErrorAction, run_id:payload.run_id }); return; }
    const id = payload.conversation_id || 'created';
    const message = payload.messages.at(-1);
    const reply = 'A real UI response from the isolated test fixture.\n\n## A formatted reply\n\nKeep **two evenings** open.';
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
async function drag(selector, dx, dy) {
  const { x, y } = await js(`(() => { const r=document.querySelector(${JSON.stringify(selector)}).getBoundingClientRect(); return {x:r.x+r.width/2,y:r.y+r.height/2}; })()`);
  await cdp('Input.dispatchMouseEvent', { type: 'mouseMoved', x, y });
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
  await cdp('Page.navigate', { url: origin });
  await expectEventually("!document.querySelector('#chat-app').hidden && !document.querySelector('#model-select').disabled", 'Workspace missing');
  ok(await js("!document.querySelector('#chat-form input[type=checkbox], #research-toggle')"), 'The composer has no search checkbox');
  ok(!calls.some(c=>c.path.startsWith('/api/research')), 'Normal chat initialization creates no research tasks or approval requests');
  const send = content => js(`document.querySelector('#message-input').value=${JSON.stringify(content)};document.querySelector('#send-button').click()`);
  const pendingSearch = () => expectEventually("!document.querySelector('#research-consent').hidden && !document.querySelector('#research-approve').disabled", 'Inline search consent missing');
  const done = () => expectEventually("!document.querySelector('#send-button').disabled", 'Response did not settle');
  const key = async (key, code=key, extra={}) => {
    await cdp('Input.dispatchKeyEvent',{type:'keyDown',key,code,...extra});
    await cdp('Input.dispatchKeyEvent',{type:'keyUp',key,code});
  };
  const searchWrites = () => calls.filter(c=>c.method==='POST' && c.path.endsWith('/search'));
  const chatCalls = () => calls.filter(c=>c.path==='/api/chat');
  await send('Tell me about the town library');
  await pendingSearch();
  assert.equal(await js("document.querySelector('#research-consent-title').textContent"), 'Search the public web?', 'The pending model query, not the whole task, needs approval');
  assert.equal(await js("document.querySelector('#research-consent dt').textContent"), 'Query to send to Brave Search');
  assert.equal(await js("document.querySelector('#research-query').textContent"), query);
  ok(await js("!!document.querySelector('#messages .assistant #research-consent') && !document.querySelector('#research-consent img')"), 'Consent shows the exact inert model query inline in the assistant turn');
  ok(chatCalls().length===1 && searchWrites().length===0, 'The model starts before explicit Brave approval; no search does');
  const prepared=calls.find(c=>c.path==='/api/research/tasks');
  assert.equal(prepared.query,'?mode=auto');
  assert.ok(calls.indexOf(prepared)<calls.indexOf(chatCalls()[0]),'Preparation precedes chat');
  assert.deepEqual(chatCalls()[0].payload,{...prepared.payload,research_task_id:'task-1'});
  ok(await js("document.querySelector('#message-input').disabled && document.querySelector('#model-select').disabled && document.querySelector('#settings-button').disabled"), 'Pending consent locks response identity and navigation');
  for (const [width,height] of [[1280,850],[390,640],[320,640]]) {
    await viewport(width,height);
    await js("document.querySelector('#research-consent').scrollIntoView({block:'nearest'})");
    ok(await js("document.documentElement.scrollWidth<=innerWidth && [...document.querySelectorAll('#research-approve,#research-scope-toggle,#research-cancel')].every(b=>{const r=b.getBoundingClientRect();return r.left>=0 && r.right<=innerWidth && r.height>=44 && r.bottom<=innerHeight})"), `Consent and 44px hit targets fit at ${width}px`);
    await screenshot('agent-research-consent-'+width);
  }
  await js("document.querySelector('#research-scope-toggle').focus()");
  await key('ArrowDown');
  assert.equal(await js("document.activeElement.dataset.scope"),'once');
  assert.equal(await js("[...document.querySelectorAll('#research-scope-options button')].every(button=>{const r=button.getBoundingClientRect();return button.contains(document.elementFromPoint(r.x+r.width/2,r.y+r.height/2))})"),true,'Open scope options remain clickable inside the narrow transcript scroll pane');
  await screenshot('agent-research-scope-320');
  await key('End'); assert.equal(await js("document.activeElement.dataset.scope"),'always');
  await key('ArrowDown'); assert.equal(await js("document.activeElement.dataset.scope"),'once');
  await key('ArrowUp'); assert.equal(await js("document.activeElement.dataset.scope"),'always');
  await key('Home'); assert.equal(await js("document.activeElement.dataset.scope"),'once');
  await key('Escape'); assert.equal(await js("document.activeElement.id"),'research-scope-toggle');
  assert.equal(await visible('#research-scope-options'),false);
  await key('ArrowDown');
  await js("document.querySelector('#research-cancel').focus()");
  assert.equal(await visible('#research-scope-options'),false,'Focus leaving the split dismisses the picker');
  await click('#research-scope-toggle');
  await js("document.querySelector('#research-cancel').dispatchEvent(new PointerEvent('pointerdown',{bubbles:true}))");
  assert.equal(await visible('#research-scope-options'),false,'Outside pointer dismisses the picker without cancelling');
  await click('#research-scope-toggle');
  await key('ArrowDown');
  await key('Enter','Enter',{windowsVirtualKeyCode:13,text:'\r',unmodifiedText:'\r'});
  assert.equal(await js("document.activeElement.id"),'research-approve');
  assert.equal(await js("document.querySelector('#research-approve').textContent"),'Allow session');
  assert.equal(searchWrites().length,0,'Scope selection itself must never approve');
  holdPoll={}; holdChat={};
  await until(()=>holdPoll.release,'A pre-approval poll did not capture the pending query');
  await key('Enter','Enter',{windowsVirtualKeyCode:13,text:'\r',unmodifiedText:'\r'});
  await expectEventually("document.querySelector('#research-consent').hidden",'Approval did not close the card');
  assert.equal(await visible('#research-stop'),true,'Active Stop remains accessible while the model continues');
  await js("window.reopenedConsent=false;window.consentObserver=new MutationObserver(()=>{if (!document.querySelector('#research-consent').hidden) window.reopenedConsent=true});window.consentObserver.observe(document.querySelector('#research-consent'),{attributes:true,attributeFilter:['hidden']})");
  const taskReads = () => calls.filter(c=>c.method==='GET' && c.path==='/api/research/tasks/task-1').length;
  const beforeReleasedPoll=taskReads();
  holdPoll.release();
  await until(()=>taskReads()>beforeReleasedPoll,'Poll did not advance after stale snapshot');
  assert.equal(await js('window.reopenedConsent'),false,'Pre-approval GET must never reopen an approved query');
  await js('window.consentObserver.disconnect()');
  holdPoll=null;
  holdChat.release(); holdChat=null;
  await done();
  assert.deepEqual(searchWrites().map(c=>c.payload),[{id:'task-1-query',scope:'session'}]);
  ok(await js("!document.querySelector('#messages').textContent.includes('Allowed ·')"), 'Completion has no routine approval receipt');
  await js("Array.from(document.querySelectorAll('.inspect-run')).at(-1).click()");
  await expectEventually("document.querySelector('#run-state').textContent==='Completed'", 'Research inspector missing');
  await click('#run-tab-context');
  ok(await js("document.querySelector('#run-context-values').textContent.includes('web_search') && !document.querySelector('#run-context-values').textContent.includes('[object Object]')"), 'Research inspector names structured tools');
  ok(await js("document.querySelector('#run-memory').textContent.includes('Fixture context only for the model')"), 'Automatic search keeps the model memory snapshot visible in the inspector');
  ok(await visible('#run-truncation'), 'Research capture omissions are disclosed outside the Model call tab');
  await click('#run-tab-model');
  ok(await js("document.querySelector('#run-request pre').textContent.includes('initial research input') && document.querySelector('#run-request pre').textContent.includes('retrieved fixture evidence') && document.querySelector('#run-response pre').textContent.includes('fixture synthesis') && document.querySelector('#run-request pre').textContent.includes('search_session') && document.querySelector('#run-response pre').textContent.includes('web_search')"), 'Inspector exposes every model call and tool results');
  ok(await js("!window.unsafeResearch && !document.querySelector('#run-view-model script')"), 'Inspector payload stays inert text');
  await click('#run-close');

  await send('Cancel this response while its query is pending');
  await pendingSearch();
  assert.equal(await js("document.querySelector('#research-approve').textContent"),'Allow once','Each new pending query defaults to once');
  stopFailure=true;
  await click('#research-cancel');
  await expectEventually("document.querySelector('#research-feedback').textContent.includes('Fixture stop unavailable')", 'Stop failure missing');
  assert.equal(await visible('#research-consent'),true);
  assert.equal(searchWrites().length,1);
  stopFailure=false; holdStop={};
  await click('#research-cancel');
  await until(() => holdStop.release,'Stop did not reach the server');
  assert.equal(await js("document.querySelector('#send-button').disabled && !document.querySelector('#notice').textContent.includes('Response canceled')"),true,'Stop cannot claim cancellation before acknowledgment even if chat finishes first');
  holdStop.release(); holdStop=null;
  await done();
  assert.equal(searchWrites().length,1);
  assert.deepEqual(calls.filter(c=>c.path==='/api/research/tasks/task-2/stop').map(c=>c.payload),[{},{}]);
  assert.equal(await js("document.querySelector('#messages').textContent.includes('Response canceled')"),true);

  holdApproval={};
  await send('Race an approval against Stop'); await pendingSearch();
  await click('#research-approve');
  await until(()=>holdApproval.release,'Approval did not reach the server');
  await click('#research-cancel'); await done();
  holdApproval.release(); holdApproval=null;
  await send('Recover a lost search acknowledgment'); await pendingSearch();
  dropApproval=true; holdChat={};
  await click('#research-approve');
  await until(()=>holdChat.release,'Fixture did not commit approval before losing the acknowledgment');
  await expectEventually("document.querySelector('#research-consent').hidden && document.querySelector('#send-button').disabled", 'Task readback did not reconcile a lost approval reply while the model continued');
  holdChat.release(); holdChat=null;
  await done();
  assert.equal(searchWrites().length,3,'A lost approval acknowledgment never triggers a second approval POST');
  assert.deepEqual(searchWrites().at(-1).payload,{id:'task-4-query',scope:'once'});
  assert.equal(await visible('#research-consent'),false,'Completed chat wins over a stale or lost approval reply');
  assert.equal(calls.some(c=>c.path.endsWith('/approve') || c.path.endsWith('/revoke') && c.path.includes('/tasks/')),false);

  let responseCount = await js("document.querySelectorAll('#messages .message.assistant').length");
  await js("window.sawConsent=false;window.turnObserver=new MutationObserver(()=>{if (!document.querySelector('#research-consent').hidden) window.sawConsent=true});window.turnObserver.observe(document.querySelector('#research-consent'),{attributes:true,attributeFilter:['hidden']})");
  holdChat={};
  await send('Tell me a joke');
  await until(()=>holdChat.release,'The configured, no-tool turn did not start');
  assert.equal(await js("document.querySelector('#research-consent').hidden && !/search|research/i.test(document.querySelector('#research-scope').textContent + document.querySelector('#research-scope').getAttribute('aria-label'))"),true,'Before a proposal the composer does not present search as active');
  holdChat.release(); holdChat=null;
  await done();
  assert.equal(chatCalls().at(-1).payload.research_task_id,'task-5','Automatic preparation offers search to the model even for an ordinary prompt');
  assert.equal(searchWrites().length,3,'A model answer that needs no search does not request approval');
  assert.equal(await js('window.sawConsent'),false);
  assert.equal(await js("document.querySelectorAll('#messages .message.assistant').length"),++responseCount);
  await js("Array.from(document.querySelectorAll('.inspect-run')).at(-1).click()");
  await expectEventually("document.querySelector('#run-events').textContent.includes('Optional search available')", 'Configured no-tool trace distinguishes availability from actual search');
  assert.equal(await js("/permission approved|Public-web tool call/i.test(document.querySelector('#run-events').textContent)"),false);
  await click('#run-close');

  for (const [content, available] of [['What is in the news?',false],['/remember The fixture only',true]]) {
    searchAvailable=available;
    await send(content); await done();
    const prepare=calls.findLast(c=>c.path==='/api/research/tasks');
    assert.equal(prepare.query,'?mode=auto');
    assert.equal(prepare.payload.messages.at(-1).content,content);
    assert.deepEqual(chatCalls().at(-1).payload,prepare.payload,'A null task proceeds without a task ID');
    assert.equal(await js("document.querySelector('#messages .message.assistant:last-child h2')?.textContent"),'A formatted reply');
    assert.equal(await js("document.querySelectorAll('#messages .message.assistant').length"),++responseCount);
  }
  assert.equal(await js('window.sawConsent'),false,'Neither ordinary reply nor null task displays consent');
  await js('window.turnObserver.disconnect()');

  const beforeFailure=chatCalls().length;
  await send('Keep this draft after preparation fails'); await done();
  assert.equal(chatCalls().length,beforeFailure,'Failed preparation must not silently fall back');
  assert.equal(await js("document.querySelector('#message-input').value"),'Keep this draft after preparation fails');
  assert.equal(await js("document.querySelector('#notice').textContent"),'Search preparation unavailable.');

  searchAvailable=true;
  await send('Ask for account-wide search permission'); await pendingSearch();
  await click('#research-scope-toggle');
  await click('#research-scope-options [data-scope=always]');
  assert.equal(searchWrites().length,3);
  await click('#research-approve'); await done();
  assert.deepEqual(searchWrites().at(-1).payload,{id:'task-6-query',scope:'always'});
  await click('#settings-button');
  await expectEventually("document.querySelectorAll('#permissions-list li').length===2", 'Settings did not load saved search grants');
  assert.equal(await js("document.querySelector('#research-settings-card ~ .settings-card').id"),'permissions-card');
  assert.equal(await js("!document.querySelector('#permissions-list img') && document.querySelector('#permissions-list').textContent.includes('<img src=x> Saved conversation')"),true);
  revokeAckLost=true;
  await js("document.querySelector('#permissions-list button').click();document.querySelector('#permissions-list button')?.click()");
  await expectEventually("document.querySelectorAll('#permissions-list li').length===1 && document.querySelector('#permissions-list').textContent.includes('Saved conversation')", 'Unconfirmed revoke must reconcile with the current list');
  assert.deepEqual(calls.filter(c=>c.path==='/api/research/permissions/revoke').map(c=>c.payload),[{id:'all-grant'}],'Revocation targets exactly one grant without replay');
  await click('#permissions-list button');
  await expectEventually("document.querySelector('#permissions-status').textContent.includes('No saved')", 'Authoritative empty permissions not rendered');
  assert.deepEqual(calls.filter(c=>c.path==='/api/research/permissions/revoke').map(c=>c.payload),[{id:'all-grant'},{id:'session-grant'}]);
  ok(true,'Settings lists account and named session grants and reconciles failed acknowledgments without replay');

  holdModels={}; holdChat={};
  await cdp('Page.reload');
  await until(()=>holdModels.release,'Startup model listing did not reach the fixture');
  await expectEventually("!document.querySelector('#chat-app').hidden && document.querySelector('#model-select').disabled", 'Workspace did not open with models still loading');
  await send('Tell me a joke');
  await until(()=>holdChat.release,'Chat did not start while the model listing was held');
  holdModels.release(); holdModels=null;
  await expectEventually("document.querySelector('#model-select').value === 'test-one'", 'Model listing did not settle during chat');
  assert.equal(await js("document.querySelector('#model-select').disabled"),true,'An arriving model list must not unlock model selection during a turn');
  holdChat.release(); holdChat=null;
  await done();
  assert.equal(await js("document.querySelector('#model-select').disabled"),false,'The turn must not restore the stale startup-disabled state');
  assert.deepEqual(runtimeErrors, []);
  console.log('PASS isolated research consent/control browser regressions (no live provider calls)');
} finally {
  if (socket) socket.close();
  await stopTestBrowser(child);
  server.closeAllConnections();
  await new Promise(resolve => server.close(resolve));
  await rm(profile, { recursive: true, force: true, maxRetries: 10, retryDelay: 150 });
}
