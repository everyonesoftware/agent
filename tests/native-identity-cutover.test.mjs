import assert from 'node:assert/strict';
import { test } from 'node:test';
import { createPayload } from '../scripts/publish-notification.mjs';
import { discover, discoverHistorical, publishInventory, verifyPlatform, sha256 } from '../scripts/native-release.mjs';
import { renderDownloads, refresh } from '../scripts/current-downloads.mjs';
import { select } from '../scripts/native-selection.mjs';

const commit='a'.repeat(40), signer='690987d5e9611640779257247f97de327831a01c4cf771ddf4f57dff5da8a5c0';
const digest=`sha256:${'b'.repeat(64)}`;
const encode=m=>Buffer.from(JSON.stringify(m));
function inventory(versionCode,legacy=false) {
  const prefix=legacy?'agent':'daemon', brand=legacy?'Agent':'Daemon', version=`0.1.${versionCode}`;
  const files={android:new Map(),windows:new Map(),container:new Map()};
  const add=(platform,name,checksum=false)=>{
    const bytes=Buffer.from(`fixture ${platform} ${version}`), sha=sha256(bytes);
    files[platform].set(name,bytes);
    if(checksum) files[platform].set(name+'.sha256',Buffer.from(`${sha}  ${name}\n`));
    return {name,size:bytes.length,sha256:sha};
  };
  const apk=add('android',`${brand}-android.apk`,true);
  const android=legacy?{}:{applicationId:'com.everyonesoftware.daemon',downloadApk:add('android',`${brand}-android-${version}.apk`,true).name};
  const installer=add('windows',legacy?'AgentWindows-win-x64-Setup.exe':`${brand}Windows-${version}-win-x64-Setup.exe`,true);
  const pkg=add('windows',`${brand}Windows-${version}-win-x64-full.nupkg`);
  const manifests={android:{...android,versionName:version,apk,signingCertificateSha256:signer},windows:{version,installer,package:pkg},container:{version:String(versionCode),image:`ghcr.io/everyonesoftware/${prefix}:${versionCode}`,digest}};
  files.windows.set('releases.win-x64.json',encode({Assets:[{PackageId:`${brand}Windows`,Version:version,Type:'Full',FileName:pkg.name,Size:pkg.size,SHA256:pkg.sha256}]}));
  for(const [platform,manifest] of Object.entries(manifests)) files[platform].set(`${prefix}-${platform}-release.json`,encode({schemaVersion:1,platform,versionCode,commit,...manifest}));
  return files;
}
function remoteFixture() {
  const releases=[], data=new Map(), reads=[], registryReads=[];
  let id=1;
  const remote={repository:'EveryoneSoftware/daemon',list:()=>releases,assets:r=>r.assets,bytes:a=>{reads.push(a.name);return data.get(a.id);},tag:()=>commit,verifyContainer:m=>registryReads.push(m.image)};
  const addRelease=(count,files,legacy=false)=>{
    const tag_name=`v0.1.${count}`,sourceRepo=legacy?'EveryoneSoftware/agent':remote.repository;
    const assets=[...files].map(([name,bytes])=>{
      const a={id:id++,name,size:bytes.length,state:'uploaded',browser_download_url:`https://github.com/${sourceRepo}/releases/download/${tag_name}/${name}`};
      data.set(a.id,bytes);return a;
    });
    const r={id:id++,tag_name,target_commitish:commit,name:`Daemon 0.1.${count}`,draft:false,prerelease:false,assets,body:'Historical text'};
    releases.push(r);return r;
  };
  return {remote,addRelease,reads,registryReads};
}
const all=files=>Object.values(files).flatMap(f=>[...f]);

test('Agent-only releases select all first Daemon builds and keep original historical readback separate',()=>{
  const {remote,addRelease,reads,registryReads}=remoteFixture();
  addRelease(7,all(inventory(7,true)),true);
  const current=discover(remote);
  const result=select(current);
  assert.deepEqual(Object.fromEntries(Object.entries(result).map(([p,s])=>[p,[s.build,s.baseline]])),{android:[true,null],windows:[true,null],container:[true,null]});
  assert.deepEqual(reads,[]);assert.deepEqual(registryReads,[]);
  assert.doesNotMatch(renderDownloads(current),/AgentWindows|Agent-android|ghcr\.io\/everyonesoftware\/agent/);
  const old=discoverHistorical(remote);
  assert.match(old.android.url,/agent\/releases\/download\/v0\.1\.7\/Agent-android\.apk$/);
  assert.match(old.windows.url,/AgentWindows-win-x64-Setup\.exe$/);
  assert.equal(old.container.manifest.image,'ghcr.io/everyonesoftware/agent:7');
  assert.deepEqual(registryReads,['ghcr.io/everyonesoftware/agent:7']);
});

test('Daemon baselines are independent across releases and never fall back to Agent after a broken current publication',()=>{
  const {remote,addRelease}=remoteFixture();
  addRelease(7,all(inventory(7,true)),true);
  addRelease(8,inventory(8).android);
  const windows=addRelease(9,inventory(9).windows);
  addRelease(10,inventory(10).container);
  const current=discover(remote);
  assert.deepEqual([current.android.tag,current.windows.tag,current.container.tag],['v0.1.8','v0.1.9','v0.1.10']);
  assert.match(current.android.url,/Daemon-android-0\.1\.8\.apk$/);
  assert.match(current.windows.url,/DaemonWindows-0\.1\.9-win-x64-Setup\.exe$/);
  assert.equal(current.container.manifest.image,'ghcr.io/everyonesoftware/daemon:10');
  windows.assets=windows.assets.filter(a=>a.name!=='daemon-windows-release.json');
  assert.throws(()=>discover(remote),/Incomplete.*daemon-windows-release/);
});

test('the shared feed alone distinguishes an archival Agent feed from an incomplete Daemon candidate',()=>{
  const {remote,addRelease}=remoteFixture();
  const feed='releases.win-x64.json';
  addRelease(7,[[feed,inventory(7,true).windows.get(feed)]],true);
  assert.equal(discover(remote).windows,null);
  addRelease(8,[[feed,inventory(8).windows.get(feed)]]);
  assert.throws(()=>discover(remote),/Incomplete.*daemon-windows-release/);
});

test('old artifacts cannot be staged, renamed into valid Daemon manifests, or appended to historical releases',()=>{
  const {remote,addRelease}=remoteFixture(), old=inventory(7,true), fresh=inventory(7);
  const historical=addRelease(7,all(old),true);
  const writes=[];for(const action of ['upload','edit','create'])remote[action]=()=>writes.push(action);
  for(const platform of ['android','windows','container']) {
    assert.throws(()=>verifyPlatform(platform,old[platform]),/Missing.*daemon-/);
    const sham=new Map(old[platform]);
    sham.set(`daemon-${platform}-release.json`,sham.get(`agent-${platform}-release.json`));
    assert.throws(()=>verifyPlatform(platform,sham),/identity|artifact metadata/i);
  }
  assert.throws(()=>publishInventory(remote,{commit,count:7,items:[{platform:'android',files:fresh.android}]}),/Historical release/);
  assert.deepEqual(writes,[]);
  assert.equal(historical.body,'Historical text');
});

test('Windows standard feed with the wrong package ID and Android wrong package declaration fail closed',()=>{
  const files=inventory(7);
  const feed=JSON.parse(files.windows.get('releases.win-x64.json'));
  feed.Assets[0].PackageId='AgentWindows';
  files.windows.set('releases.win-x64.json',encode(feed));
  assert.throws(()=>verifyPlatform('windows',files.windows),/feed identity/);
  const name='daemon-android-release.json', apk=JSON.parse(files.android.get(name));
  files.android.set(name,encode({...apk,applicationId:'com.everyonesoftware.agent'}));
  assert.throws(()=>verifyPlatform('android',files.android),/Android application identity/);
});

test('Current downloads never rewrites a historical release description even if it was titled Daemon',()=>{
  const {remote,addRelease}=remoteFixture();
  const historical=addRelease(7,all(inventory(7,true)),true);
  const current=addRelease(8,inventory(8).android);
  let readme='# Daemon\n';
  remote.api=(path,{method,data}={})=>{
    if(path==='')return {default_branch:'main'};
    if(path.startsWith('actions/runs'))return [{workflow_runs:[]}];
    if(path.startsWith('contents/README.md')) {
      if(method==='PUT')readme=Buffer.from(data.content,'base64').toString();
      return {sha:'blob',encoding:'base64',content:Buffer.from(readme).toString('base64')};
    }
    if(path===`releases/${current.id}`) {
      if(method==='PATCH')current.body=data.body;
      return {...current};
    }
    throw new Error(`Unexpected external call: ${path}`);
  };
  assert.equal(refresh({remote,publish:true}).tag,'v0.1.8');
  assert.match(current.body,/Daemon-android-0\.1\.8\.apk/);
  assert.equal(historical.body,'Historical text');
});

test('unchanged Services envelope captures the real Daemon package and source repository identities',()=>{
  const env={PUBLISHED_TAGS:'ghcr.io/everyonesoftware/daemon:8\nghcr.io/everyonesoftware/daemon:latest',PUBLISHED_DIGEST:digest,APP_VERSION:'8',GITHUB_REPOSITORY:'EveryoneSoftware/daemon',GITHUB_SHA:commit,GITHUB_REF:'refs/heads/main',GITHUB_RUN_ID:'10',GITHUB_RUN_ATTEMPT:'1'};
  const payload=createPayload(env,'2026-01-01T00:00:00.000Z');
  assert.equal(payload.repository,'ghcr.io/everyonesoftware/daemon');
  assert.equal(payload.sourceRepository,env.GITHUB_REPOSITORY);
  assert.equal(payload.runUrl,'https://github.com/EveryoneSoftware/daemon/actions/runs/10');
  assert.deepEqual(payload.tags,['8','latest']);
  assert.equal(payload.digest,digest);
});
