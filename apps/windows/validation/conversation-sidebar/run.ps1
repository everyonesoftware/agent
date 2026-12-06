param([switch]$AppearanceOnly)
$ErrorActionPreference = 'Stop'
$here = $PSScriptRoot
if ([string]::IsNullOrEmpty($env:TMPDIR)) { throw 'Set TMPDIR to a disposable scratch directory.' }
$work = Join-Path $env:TMPDIR ('agent-conversation-sidebar-' + [Guid]::NewGuid().ToString('N'))
$null = New-Item -ItemType Directory -Path $work
node (Join-Path $here 'prepare.mjs') $work
if ($LASTEXITCODE -ne 0) { throw 'Could not prepare disposable source copy' }
dotnet build (Join-Path $work 'Daemon.App/Daemon.App.csproj') -c Release --nologo
if ($LASTEXITCODE -ne 0) { throw 'Disposable native build failed' }
$app = Join-Path $work 'Daemon.App/bin/Release/net10.0-windows10.0.19041.0/win-x64/Daemon.exe'
$oldDiagnostics = $env:DAEMON_STARTUP_DIAGNOSTICS
$oldAppearanceOnly = $env:AGENT_FIXTURE_APPEARANCE_ONLY
$env:DAEMON_STARTUP_DIAGNOSTICS = $work
$env:AGENT_FIXTURE_APPEARANCE_ONLY = if ($AppearanceOnly) { '1' } else { $null }
try {
    $p = Start-Process -FilePath $app -WorkingDirectory (Split-Path -Parent $app) -PassThru
    if (-not $p.WaitForExit(30000)) { throw 'Disposable sidebar fixture did not exit in 30 seconds' }
    Write-Output "Fixture PID $($p.Id), exit $($p.ExitCode), evidence $work"
    $startup = Join-Path $work 'startup-error.txt'
    if (Test-Path -LiteralPath $startup) { Get-Content -LiteralPath $startup }
    $result = Join-Path $work 'sidebar-result.log'
    if (!(Test-Path -LiteralPath $result)) { throw 'Disposable sidebar fixture did not reach its runtime assertions' }
    $results = Get-Content -LiteralPath $result
    $results
    if ($p.ExitCode -ne 0 -or $results[-1] -ne 'SUCCESS') { throw 'Disposable sidebar fixture failed' }
} finally {
    if ($p -and !$p.HasExited) { Stop-Process -Id $p.Id }
    $env:DAEMON_STARTUP_DIAGNOSTICS = $oldDiagnostics
    $env:AGENT_FIXTURE_APPEARANCE_ONLY = $oldAppearanceOnly
}
