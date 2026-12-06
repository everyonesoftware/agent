import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

const app = new URL('../Daemon.App/', import.meta.url);
const shell = fs.readFileSync(new URL('Shell.xaml', app), 'utf8');
const layout = fs.readFileSync(new URL('MainWindow.ChatLayout.cs', app), 'utf8');
const main = fs.readFileSync(new URL('MainWindow.cs', app), 'utf8');
const composer = () => shell.split('<Border x:Name="ComposerCard"')[1]?.split('</Border>')[0];

test('the chat toolbar is part of the rounded composer, not the conversation header', () => {
  const card = composer();
  assert.ok(card, 'missing composer card');
  assert.match(card, /CornerRadius="8"/);
  for (const name of ['Composer', 'Models', 'Send']) assert.ok(card.includes(`x:Name="${name}"`), name);
  assert.doesNotMatch(card, /<CheckBox\b|ResearchToggle|Research public web/);
  assert.match(card, /<Button x:Name="Send"[^>]*Content="Send"/);
});

test('the signed-in shell has the web welcome and compact account footer', () => {
  assert.match(shell, /x:Name="Welcome"[\s\S]*?What can I help with\?[\s\S]*?Ask a question to start a conversation\./);
  const footer = shell.split('<Border x:Name="AccountFooter"')[1]?.split('</Border>')[0];
  assert.ok(footer, 'missing account footer');
  for (const name of ['SignedInAs', 'AccountInitial', 'SettingsNav']) assert.ok(footer.includes(`x:Name="${name}"`), name);
  assert.doesNotMatch(footer, /Your account|SidebarVersion/);
  assert.match(shell, /<ContentControl x:Name="UpdatesSection"[^>]*\/>/);
  const settings = fs.readFileSync(new URL('MainWindow.Settings.cs', app), 'utf8');
  assert.match(settings, /new WindowsUpdatesPanel\("Daemon", installedVersion\)/);
  assert.doesNotMatch(shell, /x:Name="ChatNav"/);
});

test('sidebar header right-aligns its accessible actions above the full-width search', () => {
  const sidebar = shell.split('<Border x:Name="Sidebar"')[1]?.split('<ListView x:Name="History"')[0];
  assert.match(sidebar, /<StackPanel(?=[^>]*HorizontalAlignment="Right")[^>]*>\s*<Button x:Name="NewChat"/);
  assert.doesNotMatch(sidebar.match(/<TextBox x:Name="HistorySearch"[^>]*>/)?.[0] ?? '', /\s(?:Width|MaxWidth|HorizontalAlignment)=/);
  assert.match(sidebar, /<StackPanel[^>]*Orientation="Horizontal"[^>]*>\s*<Button x:Name="NewChat"(?=[^>]*AutomationProperties.Name="New conversation")(?=[^>]*ToolTipService.ToolTip="New conversation")(?=[^>]*Width="44")(?=[^>]*Height="44")[^>]*>\s*<SymbolIcon Symbol="Add"\/>\s*<\/Button>\s*<ToggleButton x:Name="HistorySearchToggle"(?=[^>]*AutomationProperties.Name="Search conversations")(?=[^>]*ToolTipService.ToolTip="Search conversations")(?=[^>]*Width="44")(?=[^>]*Height="44")[^>]*>/);
  assert.match(sidebar, /<ToggleButton x:Name="HistorySearchToggle"[\s\S]*?<SymbolIcon Symbol="Find"\/>\s*<\/ToggleButton>\s*<\/StackPanel>\s*<TextBox x:Name="HistorySearch"(?=[^>]*Visibility="Collapsed")(?=[^>]*AutomationProperties.Name="Search conversations")[^>]*PlaceholderText="Search conversations"/);
  assert.match(sidebar, /x:Key="ToggleButtonForegroundChecked" Color="#b4d6a3"/);
});

test('conversation search uses the native toggle state, focuses the field, and restores the unfiltered history', () => {
  assert.match(layout, /searchToggle\.Checked[^\n]*SetHistorySearchOpen\(true\)/);
  assert.match(layout, /searchToggle\.Unchecked[^\n]*SetHistorySearchOpen\(false, restoreFocus: true\)/);
  assert.match(layout, /search\.Visibility = open \? Visibility.Visible : Visibility.Collapsed/);
  assert.match(layout, /if \(open\) search\.Focus\(FocusState.Programmatic\)/);
  assert.match(layout, /if \(restoreFocus\) searchToggle\.Focus\(FocusState.Programmatic\)/);
  assert.match(layout, /search\.Text = "";\s*if \(!rendering\) RenderConversationHistory\(\);/, 'clearing a collapsed WinUI TextBox must not rely on TextChanged to restore the list');
  assert.match(layout, /search\.TextChanged[^\n]*search\.Visibility == Visibility.Visible[^\n]*RenderConversationHistory\(\)/);
  assert.match(layout, /ConversationHistory\.Filter\(savedConversations, query,/);
});

test('Escape leaves IME alone and dismisses the search before the compact drawer', () => {
  assert.match(layout, /search\.TextCompositionStarted[^\n]*historySearchComposing = true/);
  assert.match(layout, /search\.TextCompositionEnded[^\n]*historySearchComposing = false/);
  assert.match(layout, /workspace\.PreviewKeyDown[\s\S]*?e.Key != VirtualKey.Escape \|\| historySearchComposing[\s\S]*?if \(searchToggle.IsChecked == true\)[\s\S]*?searchToggle.IsChecked = false;[\s\S]*?return;[\s\S]*?SetSidebarOpen\(false, true\)/);
  assert.match(layout, /!e.KeyStatus.WasKeyDown[^\n]*SetSidebarOpen\(false, true\)/);
});

test('search resets on drawer dismissal, entry into narrow layout, new conversation and account teardown', () => {
  assert.match(layout, /private void SetSidebarOpen\(bool show, bool moveFocus = false\)\s*\{\s*if \(!show\) SetHistorySearchOpen\(false\);\s*if \(!compactSidebar\) return;/, 'closing navigation also resets search when the sidebar is pinned open');
  assert.match(layout, /private void ShowSettings\(bool show\)[\s\S]*?SetSidebarOpen\(false, sidebarOpen\)/);
  assert.match(main, /private async Task LoadConversationAsync\(ConversationHistoryRow row\)[\s\S]*?chat\.Load\(row.Id,result\)[^\n]*ShowSettings\(false\)/);
  assert.match(layout, /if \(narrow && !compactSidebar\) SetHistorySearchOpen\(false\)/);
  assert.match(layout, /if \(!show\) C<Button>\("SidebarToggle"\)\.Focus[^\n]*\s*else if \(!C<Button>\("NewChat"\)\.Focus/);
  assert.match(main, /Hook\("NewChat",[^\n]*SetHistorySearchOpen\(false\)/);
  assert.match(main, /private void ResetAccountView\(\)[\s\S]*?rendering=true;[\s\S]*?SetHistorySearchOpen\(false\)/);
});

test('compact drawer disables the covered workspace and guards async composer refocus', () => {
  assert.match(layout, /C<ContentControl>\("WorkspaceContent"\)\.IsEnabled = !sidebarOpen/);
  assert.match(layout, /!settingsOpen && !sidebarOpen\) composer\.Focus/);
  const content = shell.split('<ContentControl x:Name="WorkspaceContent"')[1]?.split('</ContentControl>')[0];
  assert.ok(content?.includes('x:Name="ChatView"') && content.includes('x:Name="SettingsView"'));
  assert.ok(!content.includes('x:Name="Sidebar"'));
});
