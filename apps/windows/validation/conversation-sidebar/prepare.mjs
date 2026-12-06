import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const here = fileURLToPath(new URL('.', import.meta.url));
const repository = fileURLToPath(new URL('../../../../', import.meta.url));
const targetRoot = process.argv[2];
if (!targetRoot || !path.isAbsolute(targetRoot)) throw new Error('Provide an absolute disposable fixture directory.');
for (const name of new Set(execFileSync('git', ['ls-files', '--cached', '--others', '--exclude-standard', '-z', 'apps/windows/Daemon.App', 'apps/windows/Daemon.Core'], { cwd: repository, encoding: 'utf8' }).split('\0').filter(Boolean))) {
  if (!fs.existsSync(path.join(repository, name))) continue;
  const target = path.join(targetRoot, name.slice('apps/windows/'.length));
  fs.mkdirSync(path.dirname(target), { recursive: true });
  fs.copyFileSync(path.join(repository, name), target);
}
function replace(name, from, to) {
  const file = path.join(targetRoot, 'Daemon.App', name);
  const source = fs.readFileSync(file, 'utf8');
  if (!source.includes(from)) throw new Error(`Missing isolation hook in ${name}`);
  fs.writeFileSync(file, source.replace(from, to));
}
// Never run installed-app startup, account restoration, taskbar registration, or update discovery.
replace('Program.cs', 'VelopackApp.Build().SetAutoApplyOnStartup(false).Run();', '');
replace('Program.cs', 'window=new MainWindow();window.AttachTaskbarIdentity();window.Activate();', 'window=new MainWindow();window.Title="Daemon sidebar fixture (disposable)";window.Activate();');
replace('Program.cs', '_=window.CheckOnStartupAsync();', '');
replace('MainWindow.cs', 'root.Loaded+=async(_,_)=>await GuardAsync(RestoreAsync);', 'root.Loaded+=(_,_)=>root.DispatcherQueue.TryEnqueue(async()=>await RunSidebarFixtureAsync());');
replace('MainWindow.Appearance.cs', 'appearance = LocalSettings.Appearance;', 'appearance = new(Path.Combine(Environment.GetEnvironmentVariable("DAEMON_STARTUP_DIAGNOSTICS")!, "appearance.txt"));');
fs.copyFileSync(path.join(here, 'SidebarFixture.cs'), path.join(targetRoot, 'Daemon.App', 'SidebarFixture.cs'));
