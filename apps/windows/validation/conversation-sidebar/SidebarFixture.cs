using Daemon.Core;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Automation;
using Microsoft.UI.Xaml.Automation.Peers;
using Microsoft.UI.Xaml.Automation.Provider;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Controls.Primitives;
using Microsoft.UI.Xaml.Input;
using Microsoft.UI.Xaml.Media;
using System.Net;
using System.Net.Sockets;
using System.Runtime.InteropServices;
using System.Text;

namespace Daemon.App;

public sealed partial class MainWindow
{
    [DllImport("user32.dll")] private static extern IntPtr GetAncestor(IntPtr hwnd, uint flags);
    [DllImport("user32.dll")] private static extern IntPtr GetFocus();
    [DllImport("user32.dll")] private static extern bool PostMessage(IntPtr hwnd, uint msg, IntPtr wParam, IntPtr lParam);

    private sealed class FixtureVault : ISessionVault
    {
        public Task<string?> ReadAsync(string endpoint) => Task.FromResult<string?>("disposable-sidebar-token");
        public Task SaveAsync(string endpoint, string token) => throw new InvalidOperationException("Unexpected session write");
        public Task RemoveAsync(string endpoint) => throw new InvalidOperationException("Unexpected session removal");
    }

    private async Task RunSidebarFixtureAsync()
    {
        string log = Path.Combine(Environment.GetEnvironmentVariable("DAEMON_STARTUP_DIAGNOSTICS")!, "sidebar-result.log");
        void Result(string line) => File.AppendAllText(log, line + Environment.NewLine);
        void Check(bool ok, string description)
        {
            if (!ok) throw new InvalidOperationException(description);
            Result("PASS " + description);
        }
        Task Settle() => Task.Delay(180);
        async Task Until(Func<bool> predicate, string description)
        {
            for (int retry = 0; retry < 16 && !predicate(); retry++) await Settle();
            Check(predicate(), description);
        }
        T Peer<T>(Control control, PatternInterface pattern) where T : class =>
            (T)FrameworkElementAutomationPeer.CreatePeerForElement(control).GetPattern(pattern);
        IEnumerable<TextBlock> TextBlocks(DependencyObject parent)
        {
            if (parent is TextBlock text) yield return text;
            for (int i = 0; i < VisualTreeHelper.GetChildrenCount(parent); i++)
                foreach (var child in TextBlocks(VisualTreeHelper.GetChild(parent, i))) yield return child;
        }
        try
        {
            using var listener = new TcpListener(IPAddress.Loopback, 0);
            listener.Start();
            using var stop = new CancellationTokenSource();
            var requests = new System.Collections.Concurrent.ConcurrentQueue<string>();
            Task serve = Task.Run(async () =>
            {
                while (!stop.IsCancellationRequested)
                {
                    using var connection = await listener.AcceptTcpClientAsync(stop.Token);
                    using var stream = connection.GetStream();
                    using var reader = new StreamReader(stream, leaveOpen: true);
                    string[] requestLine = (await reader.ReadLineAsync(stop.Token) ?? "").Split(' ');
                    if (requestLine is not ["GET", _, _]) throw new InvalidOperationException("Expected a fixture GET");
                    string request = requestLine[1];
                    bool hasCookie = false;
                    while (await reader.ReadLineAsync(stop.Token) is { Length: > 0 } header)
                        hasCookie |= header.Equals("Cookie: everyoneagent_session=disposable-sidebar-token", StringComparison.OrdinalIgnoreCase);
                    if (!hasCookie) throw new InvalidOperationException("Fixture request had no synthetic session cookie");
                    requests.Enqueue(request);
                    string body = request switch
                    {
                        "/api/auth/me" => """{"username":"Disposable fixture"}""",
                        "/api/conversations" => """{"conversations":[{"id":"a","title":"Alpha prototype","updated_at":1796300000},{"id":"b","title":"Beta prototype","updated_at":0}]}""",
                        "/api/conversations/a" => """{"messages":[{"role":"user","content":"Alpha question"},{"role":"assistant","content":"Alpha transcript"}]}""",
                        "/api/conversations/b" => """{"messages":[{"role":"user","content":"Beta question"},{"role":"assistant","content":"Beta transcript"}]}""",
                        _ => throw new InvalidOperationException("Unexpected fixture route: " + request)
                    };
                    await stream.WriteAsync(Encoding.ASCII.GetBytes($"HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: {body.Length}\r\nConnection: close\r\n\r\n{body}"), stop.Token);
                }
            });
            try
            {
                client = new AgentClient(new Uri($"http://127.0.0.1:{((IPEndPoint)listener.LocalEndpoint).Port}"), new FixtureVault());
                var user = await client.RestoreAsync();
                restoring = false;
                RenderAuth(true);
                RenderAccountName(user.Text("username"));
                await RefreshHistoryAsync();
                await Settle();
                var search = C<TextBox>("HistorySearch");
                var toggle = C<ToggleButton>("HistorySearchToggle");
                var plus = C<Button>("NewChat");
                var sidebar = C<Border>("Sidebar");
                var history = C<ListView>("History");
                var title = C<TextBlock>("ConversationTitle");
                var messages = C<StackPanel>("Messages");
                var windowHandle = WinRT.Interop.WindowNative.GetWindowHandle(this);
                bool sawItemClick = false;
                history.ItemClick += (_, e) =>
                {
                    sawItemClick = true;
                    Result($"ItemClick payload: {e.ClickedItem?.GetType().FullName}");
                };
                ListViewItem Row(string name) => history.Items.OfType<ListViewItem>()
                    .Single(item => AutomationProperties.GetName(item).StartsWith(name, StringComparison.Ordinal));
                async Task PressEnter(ListViewItem row)
                {
                    await Until(() => row.ActualHeight > 0 && row.Focus(FocusState.Keyboard) &&
                        ReferenceEquals(FocusManager.GetFocusedElement(root.XamlRoot), row), "rendered row has keyboard focus");
                    // The input recipient must be this fixture window or one of its descendants.
                    var input = GetFocus();
                    if (input == IntPtr.Zero || GetAncestor(input, 2) != windowHandle) input = windowHandle;
                    if (!PostMessage(input, 0x100, 13, 0x001c0001) || !PostMessage(input, 0x101, 13, unchecked((int)0xc01c0001)))
                        throw new InvalidOperationException("Could not post Enter to fixture HWND");
                }

                bool HasTranscript(string prefix) => messages.Visibility == Visibility.Visible &&
                    TextBlocks(messages).Select(text => text.Text).Where(text => text != "Daemon" && text != "You")
                        .SequenceEqual(new[] { prefix + " question", prefix + " transcript" });
                bool IsActive(ListViewItem row) => ReferenceEquals(row.Background, SelectedConversation) &&
                    AutomationProperties.GetItemStatus(row) == "Current conversation";
                double Left(FrameworkElement element) => element.TransformToVisual(sidebar).TransformPoint(new()).X;
                bool ActionsAtRight() => plus.ActualWidth == 44 && plus.ActualHeight == 44 &&
                    toggle.ActualWidth == 44 && toggle.ActualHeight == 44 && Left(plus) < Left(toggle) &&
                    Math.Abs(Left(toggle) + toggle.ActualWidth - (sidebar.ActualWidth - sidebar.Padding.Right - sidebar.BorderThickness.Right)) < 1;

                if (Environment.GetEnvironmentVariable("AGENT_FIXTURE_APPEARANCE_ONLY") == "1")
                {
                    await LoadConversationAsync(ConversationHistory.Filter(savedConversations, "Beta", DateTimeOffset.Now, TimeZoneInfo.Local).Single());
                }
                else
                {
                Check(history.Items.OfType<ListViewItem>().Any(item => !item.IsEnabled && !item.IsTabStop), "date headings remain noninteractive");
                var alpha = Row("Alpha prototype");
                await PressEnter(alpha);
                await Until(() => sawItemClick, "Enter raises native ItemClick");
                await Until(() => requests.Contains("/api/conversations/a"), "default list opens exact Alpha route");
                await Until(() => !busy && HasTranscript("Alpha"), "default list renders Alpha transcript");
                Check(title.Text == "Alpha prototype" && IsActive(alpha), "default list renders saved title and active row");
                Check(ActionsAtRight(), "pinned sidebar actions align to right inset");

                AppWindow.Resize(new Windows.Graphics.SizeInt32(620, 700));
                await Until(() => compactSidebar && sidebar.Visibility == Visibility.Collapsed, "compact layout starts with drawer closed");
                Peer<IInvokeProvider>(C<Button>("SidebarToggle"), PatternInterface.Invoke).Invoke();
                await Until(() => sidebarOpen && ActionsAtRight(), "compact drawer actions align to right inset");
                Peer<IToggleProvider>(toggle, PatternInterface.Toggle).Toggle();
                await Until(() => search.Visibility == Visibility.Visible && search.ActualWidth > 0, "compact drawer opens native search");
                Check(Math.Abs(Left(search) + search.ActualWidth - (Left(toggle) + toggle.ActualWidth)) < 1 &&
                    Math.Abs(Left(search) - sidebar.Padding.Left) < 1, "search box spans both sidebar insets");
                search.Text = " beta ";
                await Until(() => !history.Items.OfType<ListViewItem>().Any(item => AutomationProperties.GetName(item).StartsWith("Alpha prototype", StringComparison.Ordinal)), "filter hides Alpha from the rendered list");
                var beta = Row("Beta prototype");
                await Until(() => beta.ActualHeight > 0, "filtered Beta row is laid out");
                Peer<IInvokeProvider>(beta, PatternInterface.Invoke).Invoke();
                await Until(() => requests.Contains("/api/conversations/b"), "filtered drawer opens exact Beta route");
                await Until(() => !busy && HasTranscript("Beta"), "filtered drawer renders Beta transcript");
                Check(title.Text == "Beta prototype" && !sidebarOpen && search.Text == "" &&
                    IsActive(Row("Beta prototype")) && !IsActive(Row("Alpha prototype")), "drawer closes, clears search and marks only Beta active");
                Check(requests.SequenceEqual(new[] { "/api/auth/me", "/api/conversations", "/api/conversations/a", "/api/conversations/b" }), "one GET per activation and no extra requests");
                }

                // Enter the existing Settings route without triggering unrelated live server reads.
                NavigateSettings(true);
                var choices = (RadioButtons)C<StackPanel>("AppearanceChoices").Children.Single();
                var options = choices.Items.OfType<RadioButton>().ToArray();
                await Until(() => options.All(option => option.XamlRoot is not null && option.ActualHeight > 0), "all six appearance choices are rendered");
                Check(options.Length == 6 && choices.SelectedIndex == 0 && selectedTheme.Id == "fox", "Red fox is initially selected");
                var appIcon = C<Image>("AppIcon");
                var originalImage = appIcon.Source;
                var surface = root.Background;
                var oldAccent = Accent.Color;
                long originalEpoch = accountEpoch;
                var priorRequests = requests.ToArray();
                Peer<ISelectionItemProvider>(options[1], PatternInterface.SelectionItem).Select();
                await Until(() => selectedTheme.Id == "marten", "native appearance radio selection applies Pine marten");
                Check(ReferenceEquals(root.Background, surface) && Accent.Color != oldAccent && !Equals(originalImage, appIcon.Source), "theme updates existing shell brushes and title artwork");
                Check(accountEpoch == originalEpoch && chat.ConversationId == "b" && settingsOpen && HasTranscript("Beta"), "appearance leaves the route, account and conversation intact");
                Check(appearance.Read() == "marten", "theme selection writes the isolated local preference");
                Peer<ISelectionItemProvider>(options[0], PatternInterface.SelectionItem).Select();
                await Until(() => selectedTheme.Id == "fox" && appearance.Read() == "fox", "switch back restores Red fox and persists it");
                Check(requests.SequenceEqual(priorRequests), "appearance issues no network requests");
            }
            finally
            {
                await stop.CancelAsync();
                try { await serve; } catch (OperationCanceledException) { }
            }
            Result("SUCCESS");
        }
        catch (Exception e) { Result("FAILED " + e); }
        Close();
    }
}
