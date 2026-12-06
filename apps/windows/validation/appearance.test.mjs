import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
const read = name => fs.readFileSync(new URL('../Daemon.App/' + name, import.meta.url), 'utf8');

test('Appearance is the first Settings card, with a native theme picker', () => {
  const shell = read('Shell.xaml');
  const appearance = shell.indexOf('x:Name="AppearanceSection"');
  assert.ok(appearance >= 0 && appearance < shell.indexOf('x:Name="UpdatesSection"'));
  assert.match(shell, /<StackPanel x:Name="AppearanceChoices"/);
});

test('Daemon has its own executable and Velopack package identity', () => {
  const shell = read('Shell.xaml');
  const project = read('Daemon.App.csproj');
  const build = fs.readFileSync(new URL('../../../scripts/windows-build.ps1', import.meta.url), 'utf8');
  assert.match(shell, /x:Name="AppIcon"[^>]*\/><TextBlock Text="Daemon"/);
  assert.match(project, /<ApplicationIcon>Assets\/Daemon.ico<\/ApplicationIcon>/);
  assert.match(build, /'--packId','DaemonWindows'.*'--mainExe','Daemon.exe','--packTitle','Daemon'/);
});
