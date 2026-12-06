import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

const app = new URL('../Daemon.App/', import.meta.url);
const read = name => fs.readFileSync(new URL(name, app), 'utf8');

test('title bar and sign-in use selected Daemon artwork without duplicate sidebar branding', () => {
  const shell = read('Shell.xaml');
  const window = read('MainWindow.Appearance.cs');
  for (const [name, size] of [['AppIcon', 20], ['SignInIcon', 40]]) {
    assert.match(shell, new RegExp(`<Image[^>]*x:Name="${name}"[^>]*Width="${size}"[^>]*Height="${size}"[^>]*AutomationProperties.AccessibilityView="Raw"[^>]*/>`));
  }
  const titleBar = shell.split('<Border x:Name="TitleBar"')[1]?.split('</Border>')[0];
  assert.match(titleBar, /<Image x:Name="AppIcon"[^>]*\/>\s*<TextBlock Text="Daemon"/);
  const sidebar = shell.split('<Border x:Name="Sidebar"')[1]?.split(/<\/Grid>\r?\n  <\/Border>/)[0];
  assert.ok(sidebar, 'missing sidebar');
  assert.doesNotMatch(sidebar, /<Image\b|Text="Daemon"/);


  assert.ok(window.includes('C<Image>("AppIcon").Source = image;'));
  assert.ok(window.includes('C<Image>("SignInIcon").Source = image;'));
  assert.ok(window.includes('LoadBrandImage(selectedTheme)'));
  assert.doesNotMatch(shell, /(?:Text|Content)="e1"/i);
});

test('executable branding stays fixed and running shell uses the selected icon without duplicate content items', () => {
  const project = read('Daemon.App.csproj');
  assert.match(project, /<ApplicationIcon>Assets\/Daemon.ico<\/ApplicationIcon>/);
  assert.ok(read('MainWindow.Appearance.cs').includes('AppWindow.SetIcon(selectedTheme.Id == DaemonAppearance.DefaultId'));
  assert.ok(read('MainWindow.Appearance.cs').includes('selectedTheme.Artwork(".ico")'));
  for (const asset of ['Daemon.ico', 'Daemon.png']) {
    const escaped = asset.replace('.', '\\.');
    assert.match(project, new RegExp(`<Content Remove="[^"]*Assets/${escaped}`));
    assert.match(project, new RegExp(`<None Remove="[^"]*Assets/${escaped}`));
    assert.equal([...project.matchAll(new RegExp(`<Content Include="Assets/${escaped}" CopyToOutputDirectory="PreserveNewest" CopyToPublishDirectory="PreserveNewest"`, 'g'))].length, 1);
  }
});
