using System.Globalization;
using Agent.Core;
using Microsoft.UI.Input;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Automation;
using Microsoft.UI.Xaml.Automation.Peers;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Controls.Primitives;
using Microsoft.UI.Xaml.Media;
using Windows.System;
using Windows.UI;
using Windows.UI.Core;

namespace Agent.App;

public sealed partial class MainWindow
{
    private const string NewConversationTitle = "New conversation";
    private static readonly SolidColorBrush Muted = new(Color.FromArgb(255, 163, 174, 166));
    private static readonly SolidColorBrush SelectedConversation = new(Color.FromArgb(255, 44, 57, 48));
    private static readonly SolidColorBrush ActiveSettings = new(Color.FromArgb(255, 37, 42, 39));
    private static readonly SolidColorBrush Transparent = new(Microsoft.UI.Colors.Transparent);
    private IReadOnlyList<SavedConversation> savedConversations = [];
    private string chatTitle = NewConversationTitle;
    private bool settingsOpen, compactSidebar, sidebarOpen;
    private bool historyLoaded, historySearchComposing;

    private void WireChatLayout()
    {
        var workspace = C<Grid>("Workspace");
        var search = C<TextBox>("HistorySearch");
        var searchToggle = C<ToggleButton>("HistorySearchToggle");
        searchToggle.Checked += (_, _) => SetHistorySearchOpen(true);
        searchToggle.Unchecked += (_, _) => SetHistorySearchOpen(false, restoreFocus: true);
        search.TextChanged += (_, _) => { if (!rendering && search.Visibility == Visibility.Visible) RenderConversationHistory(); };
        search.TextCompositionStarted += (_, _) => historySearchComposing = true;
        search.TextCompositionEnded += (_, _) => historySearchComposing = false;
        search.LostFocus += (_, _) => historySearchComposing = false;

        var composer = C<TextBox>("Composer");
        bool composing = false;
        workspace.SizeChanged += (_, e) => ResizeSidebar(e.NewSize.Width);
        Hook("SidebarToggle", () => { SetSidebarOpen(!sidebarOpen, true); return Task.CompletedTask; }, false);
        Hook("SidebarBackdrop", () => { SetSidebarOpen(false, true); return Task.CompletedTask; }, false);
        workspace.PreviewKeyDown += (_, e) =>
        {
            if (e.Key != VirtualKey.Escape || historySearchComposing || composing) return;
            if (searchToggle.IsChecked == true)
            {
                e.Handled = true;
                if (!e.KeyStatus.WasKeyDown) searchToggle.IsChecked = false;
                return;
            }
            if (!sidebarOpen) return;
            e.Handled = true;
            // A held Escape must not dismiss both layers.
            if (!e.KeyStatus.WasKeyDown) SetSidebarOpen(false, true);
        };

        composer.TextCompositionStarted += (_, _) => composing = true;
        composer.TextCompositionEnded += (_, _) => composing = false;
        composer.LostFocus += (_, _) => composing = false;
        composer.PreviewKeyDown += async (_, e) =>
        {
            if (e.Key != VirtualKey.Enter || composing || IsKeyDown(VirtualKey.Shift)) return;
            e.Handled = true;
            if (e.KeyStatus.WasKeyDown || busy || string.IsNullOrWhiteSpace(composer.Text)) return;
            long epoch = accountEpoch;
            await GuardAsync(SendAsync);
            if (!closed && client is not null && epoch == accountEpoch && !settingsOpen && !sidebarOpen) composer.Focus(FocusState.Programmatic);
        };

        C<ScrollViewer>("MessageScroll").SizeChanged += (_, e) =>
            C<StackPanel>("Welcome").Margin = new Thickness(0, Math.Clamp(e.NewSize.Height * .17, 0, 120), 0, 0);

        C<ListView>("History").ItemClick += async (_, e) =>
        {
            // WinUI reports Content, not the container, for explicitly supplied ListViewItems.
            if (busy || rendering || e.ClickedItem is not StackPanel { Tag: ConversationHistoryRow row }) return;
            await GuardAsync(() => LoadConversationAsync(row));
        };
    }

    private void SetHistorySearchOpen(bool open, bool restoreFocus = false)
    {
        var search = C<TextBox>("HistorySearch");
        var searchToggle = C<ToggleButton>("HistorySearchToggle");
        if ((search.Visibility == Visibility.Visible) == open) return;
        // Update visibility before syncing the toggle so programmatic resets do not restore focus.
        search.Visibility = open ? Visibility.Visible : Visibility.Collapsed;
        searchToggle.IsChecked = open;
        if (open) search.Focus(FocusState.Programmatic);
        else
        {
            historySearchComposing = false;
            if (search.Text.Length != 0)
            {
                // A collapsed WinUI TextBox does not reliably raise TextChanged on a programmatic clear.
                search.Text = "";
                if (!rendering) RenderConversationHistory();
            }
            if (restoreFocus) searchToggle.Focus(FocusState.Programmatic);
        }
    }

    private static bool IsKeyDown(VirtualKey key) =>
        (InputKeyboardSource.GetKeyStateForCurrentThread(key) & CoreVirtualKeyStates.Down) != 0;

    private void ResizeSidebar(double width)
    {
        bool narrow = width < 700;
        if (narrow && !compactSidebar) SetHistorySearchOpen(false);
        compactSidebar = narrow;
        if (!compactSidebar) sidebarOpen = false;
        C<Grid>("Workspace").ColumnDefinitions[0].Width = new GridLength(compactSidebar ? 0 : 232);
        var sidebar = C<Border>("Sidebar");
        Grid.SetRow(sidebar, compactSidebar ? 1 : 0);
        Grid.SetRowSpan(sidebar, compactSidebar ? 1 : 2);
        Grid.SetColumnSpan(sidebar, compactSidebar ? 2 : 1);
        UpdateSidebar();
    }

    private void UpdateSidebar()
    {
        var toggle = C<Button>("SidebarToggle");
        var sidebar = C<Border>("Sidebar");
        toggle.Visibility = compactSidebar ? Visibility.Visible : Visibility.Collapsed;
        string label = sidebarOpen ? "Close conversations" : "Open conversations";
        AutomationProperties.SetName(toggle, label);
        ToolTipService.SetToolTip(toggle, label);
        C<ContentControl>("WorkspaceContent").IsEnabled = !sidebarOpen;
        sidebar.Visibility = !compactSidebar || sidebarOpen ? Visibility.Visible : Visibility.Collapsed;
        C<Button>("SidebarBackdrop").Visibility = sidebarOpen ? Visibility.Visible : Visibility.Collapsed;
    }

    private void SetSidebarOpen(bool show, bool moveFocus = false)
    {
        if (!show) SetHistorySearchOpen(false);
        if (!compactSidebar) return;
        sidebarOpen = show;
        UpdateSidebar();
        if (!moveFocus) return;
        if (!show) C<Button>("SidebarToggle").Focus(FocusState.Programmatic);
        else if (!C<Button>("NewChat").Focus(FocusState.Programmatic))
            C<ToggleButton>("HistorySearchToggle").Focus(FocusState.Programmatic);
    }

    private void RenderAccountName(string name)
    {
        C<TextBlock>("SignedInAs").Text = name;
        C<TextBlock>("AccountInitial").Text = name.Length == 0 ? "" : StringInfo.GetNextTextElement(name).ToUpperInvariant();
    }

    private void ShowSettings(bool show)
    {
        settingsOpen = show;
        C<Grid>("ChatView").Visibility = show ? Visibility.Collapsed : Visibility.Visible;
        C<ScrollViewer>("SettingsView").Visibility = show ? Visibility.Visible : Visibility.Collapsed;
        var button = C<Button>("SettingsNav");
        string label = show ? "Back to conversation" : "Settings";
        button.Background = show ? ActiveSettings : Transparent;
        if (show) button.Foreground = Sage;
        else button.ClearValue(Control.ForegroundProperty);
        AutomationProperties.SetName(button, label);
        ToolTipService.SetToolTip(button, label);
        RenderConversationTitle();
        SetSidebarOpen(false, sidebarOpen);
    }

    private void NavigateSettings(bool show)
    {
        if (settingsOpen && !show) C<ScrollViewer>("SettingsView").ChangeView(null, 0, null, true);
        ShowSettings(show);
        if (show) C<Button>("SettingsBack").Focus(FocusState.Programmatic);
        else if (compactSidebar) C<Button>("SidebarToggle").Focus(FocusState.Programmatic);
        else if (!C<Button>("SettingsNav").Focus(FocusState.Programmatic)) C<ToggleButton>("HistorySearchToggle").Focus(FocusState.Programmatic);
    }

    private void RenderConversationTitle() => C<TextBlock>("ConversationTitle").Text = settingsOpen ? "Settings" : chatTitle;

    private void RenderConversationHistory()
    {
        var history = C<ListView>("History");
        string query = C<TextBox>("HistorySearch").Text;
        var rows = ConversationHistory.Filter(savedConversations, query, DateTimeOffset.Now, TimeZoneInfo.Local).ToArray();
        history.Items.Clear();
        foreach (var group in rows.GroupBy(row => row.Group))
        {
            var heading = new TextBlock { Text = group.Key, Foreground = Muted, FontSize = 11,
                FontWeight = Microsoft.UI.Text.FontWeights.SemiBold, Margin = new Thickness(0, 8, 0, 4) };
            AutomationProperties.SetHeadingLevel(heading, AutomationHeadingLevel.Level2);
            history.Items.Add(new ListViewItem { Content = heading, IsEnabled = false, IsTabStop = false, MinHeight = 28 });
            foreach (var row in group)
            {
                var title = new TextBlock { Text = row.Title, FontSize = 12, TextWrapping = TextWrapping.Wrap,
                    MaxLines = 2, TextTrimming = TextTrimming.CharacterEllipsis };
                var content = new StackPanel { Spacing = 4, Tag = row };
                content.Children.Add(title);
                string date = row.LocalDate?.ToString("MMM d", CultureInfo.CurrentCulture) ?? "";
                if (date.Length != 0) content.Children.Add(new TextBlock { Text = date, FontSize = 10, Foreground = Muted });
                var entry = new ListViewItem { Content = content, Padding = new Thickness(10, 10, 6, 10),
                    HorizontalContentAlignment = HorizontalAlignment.Stretch };
                AutomationProperties.SetName(entry, date.Length == 0 ? row.Title : row.Title + ", " + date);
                ToolTipService.SetToolTip(entry, row.Title);
                history.Items.Add(entry);
            }
        }
        C<TextBlock>("HistoryEmpty").Text = historyLoaded && rows.Length == 0
            ? (string.IsNullOrWhiteSpace(query) ? "No saved conversations yet." : "No matching conversations.") : "";
        UpdateActiveConversation();
    }

    private void UpdateActiveConversation()
    {
        foreach (var item in C<ListView>("History").Items.OfType<ListViewItem>())
        {
            if (item.Content is not StackPanel { Tag: ConversationHistoryRow row }) continue;
            bool active = row.Id == chat.ConversationId;
            if (active) item.Background = SelectedConversation;
            else item.ClearValue(Control.BackgroundProperty);
            AutomationProperties.SetItemStatus(item, active ? "Current conversation" : "");
        }
    }
}
