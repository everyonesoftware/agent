using Daemon.Core;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Automation;
using Microsoft.UI.Xaml.Controls;

namespace Daemon.App;

public sealed partial class MainWindow
{
    private IReadOnlyList<SearchGrant> permissionGrants = [];
    private readonly List<Button> permissionActions = [];

    private void ClearSearchPermissions(string message = "")
    {
        accountView.MarkUnloaded(SettingsSection.Permissions);
        permissionGrants = [];
        permissionActions.Clear();
        C<StackPanel>("PermissionGrants").Children.Clear();
        SetSettingsText("PermissionsMessage", message);
    }

    private async Task RefreshPermissionsAsync(CancellationToken? cancellation = null)
    {
        var c = Need();
        long epoch = accountEpoch;
        var token = cancellation ?? accountLifetime.Token;
        ClearSearchPermissions("Loading permissions…");
        try
        {
            var grants = await new SearchPermissions(c).ReadAsync(token);
            token.ThrowIfCancellationRequested();
            if (IsCurrentSession(c, epoch)) RenderSearchPermissions(c, epoch, grants);
        }
        catch (OperationCanceledException) when (token.IsCancellationRequested)
        {
            if (IsCurrentSession(c, epoch)) ClearSearchPermissions();
            throw;
        }
        catch (SessionExpiredException) { throw; }
        catch
        {
            if (IsCurrentSession(c, epoch)) ClearSearchPermissions("Couldn’t load search permissions. Refresh to try again.");
        }
    }

    private void RenderSearchPermissions(AgentClient c, long epoch, IReadOnlyList<SearchGrant> grants)
    {
        var panel = C<StackPanel>("PermissionGrants");
        panel.Children.Clear();
        permissionActions.Clear();
        permissionGrants = grants;
        foreach (var grant in grants)
        {
            bool global = grant.Duration == SearchDuration.Always;
            string scope = global ? "All conversations" : "One conversation";
            string title = global ? "" : string.IsNullOrWhiteSpace(grant.Title) ? "Saved conversation" : grant.Title;
            var summary = new StackPanel { Spacing = 2, VerticalAlignment = VerticalAlignment.Center };
            summary.Children.Add(Text(scope, 13));
            if (title.Length != 0) summary.Children.Add(new TextBlock { Text = title, FontSize = 12, Foreground = Muted, TextWrapping = TextWrapping.Wrap });
            var revoke = new Button { Content = "Revoke", VerticalAlignment = VerticalAlignment.Center };
            AutomationProperties.SetName(revoke, global ? "Revoke search permission for all conversations" : "Revoke search permission for " + title);
            revoke.Click += async (_, _) =>
            {
                if (busy || !settingsOpen || !IsCurrentSession(c, epoch) || permissionGrants != grants) return;
                await GuardAsync(() => RevokeSearchPermissionAsync(c, epoch, grants, grant));
                if (!busy && settingsOpen && IsCurrentSession(c, epoch) && permissionGrants != grants)
                    (permissionActions.FirstOrDefault() ?? C<Button>("RefreshPermissions")).Focus(FocusState.Programmatic);
            };
            permissionActions.Add(revoke);
            var row = new Grid { ColumnSpacing = 8 };
            row.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
            row.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
            row.Children.Add(summary);
            Grid.SetColumn(revoke, 1);
            row.Children.Add(revoke);
            panel.Children.Add(row);
        }
        SetSettingsText("PermissionsMessage", grants.Count == 0 ? "No saved search permissions." : "");
        accountView.MarkLoaded(SettingsSection.Permissions);
        SetPermissionActions();
    }

    private async Task RevokeSearchPermissionAsync(AgentClient c, long epoch, IReadOnlyList<SearchGrant> snapshot, SearchGrant grant)
    {
        if (!settingsOpen || !IsCurrentSession(c, epoch) || permissionGrants != snapshot || !snapshot.Contains(grant)) return;
        accountView.Require(SettingsSection.Permissions);
        try
        {
            var remaining = await new SearchPermissions(c).RevokeAsync(grant, accountLifetime.Token);
            if (settingsOpen && IsCurrentSession(c, epoch) && permissionGrants == snapshot)
                RenderSearchPermissions(c, epoch, remaining);
        }
        catch (SessionExpiredException) { throw; }
        catch (OperationCanceledException) when (!IsCurrentSession(c, epoch)) { }
        catch
        {
            if (settingsOpen && IsCurrentSession(c, epoch) && permissionGrants == snapshot)
                ClearSearchPermissions("Revocation wasn’t confirmed. Refresh permissions to check the current list.");
        }
    }

    private void SetPermissionActions()
    {
        C<Button>("RefreshPermissions").IsEnabled = !busy;
        foreach (var action in permissionActions)
            action.IsEnabled = !busy && accountView.IsLoaded(SettingsSection.Permissions);
    }
}
