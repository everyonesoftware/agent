import assert from 'node:assert/strict';
import fs from 'node:fs';
import test from 'node:test';

const app = new URL('../Agent.App/', import.meta.url);
const read = name => fs.readFileSync(new URL(name, app), 'utf8');
const shell = read('Shell.xaml');
const main = read('MainWindow.cs');

test('an exact query gets a compact inline split action rather than a broad research dialog', () => {
  const transcript = shell.split('<ScrollViewer x:Name="MessageScroll"')[1]?.split('</ScrollViewer>')[0];
  assert.match(transcript, /x:Name="SearchConsent"[^>]*Visibility="Collapsed"/);
  assert.match(transcript, /Text="Search the public web\?"/);
  assert.match(transcript, /Text="Query to send to Brave Search"/);
  assert.match(transcript, /x:Name="SearchQuery"[^>]*IsTextSelectionEnabled="True"/);
  assert.match(transcript, /x:Name="SearchAllow"[^>]*Content="Allow once"/);
  assert.match(transcript, /x:Name="SearchScope"[^>]*AutomationProperties.Name="Choose approval duration"/);
  assert.match(transcript, /x:Name="SearchCancel"[^>]*Content="Cancel"/);
  assert.doesNotMatch(main, /Allow Web Research for this task|Answer without browsing|EndResearchAsync/);
  assert.doesNotMatch(shell, /StopResearch|RevokeResearch/);
});

test('choosing a duration only changes the guarded primary action; Cancel owns server Stop', () => {
  const consent = read('MainWindow.SearchConsent.cs');
  const choose = consent.split('private void ShowSearchScopes()')[1].split('private async Task WatchSearchAsync')[0];
  assert.match(choose, /SearchDuration\.Once, SearchDuration\.Session, SearchDuration\.Always/);
  assert.match(choose, /turn\.Prompt != prompt[\s\S]*?turn\.Duration = duration;/);
  assert.doesNotMatch(choose, /AllowAsync\(|SubmitSearchAsync\(|PostAsync\(/);
  assert.match(consent, /Hook\("SearchAllow", AllowSearchAsync, false\)/);
  assert.match(consent, /Hook\("SearchCancel", CancelTurnAsync, false\)/);
  assert.match(consent, /await turn\.Protocol\.StopAsync[\s\S]*?if \(cancelled\)[\s\S]*?turn\.Operation\.Cancel\(\)/);
  assert.match(main, /await Task\.WhenAll\(watcher, turn\.AllowWork, turn\.StopWork\)/);
});

test('Settings mounts Permissions between Web Research and Memory with refreshed grants', () => {
  assert.match(shell, /x:Name="ResearchSection"[\s\S]*?x:Name="PermissionsSection"[\s\S]*?x:Name="MemorySection"/);
  assert.match(shell, /x:Name="PermissionsSection"[\s\S]*?Text="Permissions"[\s\S]*?x:Name="PermissionGrants"/);
  const settings = read('MainWindow.Settings.cs');
  assert.match(settings, /MountSettingsCard\(C<ContentControl>\("PermissionsSection"\)/);
  assert.match(settings, /RefreshResearchAsync,\s*RefreshPermissionsAsync,\s*RefreshMemoryAsync/);
  assert.match(main, /ClearSearchPermissions\(\)/);
});

test('Send consumes the per-message research opt-in before starting any network request', () => {
  const send = main.split('private async Task SendAsync()')[1].split('private async Task<ContentDialogResult>')[0];
  assert.match(send, /var researchToggle\s*=\s*C<CheckBox>\("ResearchToggle"\);\s*bool browse\s*=\s*researchToggle.IsChecked\s*==\s*true;\s*researchToggle.IsChecked\s*=\s*false;[\s\S]*?var turn\s*=\s*browse[\s\S]*?await turn.Protocol.PrepareAsync/);
  assert.match(send, /turn is null\s*\?\s*c.PostAsync\("\/api\/chat",payload,operation.Token\)\s*:\s*turn.Protocol.ChatAsync/);
});

test('Key replacement or removal clears and reconciles Permissions even after a failed acknowledgment', () => {
  const change = read('MainWindow.Settings.cs').split('private async Task ChangeResearchAsync')[1].split('private async Task SaveBudgetAsync')[0];
  assert.match(change, /changesKey = action is "verify" or "remove"/);
  assert.match(change, /if \(changesKey\) ClearSearchPermissions\([\s\S]*?try[\s\S]*?await c.PostAsync[\s\S]*?finally[\s\S]*?changesKey && IsCurrentSession\(c,epoch\)[\s\S]*?await RefreshPermissionsAsync\(\)/);
});
