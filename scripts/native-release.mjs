#!/usr/bin/env node
import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { readFileSync, writeFileSync, readdirSync, mkdirSync, existsSync, mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';
import { isDeepStrictEqual } from 'node:util';
import { changelog, windowsPublicationHistory } from './native-changelog.mjs';
export const sha256 = b=>createHash('sha256').update(b).digest('hex');
const sha=/^[a-f0-9]{40}$/, digest=/^[a-f0-9]{64}$/;
export const repository='everyonesoftware/daemon';
const identity=(prefix,brand)=>({
  names:Object.fromEntries(['android','windows','container'].map(p=>[p,`${prefix}-${p}-release.json`])),
  changelog:p=>`${prefix}-${p}-changelog.json`,
  apk:`${brand}-android.apk`,androidInstaller:version=>`${brand}-android-${version}.apk`,
  windowsId:`${brand}Windows`,windowsInstaller:version=>`${brand}Windows-${version}-win-x64-Setup.exe`,
  fullPackage:version=>`${brand}Windows-${version}-win-x64-full.nupkg`,image:`ghcr.io/everyonesoftware/${prefix}`,
  assets:{android:new RegExp(`^${brand}-android(?:-[^/]+)?\\.apk(?:\\.sha256)?$`),windows:new RegExp(`^${brand}Windows-`)},
});
const current=identity('daemon','Daemon'),legacy=identity('agent','Agent');
const windowsFeed='releases.win-x64.json',windowsAux=['RELEASES','RELEASES-win-x64','assets.win-x64.json'];
const applicationId='com.everyonesoftware.daemon';
const androidSigner='690987d5e9611640779257247f97de327831a01c4cf771ddf4f57dff5da8a5c0';
const manifestLimit=1024*1024;
export function verifiedAndroidSigner(output) {
  const count=/^Number of signers:\s*(\d+)\s*$/m.exec(output)?.[1];
  const certificates=[...output.matchAll(/^Signer #\d+ certificate SHA-256 digest: ([a-fA-F0-9]{64})\s*$/gm)];
  if(count!=='1'||certificates.length!==1||certificates[0][1].toLowerCase()!==androidSigner) throw new Error('APK must have exactly one dedicated Daemon signer (existing release key).');
  return certificates[0][1].toLowerCase();
}
export function verifyAndroidBadging(output,{count,version}) {
  const packages=output.split(/\r?\n/).filter(line=>line.startsWith('package:'));
  const expected=`package: name='${applicationId}' versionCode='${count}' versionName='${version}'`;
  if(packages.length!==1||!(packages[0]===expected||packages[0].startsWith(expected+' '))) throw new Error('APK package/version mismatch.');
}
export function options(argv,allowed) {
  const o={}; for(let i=0;i<argv.length;i++) { const key=argv[i].replace(/^--/,''); if(!argv[i].startsWith('--')||!allowed.includes(key)||Object.hasOwn(o,key)) throw new Error('Invalid option: '+argv[i]); if(key==='publish') o[key]=true; else { const value=argv[++i]; if(!value||value.startsWith('--')) throw new Error('Missing option value.'); o[key]=value; } } return o;
}
export function invoke(command,args,input,encoding='utf8') {
  const r=spawnSync(command,args,{input,encoding,shell:false,timeout:300000,maxBuffer:1024*1024*1024});
  if(r.error||r.status!==0) throw new Error(`${command} failed: ${r.error?.message||r.stderr||r.status}`); return r.stdout;
}
export function source(root='.') {
  const git=(...args)=>invoke('git',['-C',resolve(root),...args]).trim();
  if(git('rev-parse','--is-shallow-repository')!=='false') throw new Error('Full Git history required.');
  if(git('status','--porcelain')) throw new Error('Uncommitted tracked source; publication refused.');
  const commit=git('rev-parse','HEAD'),count=Number(git('rev-list','--count','HEAD'));
  if(!sha.test(commit)||!Number.isSafeInteger(count)||count<1) throw new Error('Invalid source identity.');
  return {commit,count,version:`0.1.${count}`};
}
function json(files,name) { if(!files.has(name)||files.get(name).length>manifestLimit) throw new Error('Missing/oversized manifest: '+name); return JSON.parse(files.get(name)); }
export function verifyPlatform(platform,files,expected={}) {
  return verifyIdentity(platform,files,expected,current);
}
function verifyIdentity(platform,files,expected,layout) {
  const m=json(files,layout.names[platform]);
  if(m.schemaVersion!==1||m.platform!==platform||!sha.test(m.commit)||!Number.isSafeInteger(m.versionCode)||m.versionCode<1) throw new Error('Invalid publication source/schema.');
  const version=`0.1.${m.versionCode}`;
  if((platform==='android'?m.versionName:m.version)!==(platform==='container'?String(m.versionCode):version) || (expected.commit&&expected.commit!==m.commit)||(expected.count&&expected.count!==m.versionCode)) throw new Error('Publication source/version mismatch.');
  if(platform==='container') {
    if(m.image!==`${layout.image}:${m.versionCode}`||!/^sha256:[a-f0-9]{64}$/.test(m.digest)) throw new Error('Invalid container identity.');
    return m;
  }
  const check=(entry,name)=>{
    if(!entry||entry.name!==name||!digest.test(entry.sha256)||!Number.isSafeInteger(entry.size)||entry.size<=0) throw new Error('Invalid artifact metadata.');
    const bytes=files.get(name); if(!bytes||bytes.length!==entry.size||sha256(bytes)!==entry.sha256) throw new Error('Artifact bytes mismatch: '+name);
  };
  const checkInstaller=(entry,name)=>{
    check(entry,name);
    if(files.get(name+'.sha256')?.toString()!==`${entry.sha256}  ${name}\n`) throw new Error('Checksum mismatch.');
  };
  if(platform==='android') {
    if(layout===current&&m.applicationId!==applicationId) throw new Error('Android application identity mismatch.');
    checkInstaller(m.apk,layout.apk);
    if(layout===current||Object.hasOwn(m,'downloadApk')) checkInstaller({...m.apk,name:m.downloadApk},layout.androidInstaller(version));
  } else {
    checkInstaller(m.installer,windowsSetup(m,layout));
  }
  if(platform==='android') { if(m.signingCertificateSha256!==androidSigner) throw new Error('Invalid signing certificate.'); }
  else {
    const name=layout.fullPackage(version); check(m.package,name);
    const feed=json(files,windowsFeed);
    if(!Array.isArray(feed.Assets)||feed.Assets.length!==1) throw new Error('Windows feed must describe exactly one full package.');
    const a=feed.Assets[0], bytes=files.get(name);
    if(a?.PackageId!==layout.windowsId||a.Version!==version||a.Type!=='Full'||a.FileName!==name||a.Size!==bytes.length||(!a.SHA256&&!a.SHA1)) throw new Error('Windows feed identity mismatch.');
    for(const [key,algo] of [['SHA256','sha256'],['SHA1','sha1']]) if(a[key]&&a[key].toLowerCase()!==createHash(algo).update(bytes).digest('hex')) throw new Error('Windows feed hash mismatch.');
  }
  return m;
}
function windowsSetup(manifest,layout) {
  const fixed=`${layout.windowsId}-win-x64-Setup.exe`;
  return layout===legacy&&manifest.installer?.name===fixed?fixed:layout.windowsInstaller(`0.1.${manifest.versionCode}`);
}
function required(platform,manifest,layout=current) {
  if(platform==='container') return [layout.names.container];
  const version=`0.1.${manifest.versionCode}`;
  if(platform==='android') {
    const installers=[layout.apk,...(layout===current||Object.hasOwn(manifest,'downloadApk')?[layout.androidInstaller(version)]:[])];
    return [...installers.flatMap(name=>[name,name+'.sha256']),layout.names.android];
  }
  const installer=windowsSetup(manifest,layout);
  return [installer,installer+'.sha256',layout.fullPackage(version),windowsFeed,layout.names.windows];
}
export function client(repository,{run=invoke}={}) {
  if(!/^[A-Za-z0-9_-][A-Za-z0-9_.-]*\/[A-Za-z0-9_-][A-Za-z0-9_.-]*$/.test(repository??'')||repository.split('/').some(s=>s==='.'||s==='..')) throw new Error('Invalid repository.');
  const api=(path,{method,data,paginate=false,binary=false}={})=>{
    const args=['api',`repos/${repository}${path?'/'+path:''}`];
    if(paginate) args.push('--paginate','--slurp');
    if(binary) args.push('-H','Accept: application/octet-stream');
    if(method) args.push('--method',method,'--input','-');
    const result=run('gh',args,data?JSON.stringify(data):undefined,binary?null:'utf8');
    return binary?Buffer.from(result):JSON.parse(result);
  };
  return {repository,api,list:()=>api('releases?per_page=100',{paginate:true}).flat(),assets:r=>api(`releases/${r.id}/assets?per_page=100`,{paginate:true}).flat(),bytes:a=>api(`releases/assets/${a.id}`,{binary:true}),
    tag:tag=>{let o=api('git/ref/tags/'+encodeURIComponent(tag)).object; const seen=new Set(); while(o?.type==='tag') {if(!sha.test(o.sha)||seen.has(o.sha)||seen.size>=16) throw new Error('Invalid tag chain.');seen.add(o.sha);o=api('git/tags/'+o.sha).object;} if(o?.type!=='commit'||!sha.test(o.sha)) throw new Error('Invalid release tag.');return o.sha;},
    get:id=>api('releases/'+id),create:data=>api('releases',{method:'POST',data}),edit:(id,data)=>api('releases/'+id,{method:'PATCH',data}),
    upload:(release,name,bytes)=>{const dir=mkdtempSync(join(tmpdir(),'agent-upload-'));try {const path=join(dir,name);writeFileSync(path,bytes);run('gh',['release','upload',release.tag_name,path,'--repo',repository]);}finally{rmSync(dir,{recursive:true,force:true});}},
    verifyContainer:m=>{const remote=JSON.parse(run('docker',['buildx','imagetools','inspect',m.image,'--format','{{json .Manifest}}'])); if(remote.digest!==m.digest) throw new Error('Registry digest readback mismatch.');},
  };
}
const marked=(layout,platform,name)=>name===layout.names[platform]||name===layout.changelog(platform)||Boolean(layout.assets[platform]?.test(name));
const allowed=(platform,manifest,layout=current)=>new Set([...required(platform,manifest,layout),layout.changelog(platform),...(platform==='windows'?windowsAux:[])]);
function checkedAsset(remote,release,assets,name,{historical=false}={}) {
  const match=assets.filter(a=>a.name===name), asset=match[0];
  const repos=[remote.repository.toLowerCase(),...(historical&&remote.repository.toLowerCase()===repository?['everyonesoftware/agent']:[])];
  const [,sourceRepo,suffix]=/^https:\/\/github\.com\/([^/]+\/[^/]+)(\/.*)$/.exec(asset?.browser_download_url)??[];
  if(match.length!==1||asset.state!=='uploaded'||!Number.isSafeInteger(asset.id)||asset.id<=0||!Number.isSafeInteger(asset.size)||asset.size<=0||(!release.draft&&(!repos.includes(sourceRepo?.toLowerCase())||suffix!==`/releases/download/${release.tag_name}/${name}`))) throw new Error('Incomplete/invalid publication asset: '+name);
  return asset;
}

export const discover=remote=>discoverIdentity(remote,current);
export const discoverHistorical=remote=>discoverIdentity(remote,legacy);
function discoverIdentity(remote,layout) {
  const result={repository:remote.repository,android:null,windows:null,container:null};
  const releases=remote.list().filter(r=>!r.draft&&!r.prerelease&&/^v0\.1\.[1-9][0-9]*$/.test(r.tag_name)).sort((a,b)=>Number(b.tag_name.split('.').at(-1))-Number(a.tag_name.split('.').at(-1)));
  for(const r of releases) {
    const count=Number(r.tag_name.split('.').at(-1)); if(!Number.isSafeInteger(count)) throw new Error('Unsafe release version.');
    const assets=remote.assets(r);
    for(const platform of ['android','windows','container']) {
      if(result[platform]) continue;
      const named=assets.some(a=>marked(layout,platform,a.name));
      const legacyWindows=platform==='windows'&&assets.some(a=>marked(legacy,platform,a.name));
      // Both layouts use the same feed filenames. Shared files belonging to a
      // historical Windows publication are not evidence of a Daemon build.
      const sharedWindows=layout===current&&platform==='windows'&&!legacyWindows&&assets.some(a=>[windowsFeed,...windowsAux].includes(a.name));
      if(!named&&!sharedWindows) continue;
      if(platform==='windows'&&legacyWindows&&assets.some(a=>marked(current,platform,a.name))) throw new Error('Mixed Windows publication identities.');
      const metadataName=layout.names[platform];
      const files=new Map();
      const fetchAsset=(name,historical=layout===legacy)=>{
        const asset=checkedAsset(remote,r,assets,name,{historical});
        if((name===metadataName||name===windowsFeed)&&asset.size>manifestLimit) throw new Error('Oversized publication asset: '+name);
        const bytes=remote.bytes(asset); if(bytes.length!==asset.size) throw new Error('Asset bytes size readback mismatch.'); files.set(name,bytes);
      };
      // An unaccompanied feed is ambiguous until its own package identity is
      // read. It can prove that no Daemon build is present, never an Agent baseline.
      if(sharedWindows&&!named&&assets.some(a=>a.name===windowsFeed)) {
        fetchAsset(windowsFeed,true);
        const feed=json(files,windowsFeed);
        if(Array.isArray(feed?.Assets)&&feed.Assets.length&&feed.Assets.every(a=>a?.PackageId===legacy.windowsId&&legacy.assets.windows.test(a.FileName))) continue;
      }
      fetchAsset(metadataName);
      const metadata=json(files,metadataName);
      if(metadata.versionCode!==count) throw new Error('Publication source/version mismatch.');
      const approved=allowed(platform,metadata,layout);
      const untracked=assets.find(a=>marked(layout,platform,a.name)&&!approved.has(a.name));
      if(untracked) throw new Error('Untracked publication asset: '+untracked.name);
      for(const name of required(platform,metadata,layout)) if(!files.has(name)) fetchAsset(name);
      const manifest=verifyIdentity(platform,files,{count},layout);
      if(r.target_commitish!==manifest.commit||remote.tag(r.tag_name)!==manifest.commit) throw new Error('Release tag/source mismatch.');
      if(platform==='container') remote.verifyContainer(manifest);
      const urlOf=name=>assets.find(a=>a.name===name).browser_download_url;
      const name=platform==='android'?(manifest.downloadApk??manifest.apk.name):platform==='windows'?manifest.installer.name:metadataName;
      result[platform]={manifest,tag:r.tag_name,releaseId:r.id,url:urlOf(name),...(platform==='container'?{}:{checksum:urlOf(name+'.sha256')})};
    }
    if(result.android&&result.windows&&result.container) break;
  }
  return result;
}
export function publishInventory(remote,{commit,count,items,notes=''}) {
  if(!sha.test(commit)||!Number.isSafeInteger(count)||count<1||!items.length) throw new Error('Invalid publication request.');
  const tag=`v0.1.${count}`, title=`Daemon 0.1.${count}`;
  const platforms=new Set(), pending=new Map();
  for(const {platform,files} of items) {
    if(platforms.has(platform)) throw new Error('Duplicate publication platform.');
    platforms.add(platform);
    const manifest=verifyPlatform(platform,files,{commit,count});
    assertAllowed(platform,files,manifest);
    for(const [name,bytes] of files) pending.set(name,bytes);
    if(platform==='container') remote.verifyContainer(manifest);
  }
  let r=remote.list().find(r=>r.tag_name===tag);
  let tagCommit;
  try { tagCommit=remote.tag(tag); } catch(error) { if((r&&!r.draft)||!/HTTP 404\b/.test(error.message))throw error; }
  if(tagCommit&&tagCommit!==commit) throw new Error('Existing release source identity conflict.');
  if(r) {
    if(r.target_commitish!==commit||r.name!==title||r.prerelease) throw new Error('Existing release source identity conflict.');
  } else {
    r=remote.create({tag_name:tag,target_commitish:commit,name:title,body:notes,draft:true,prerelease:false,make_latest:'false'});
    if(r.target_commitish!==commit||r.tag_name!==tag||r.name!==title||!r.draft||r.prerelease) throw new Error('Release creation readback mismatch.');
  }
  const existing=remote.assets(r);
  if(existing.some(a=>['android','windows','container'].some(p=>marked(legacy,p,a.name)))) throw new Error('Historical release cannot accept Daemon assets.');
  // Preflight all conflicts before attaching anything to an existing release.
  for(const [name,bytes] of pending) {
    const match=existing.filter(a=>a.name===name);
    if(match.length>1||match.length===1&&!remote.bytes(match[0]).equals(bytes)) throw new Error('Existing asset bytes conflict: '+name);
  }
  const stableAsset = asset => Object.fromEntries(Object.entries(asset).filter(([key])=>key!=='download_count'));
  const preexisting = new Map(existing.map(asset=>[asset.id,structuredClone(stableAsset(asset))]));
  for(const [name,bytes] of pending) {
    const current=remote.assets(r).filter(a=>a.name===name);
    if(current.length>1) throw new Error('Duplicate existing asset conflict.');
    if(current.length) {if(!remote.bytes(current[0]).equals(bytes)) throw new Error('Existing asset bytes conflict: '+name);}
    else remote.upload(r,name,bytes);
    const readback=checkedAsset(remote,r,remote.assets(r),name);
    if(readback.size!==bytes.length||!remote.bytes(readback).equals(bytes)) throw new Error('Publication bytes readback mismatch: '+name);
  }

  // Users may download while we verify. All other preexisting asset fields,
  // including IDs, labels, state and hashes, must remain unchanged.
  const after = remote.assets(r);
  for(const [id,original] of preexisting) {
    const matching=after.filter(asset=>asset.id===id);
    if(matching.length!==1||!isDeepStrictEqual(stableAsset(matching[0]),original)) throw new Error('A preexisting asset changed during publication.');
  }
  if(r.draft) remote.edit(r.id,{draft:false,prerelease:false,make_latest:'true'});
  const verified=remote.get(r.id); if(verified.draft||verified.prerelease||verified.target_commitish!==commit||verified.tag_name!==tag||verified.name!==title||remote.tag(tag)!==commit) throw new Error('Stable release readback mismatch.');
  const stable=remote.assets(verified);
  for(const [name,bytes] of pending) {
    const asset=checkedAsset(remote,verified,stable,name);
    if(asset.size!==bytes.length||asset.id!==after.find(a=>a.name===name)?.id) throw new Error('Stable asset readback mismatch: '+name);
  }
  return verified;
}
function assertAllowed(platform,files,manifest) {
  const approved=allowed(platform,manifest);
  for(const name of files.keys()) if(!approved.has(name)) throw new Error('Unexpected publication file: '+name);
}
export function loadDirectory(platform,directory,expected={}) {
  const files=new Map(readdirSync(directory,{withFileTypes:true}).filter(f=>f.isFile()).map(f=>[f.name,readFileSync(join(directory,f.name))]));
  const manifest=verifyPlatform(platform,files,expected);
  assertAllowed(platform,files,manifest);
  return {platform,files,manifest};
}
export function publishRelease(remote,{root='.',identity,items}) {
  const prior=discover({...remote,list:()=>remote.list().filter(r=>r.tag_name!==`v${identity.version}`)}), sections=[];
  for(const item of items) {
    if(item.platform==='windows') {
      const manifest=verifyPlatform('windows',item.files,identity);
      manifest.changelog=windowsPublicationHistory({root,to:manifest.commit,count:manifest.versionCode,maxBytes:manifestLimit});
      const encode=()=>Buffer.from(JSON.stringify(manifest)+'\n');
      let bytes=encode();
      if(bytes.length>manifestLimit) {
        manifest.changelog={schemaVersion:1,truncated:true};
        bytes=encode();
      }
      item.files.set(current.names.windows,bytes);
    }
    const notes=changelog({root,platform:item.platform,from:prior[item.platform]?.manifest.commit??null,to:identity.commit});
    item.files.set(current.changelog(item.platform),Buffer.from(JSON.stringify(notes,null,2)+'\n'));
    const groups=[['Improvements',notes.improvements],['Fixes',notes.fixes]].filter(([,entries])=>entries.length).map(([title,entries])=>`### ${title}\n\n`+entries.map(e=>`- ${e.text} (${e.commit.slice(0,7)})`).join('\n'));
    sections.push(`## ${item.platform==='android'?'Android':item.platform==='windows'?'Windows':'Container'}\n\n`+groups.join('\n\n'));
  }
  return publishInventory(remote,{...identity,items,notes:sections.join('\n\n')});
}
export function main(argv=process.argv.slice(2)) {
  const command=argv.shift(),o=options(argv,['repository','directory','apk','apksigner','aapt','count','commit','digest']);
  if(command==='verify') {let count=0;for(const platform of ['android','windows','container']) {const path=join(o.directory,platform);if(existsSync(path)) {loadDirectory(platform,path);count++;}}if(!count)throw new Error('No platform inventory found.');return;}
  if(command==='package-android') {
    const identity=source(); const signer=invoke(o.apksigner,['verify','--verbose','--print-certs',o.apk]);
    const cert=verifiedAndroidSigner(signer);
    verifyAndroidBadging(invoke(o.aapt,['dump','badging',o.apk]),identity);
    const bytes=readFileSync(o.apk), name=current.apk, downloadApk=current.androidInstaller(identity.version), hash=sha256(bytes);
    mkdirSync(o.directory,{recursive:true});
    // The Daemon updater uses the fixed APK entry; human downloads are versioned.
    for(const filename of [downloadApk,name]) {
      writeFileSync(join(o.directory,filename),bytes);
      writeFileSync(join(o.directory,filename+'.sha256'),`${hash}  ${filename}\n`);
    }
    writeFileSync(join(o.directory,current.names.android),JSON.stringify({schemaVersion:1,platform:'android',applicationId,versionName:identity.version,versionCode:identity.count,commit:identity.commit,apk:{name,size:bytes.length,sha256:hash},downloadApk,signingCertificateSha256:cert},null,2)+'\n');
    return loadDirectory('android',o.directory,identity);
  }
  if(command==='container') {
    if(o.repository?.toLowerCase()!==repository) throw new Error('Daemon publication requires '+repository+'.');
    if(!sha.test(o.commit)||!/^sha256:[a-f0-9]{64}$/.test(o.digest??'')) throw new Error('Invalid container source/digest.');
    const m={schemaVersion:1,platform:'container',version:o.count,versionCode:Number(o.count),commit:o.commit,image:`${current.image}:${o.count}`,digest:o.digest};
    // Container keeps its numeric version identity, independently of native tags.
    const bytes=Buffer.from(JSON.stringify(m,null,2)+'\n'),name=current.names.container;
    verifyPlatform('container',new Map([[name,bytes]]));
    client(o.repository).verifyContainer(m);
    mkdirSync(o.directory,{recursive:true});writeFileSync(join(o.directory,name),bytes);return;
  }
  if(command==='publish') {
    if(o.repository?.toLowerCase()!==repository) throw new Error('Daemon publication requires '+repository+'.');
    const identity=source(),remote=client(o.repository),items=[];
    for(const platform of ['android','windows','container']) if(existsSync(join(o.directory,platform))) items.push(loadDirectory(platform,join(o.directory,platform),identity));
    return publishRelease(remote,{identity,items});
  }
  throw new Error('Expected package-android, verify, container or publish.');
}
if(process.argv[1]&&import.meta.url===pathToFileURL(resolve(process.argv[1])).href) {try{main();}catch(e){console.error(e.message);process.exitCode=1;}}
