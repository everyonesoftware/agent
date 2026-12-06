# Daemon for Windows

Native WinUI 3 runtime-XAML client (`Agent.App`, executable `Agent.exe`), shared protocol/update logic in `Agent.Core`, xUnit tests in `Agent.Core.Tests`. Package identity: `AgentWindows`. No WebView or local model runtime.

Appearance is local to the installation, separate from the protected sign-in and server address, and defaults to Red fox. Settings keeps the same open window and session when switching themes. The packaged application icon always remains Red fox. Windows may use the packaged shortcut icon for pinned or grouped taskbar buttons even when the live HWND supplies a different icon.

The installer display title is Daemon. Velopack installs the root launcher `Daemon.exe` while keeping `current/Agent.exe` and the `AgentWindows` package ID. An in-place upgrade can also leave the previous root `Agent.exe`; the running window accepts either launcher. The application does not rename links or user pins; Velopack owns shortcut maintenance. Fresh install, existing-install shortcut migration, and taskbar repaint are separate acceptance checks.

## CI interface

```powershell
./scripts/windows-build.ps1 -OutputDirectory dist/windows -Version 0.1.N -Commit <40-character-SHA>
./scripts/test-windows-installer.ps1 -InstallerPath dist/windows/AgentWindows-0.1.N-win-x64-Setup.exe -EvidenceDirectory dist/windows-smoke
```

Build requires native Windows, full clean Git history, .NET 10 SDK and unsigned distribution acknowledgement inherent in this script. Outputs directly in OutputDirectory: `AgentWindows-0.1.N-win-x64-Setup.exe`, `.exe.sha256`, `AgentWindows-0.1.N-win-x64-full.nupkg`, `releases.win-x64.json`, optional pinned-vpk-generated `RELEASES-win-x64`, and `agent-windows-release.json`. Intermediate publish/test files live in a unique system-temporary directory outside OutputDirectory and must not be release attachments. All release payload checks fail closed on missing native WinUI, Windows App Runtime, .NET runtime or merged PRI.

## Local compile gates (not release artifacts)

```sh
source /opt/data/tools/storage-env.sh
export PATH=/opt/data/tools/dotnet:$PATH
export LD_LIBRARY_PATH=/opt/data/tools/icu/usr/lib/x86_64-linux-gnu
node --test apps/windows/validation/*.test.mjs
/opt/data/tools/powershell-7.5.4/pwsh -NoProfile -File apps/windows/validation/packaging-contracts.ps1
 dotnet test apps/windows/Agent.Core.Tests/Agent.Core.Tests.csproj -c Release
 dotnet build apps/windows/Agent.App/Agent.App.csproj -c Release -p:OutputType=Library -p:WindowsAppSDKSelfContained=false -p:PrepareForRunDependsOn=CopyFilesToOutputDirectory
```

Native launch, runtime XAML, PasswordVault, title bar, accessibility, installation, real authenticated end-to-end behavior and installed upgrade are separate acceptance gates. Linux build outputs are never distributable.

## Conversation sidebar acceptance

On an interactive Windows desktop, set `TMPDIR` to a disposable scratch directory and run `pwsh -NoProfile -File apps/windows/validation/conversation-sidebar/run.ps1` from the repository root. The fixture builds a scratch copy, uses an in-memory session and loopback-only conversation endpoints, and does not restore account data, start the updater, or install anything. It drives rendered rows via Enter and UI Automation Invoke, then checks the exact detail requests, saved titles, transcripts, active highlights, and header geometry in pinned and compact layouts. Physical mouse/touch input is a separate acceptance check.

## Update panel acceptance

Settings mounts the `EveryoneSoftware.WindowsCommon` update panel directly and uses its shared card chrome for the Agent-owned sections. Agent still owns the changelog, update discovery, package verification and restart. The shared panel displays checksum verification as a message in its busy download state; the restart action remains unavailable until verification finishes.

Use an installed build with the changelog reader and a newer Windows offer. Verify the background check only discovers the offer. In Settings, confirm the compact current and offered version headings, activate both disclosures with the keyboard, and verify that only activating a commit or comparison link opens the browser. Check the links and wrapping at narrow width and increased text scale. Verify Download reaches Ready without restarting, and that only Restart and install applies the update. An offer from an older manifest without embedded history should remain downloadable and show Changelog unavailable.

## Search permission acceptance

Use the isolated real-router native fixture from `AGENTS.md` and a disposable test account. With a fixture Brave key starting `synthetic-native-`, use ordinary Send both for a prompt the fixture answers directly and for one that prompts the model to request search. The direct answer must not show a consent card. For the search, verify that the transcript displays the exact query, defaults to Allow once, and selecting a duration does not send approval until the primary button is activated. Test keyboard and mouse, dismissal of the duration menu, long query wrapping, and Cancel while an approval or chat reply is in flight. In Settings → Permissions, verify conversation/account scopes and revoke a grant; the next model-requested search outside a remaining grant should prompt again. Check that a permission changed elsewhere is reconciled by Refresh permissions. Do not use live credentials for this fixture.
