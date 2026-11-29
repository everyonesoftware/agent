# Agent native Windows

Native WinUI 3 runtime-XAML client (`Agent.App`, executable `Agent.exe`), shared protocol/update logic in `Agent.Core`, xUnit tests in `Agent.Core.Tests`. Package identity: `AgentWindows`. No WebView or local model runtime.

## CI interface

```powershell
./scripts/windows-build.ps1 -OutputDirectory dist/windows -Version 0.1.N -Commit <40-character-SHA>
./scripts/test-windows-installer.ps1 -InstallerPath dist/windows/AgentWindows-win-x64-Setup.exe -EvidenceDirectory dist/windows-smoke
```

Build requires native Windows, full clean Git history, .NET 10 SDK and unsigned distribution acknowledgement inherent in this script. Outputs directly in OutputDirectory: `AgentWindows-win-x64-Setup.exe`, `.exe.sha256`, `AgentWindows-0.1.N-win-x64-full.nupkg`, `releases.win-x64.json`, optional pinned-vpk-generated `RELEASES-win-x64`, and `agent-windows-release.json`. Intermediate publish/test files live in a unique system-temporary directory outside OutputDirectory and must not be release attachments. All release payload checks fail closed on missing native WinUI, Windows App Runtime, .NET runtime or merged PRI.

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

## Update panel acceptance

Settings mounts the `EveryoneSoftware.WindowsCommon` update panel directly and uses its shared card chrome for the six Agent-owned sections. Agent still owns the changelog, update discovery, package verification and restart. The shared panel displays checksum verification as a message in its busy download state; the restart action remains unavailable until verification finishes.

Use an installed build with the changelog reader and a newer Windows offer. Verify the background check only discovers the offer. In Settings, confirm the compact current and offered version headings, activate both disclosures with the keyboard, and verify that only activating a commit or comparison link opens the browser. Check the links and wrapping at narrow width and increased text scale. Verify Download reaches Ready without restarting, and that only Restart and install applies the update. An offer from an older manifest without embedded history should remain downloadable and show Changelog unavailable.
