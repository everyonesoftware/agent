using Daemon.Core;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Automation;
using Microsoft.UI.Xaml.Automation.Peers;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Controls.Primitives;

namespace Daemon.App;

public sealed partial class MainWindow
{
    private sealed class SearchTurn(AgentClient client, long epoch, long revision,
        CancellationTokenSource operation, ResearchSearch protocol)
    {
        internal AgentClient Client { get; } = client;
        internal long Epoch { get; } = epoch;
        internal long Revision { get; } = revision;
        internal CancellationTokenSource Operation { get; } = operation;
        internal ResearchSearch Protocol { get; } = protocol;
        internal bool Prepared, CancelBeforeStart, Stopping, Cancelled, Finishing, PollFailed, Allowing;
        internal Task StopWork = Task.CompletedTask, AllowWork = Task.CompletedTask;
        internal PendingSearch? Prompt;
        internal SearchDuration Duration = SearchDuration.Once;
        internal string AttemptedId = "", Feedback = "";
    }

    private SearchTurn? searchTurn;
    private MenuFlyout? searchScopeMenu;

    private void WireSearchConsent()
    {
        Hook("SearchAllow", AllowSearchAsync, false);
        Hook("SearchCancel", CancelTurnAsync, false);
        C<Button>("SearchScope").Click += (_, _) => ShowSearchScopes();
        AutomationProperties.SetLabeledBy(C<TextBlock>("SearchQuery"), C<TextBlock>("SearchQueryLabel"));
    }

    private bool OwnsSearchTurn(SearchTurn turn) =>
        searchTurn == turn && request == turn.Operation && IsCurrentSession(turn.Client, turn.Epoch) && chat.Revision == turn.Revision;

    private static bool CanAllow(SearchTurn turn) => !turn.Finishing && !turn.Stopping && !turn.Cancelled && !turn.PollFailed && !turn.Allowing
        && turn.Prompt is { } prompt && prompt.Id != turn.AttemptedId;

    private static string DurationLabel(SearchDuration duration) => duration switch
    {
        SearchDuration.Session => "Allow session",
        SearchDuration.Always => "Allow always",
        _ => "Allow once"
    };

    private static string DurationHelp(SearchDuration duration) => duration switch
    {
        SearchDuration.Session => "Allow public-web searches in this conversation.",
        SearchDuration.Always => "Allow public-web searches in all conversations for this account.",
        _ => "Allow only the query shown here."
    };

    private void ShowSearchScopes()
    {
        if (searchTurn is not { Prompt: { } prompt } turn || !OwnsSearchTurn(turn) || !CanAllow(turn)) return;
        var menu = new MenuFlyout { Placement = FlyoutPlacementMode.BottomEdgeAlignedRight };
        foreach (var duration in new[] { SearchDuration.Once, SearchDuration.Session, SearchDuration.Always })
        {
            var item = new ToggleMenuFlyoutItem { Text = DurationLabel(duration), IsChecked = turn.Duration == duration };
            AutomationProperties.SetHelpText(item, DurationHelp(duration));
            item.Click += (_, _) =>
            {
                if (searchScopeMenu != menu || !OwnsSearchTurn(turn) || turn.Prompt != prompt || !CanAllow(turn)) return;
                turn.Duration = duration;
                RenderSearchControls();
                DispatcherQueue.TryEnqueue(() =>
                {
                    if (OwnsSearchTurn(turn) && turn.Prompt == prompt && CanAllow(turn) && !sidebarOpen)
                        C<Button>("SearchAllow").Focus(FocusState.Programmatic);
                });
            };
            menu.Items.Add(item);
        }
        searchScopeMenu = menu;
        menu.ShowAt(C<Button>("SearchScope"));
    }

    private async Task WatchSearchAsync(SearchTurn turn, Task response, CancellationToken token)
    {
        while (!response.IsCompleted && OwnsSearchTurn(turn) && !turn.Finishing && !token.IsCancellationRequested)
        {
            try
            {
                var prompt = await turn.Protocol.ReadPendingAsync(token);
                if (response.IsCompleted || !OwnsSearchTurn(turn) || turn.Finishing || token.IsCancellationRequested) return;
                turn.PollFailed = false;
                bool changed = turn.Prompt != prompt;
                if (changed) SetSearchPrompt(turn, prompt);
                RenderSearchControls();
                if (changed && prompt is not null && !turn.Stopping && !turn.Cancelled)
                {
                    var scroll = C<ScrollViewer>("MessageScroll");
                    scroll.UpdateLayout();
                    scroll.ChangeView(null, double.MaxValue, null, true);
                    var query = C<TextBlock>("SearchQuery");
                    FrameworkElementAutomationPeer.FromElement(query)?.RaiseAutomationEvent(AutomationEvents.LiveRegionChanged);
                }
            }
            catch (SessionExpiredException) { return; }
            catch (OperationCanceledException) when (token.IsCancellationRequested) { return; }
            catch
            {
                if (!OwnsSearchTurn(turn) || turn.Finishing) return;
                turn.PollFailed = true;
                HideSearchScopes();
                RenderSearchControls();
            }
            try { await Task.Delay(TimeSpan.FromMilliseconds(450), token); }
            catch (OperationCanceledException) when (token.IsCancellationRequested) { return; }
        }
    }

    private async Task AllowSearchAsync()
    {
        if (searchTurn is not { Prompt: { } prompt } turn || !OwnsSearchTurn(turn) || !CanAllow(turn)) return;
        turn.AttemptedId = prompt.Id;
        turn.Allowing = true;
        HideSearchScopes();
        RenderSearchControls();
        turn.AllowWork = SubmitSearchAsync(turn, prompt, turn.Duration);
        await turn.AllowWork;
    }

    private async Task SubmitSearchAsync(SearchTurn turn, PendingSearch prompt, SearchDuration duration)
    {
        try
        {
            await turn.Protocol.AllowAsync(prompt, duration, turn.Operation.Token);
            if (OwnsSearchTurn(turn) && !turn.Finishing && turn.Prompt == prompt) SetSearchPrompt(turn, null);
        }
        catch (SessionExpiredException) { }
        catch (OperationCanceledException) when (turn.Operation.IsCancellationRequested) { }
        catch
        {
            if (OwnsSearchTurn(turn) && !turn.Finishing && turn.Prompt == prompt)
                turn.Feedback = "Permission was not confirmed. Daemon won’t send the approval again. You can cancel the response.";
        }
        finally
        {
            turn.Allowing = false;
            if (OwnsSearchTurn(turn) && !turn.Finishing) RenderSearchControls();
        }
    }

    private async Task CancelTurnAsync()
    {
        if (searchTurn is not { } turn) { request?.Cancel(); return; }
        if (!OwnsSearchTurn(turn) || turn.Stopping || turn.Cancelled || turn.Finishing) return;
        HideSearchScopes();
        if (!turn.Prepared)
        {
            turn.CancelBeforeStart = true;
            RenderSearchControls();
            return;
        }
        if (!turn.Protocol.HasTask)
        {
            turn.Operation.Cancel();
            return;
        }
        turn.Stopping = true;
        RenderSearchControls();
        turn.StopWork = StopSearchAsync(turn);
        await turn.StopWork;
    }

    private async Task StopSearchAsync(SearchTurn turn)
    {
        try
        {
            bool cancelled = await turn.Protocol.StopAsync(turn.Operation.Token);
            if (!OwnsSearchTurn(turn)) return;
            // If the response already committed, Stop returns a terminal task other than cancelled.
            // Let the chat response finish; don't cancel its body or discard a committed reply.
            if (cancelled)
            {
                turn.Cancelled = true;
                turn.Operation.Cancel();
                Notify("Response canceled.", false);
            }
        }
        catch (SessionExpiredException) { }
        catch (OperationCanceledException) when (turn.Operation.IsCancellationRequested) { }
        catch
        {
            if (OwnsSearchTurn(turn)) Notify("Cancellation was not confirmed. Check saved history if the response ends.");
        }
        finally
        {
            turn.Stopping = false;
            if (OwnsSearchTurn(turn)) RenderSearchControls();
        }
    }

    private void SetSearchPrompt(SearchTurn turn, PendingSearch? prompt)
    {
        HideSearchScopes();
        turn.Prompt = prompt;
        turn.Duration = SearchDuration.Once;
        turn.Feedback = "";
    }

    private void HideSearchScopes()
    {
        var menu = searchScopeMenu;
        searchScopeMenu = null;
        menu?.Hide();
    }

    private void ClearSearchConsent()
    {
        HideSearchScopes();
        searchTurn = null;
        RenderSearchControls();
    }

    private void RenderSearchControls()
    {
        if (closed) return;
        var turn = searchTurn;
        bool active = turn is not null && OwnsSearchTurn(turn) && !turn.Finishing && !turn.Cancelled;
        var prompt = active ? turn!.Prompt : null;
        if (!active) HideSearchScopes();
        C<Border>("SearchConsent").Visibility = prompt is null ? Visibility.Collapsed : Visibility.Visible;
        var query = C<TextBlock>("SearchQuery");
        if (query.Text != (prompt?.Query ?? "")) query.Text = prompt?.Query ?? "";
        var allow = C<Button>("SearchAllow");
        var duration = turn?.Duration ?? SearchDuration.Once;
        allow.Content = DurationLabel(duration);
        AutomationProperties.SetHelpText(allow, DurationHelp(duration));
        allow.IsEnabled = C<Button>("SearchScope").IsEnabled = active && CanAllow(turn!);
        C<Button>("SearchCancel").IsEnabled = active && !turn!.Stopping;
        var feedback = C<TextBlock>("SearchFeedback");
        feedback.Text = prompt is null ? "" : turn!.PollFailed ? "Couldn’t check the current search request." : turn.Feedback;
        feedback.Visibility = feedback.Text.Length == 0 ? Visibility.Collapsed : Visibility.Visible;
        var cancel = C<Button>("CancelRequest");
        C<Grid>("RequestActions").Visibility = cancel.Visibility = request is not null && (turn is null || active && prompt is null)
            ? Visibility.Visible : Visibility.Collapsed;
        cancel.IsEnabled = turn is null || !turn.Stopping && !turn.CancelBeforeStart;
    }
}
