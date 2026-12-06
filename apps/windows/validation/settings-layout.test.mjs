import assert from 'node:assert/strict';
import fs from 'node:fs';
import test from 'node:test';

const app = new URL('../Daemon.App/', import.meta.url);
const read = name => fs.readFileSync(new URL(name, app), 'utf8');
const shell = read('Shell.xaml');
const settings = read('MainWindow.Settings.cs');
const main = read('MainWindow.cs');
const layout = read('MainWindow.ChatLayout.cs');

test('Settings fits a bounded vertical viewport and groups every section into a card', () => {
  assert.match(shell, /<ScrollViewer x:Name="SettingsView"[^>]*HorizontalContentAlignment="Stretch"[^>]*HorizontalScrollBarVisibility="Disabled"[^>]*HorizontalScrollMode="Disabled"/);
  assert.match(shell, /<Grid x:Name="SettingsColumn"[^>]*MaxWidth="648"[^>]*Padding=/);
  for (const section of ['Updates', 'Connection', 'ChatGPT', 'Research', 'Permissions', 'Memory', 'Password', 'SignOut']) {
    assert.match(shell, new RegExp(`<ContentControl x:Name="${section}Section"[^>]*IsTabStop="False"`), section);
  }
  assert.doesNotMatch(shell, /x:Key="SettingsCard"/);
  assert.match(settings, /host\.Content = null;[\s\S]*slots\.Children\.Clear\(\);[\s\S]*SettingsCard\.Create\(header, body, glyph\)/);
  for (const group of ['ServerActions', 'AccountActions', 'DeviceActions', 'BraveActions', 'MemoryActions']) {
    assert.match(shell, new RegExp(`<StackPanel x:Name="${group}"[^>]*Spacing=`), group);
    assert.ok(settings.includes(`"${group}"`), group);
  }
  assert.match(settings, /SettingsColumn"\)\.SizeChanged/);
  assert.match(settings, /Orientation\.Vertical\s*:\s*Orientation\.Horizontal/);
});

test('Settings has a direct return action without depending on the compact drawer', () => {
  assert.match(shell, /<Button x:Name="SettingsBack"[^>]*Content="←  Back to conversation"/);
  assert.ok(main.includes('Hook("SettingsBack", LeaveSettingsAsync, false)'), 'Back uses the refresh-aware exit');
  assert.match(layout, /if \(show\) C<Button>\("SettingsBack"\)\.Focus/);
  assert.match(layout, /compactSidebar[\s\S]*?C<Button>\("SidebarToggle"\)/);
});

test('Back cancels the opening read and lets its busy gate settle before showing chat', () => {
  assert.ok(settings.includes('await RefreshSettingsAsync(refresh.Token)'));
  const exit = settings.slice(settings.indexOf('private async Task LeaveSettingsAsync()'));
  assert.ok(/openingSettingsCancellation\?\.Cancel\(\);\s*await opening;[\s\S]*?if \(!closed && settingsOpen && !busy\) NavigateSettings\(false\);/.test(exit));
  assert.ok(main.includes('!busy || openingSettingsCancellation is { IsCancellationRequested: false }'));
});

test('empty feedback does not consume rows but nonempty Settings messages remain visible', () => {
  for (const name of ['ProviderMessage', 'AllowanceFreshness', 'AllowanceMessage']) {
    assert.match(shell, new RegExp(`<TextBlock x:Name="${name}"[^>]*Visibility="Collapsed"`));
    assert.ok(settings.includes(`SetSettingsText("${name}"`), name);
  }
  assert.match(settings, /node\.Visibility = string\.IsNullOrEmpty\(text\) \? Visibility\.Collapsed : Visibility\.Visible/);
  assert.match(settings, /SetSettingsText\("ProviderMessage",\s*"Couldn’t check/);
  assert.match(settings, /SetSettingsText\("AllowanceMessage",\s*"Refresh failed/);
});

test('update offer keeps its product and version in the header, with collapsed cached change details', () => {
  assert.match(shell, /<ContentControl x:Name="UpdatesSection"[^>]*\/>/);
  assert.match(shell, /<ContentControl x:Name="ChangelogStaging"[^>]*Visibility="Collapsed"[^>]*>\s*<Expander x:Name="WhatsNew"[^>]*IsExpanded="False"[\s\S]*?x:Name="Changelog"/);
  assert.match(read('Daemon.App.csproj'), /PackageReference Include="EveryoneSoftware\.WindowsCommon" Version="\[0\.1\.15\]"/);
  assert.match(settings, /new WindowsUpdatesPanel\("Daemon", installedVersion\)/);
  assert.match(settings, /C<ContentControl>\("UpdatesSection"\)\.Content = panel\.View/);
  assert.doesNotMatch(main + settings, /WhatsNew"\)\.Expanding|LoadNotesAsync/);
  assert.match(settings, /notes\.Improvements\.Count \+ notes\.Fixes\.Count/);
  assert.match(settings, /notesContent\.Children\.Add\(new Expander\s*\{\s*Header = "Commit details"/);
});

test('Settings applies the selected theme to the update badge and all section badges', () => {
  const appearance = read('MainWindow.Appearance.cs');
  assert.match(settings, /settingsCards\.Add\(card\)/);
  const colors = 'theme[PaletteRole.Selection], theme[PaletteRole.Accent]';
  assert.ok(appearance.includes('SettingsCard.SetBadgeColors(card, ' + colors + ')'));
  assert.ok(appearance.includes('updatesPanel.SetBadgeColors(' + colors + ')'));
});

test('commit boxes are accessible native links with full Daemon destinations', () => {
  assert.match(settings, /WindowsGithubSource\.Repository\}\/compare\/\{notes\.From\}\.\.\.\{notes\.To\}/);
  assert.match(settings, /WindowsGithubSource\.Repository\}\/commit\/\{commit\.Sha\}/);
  assert.match(settings, /NavigateUri = new Uri\(uri\)/);
  assert.match(settings, /AutomationProperties\.SetName\(link, accessibleName\)/);
  assert.match(shell, /x:Name="Changelog"[\s\S]*?StackPanel\.Resources[\s\S]*?x:Key="Default"[\s\S]*?x:Key="Light"[\s\S]*?x:Key="HighContrast"[\s\S]*?x:Key="CommitLinkStyle" TargetType="HyperlinkButton"[\s\S]*?Value="Consolas"/);
});

test('the dispatcher delivers each phase; verification cannot enable restart or recheck', () => {
  assert.match(main, /updates\.Changed\s*\+=\s*status\s*=>\s*DispatcherQueue\.TryEnqueue\(\(\)\s*=>\s*RenderUpdates\(status\)\)/);
  assert.match(settings, /WindowsUpdatePhase\.Downloading or WindowsUpdatePhase\.Verifying => UpdatePhase\.Downloading/);
  assert.match(settings, /WindowsUpdatePhase\.Verifying => "Verifying update package…"/);
  assert.match(settings, /restartAllowed: status\.Phase == WindowsUpdatePhase\.Ready/);
  assert.doesNotMatch(settings, /AllowRecheckDuringDownloadOrReady\s*=\s*true/);
  for (const [action, handler] of [['Check', 'CheckAsync'], ['Download', 'DownloadAsync'], ['Restart', 'RestartAsync']]) {
    assert.match(settings, new RegExp(`panel\\.${action}Requested \\+= [^;]*GuardAsync\\(updates\\.${handler}, false\\)`));
  }
});
