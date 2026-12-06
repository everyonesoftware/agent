#Requires -Version 7.2
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$OutputDirectory,
    [Parameter(Mandatory)][ValidatePattern('^0\.1\.[1-9][0-9]*$')][string]$Version,
    [Parameter(Mandatory)][ValidatePattern('^[a-f0-9]{40}$')][string]$Commit
)
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot
function Invoke-Checked([string]$Command, [string[]]$Arguments) {
    & $Command @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Command exited $LASTEXITCODE" }
}
function Git-Value([string[]]$Arguments) {
    $value = & git -C $root @Arguments
    if ($LASTEXITCODE -ne 0) { throw 'Git source verification failed' }
    return ($value -join "`n").Trim()
}
function Assert-SourceIdentity {
    if ((Git-Value @('rev-parse','--is-shallow-repository')) -ne 'false') { throw 'Full Git history required' }
    if ((Git-Value @('rev-parse','HEAD')) -cne $Commit) { throw 'Source SHA mismatch' }
    $count = [int](Git-Value @('rev-list','--count','HEAD'))
    if ($count -lt 1 -or $count -gt 65534 -or $Version -cne "0.1.$count") { throw 'Source commit-count version mismatch or assembly version overflow' }
    if (Git-Value @('status','--porcelain','--untracked-files=all')) { throw 'Release sources must be committed and clean' }
}
function Assert-TaskbarIcon([string]$Directory) {
    $icon = Get-Item -LiteralPath (Join-Path $Directory 'Assets/Daemon.ico')
    if ($icon.PSIsContainer -or $icon.Length -le 0) { throw 'Missing/empty Daemon taskbar artwork' }
    $hash = (Get-FileHash -LiteralPath $icon.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
    $unique = Get-Item -LiteralPath (Join-Path $Directory "Assets/Daemon-$hash.ico")
    if ($unique.PSIsContainer -or $unique.Length -ne $icon.Length -or
        (Get-FileHash -LiteralPath $unique.FullName -Algorithm SHA256).Hash.ToLowerInvariant() -cne $hash) {
        throw 'Missing/mismatched content-addressed taskbar icon'
    }
}
function Assert-DaemonArtwork([string]$Directory, [string]$Source, [switch]$StageAliases) {
    $manifest = Get-Content -LiteralPath (Join-Path $Source 'Daemon/themes.json') -Raw | ConvertFrom-Json
    $ids = @('fox','marten','hare','snow-leopard','mottled-cat','barn-owl')
    if ($manifest.default -cne 'fox' -or ($manifest.themes.id -join ',') -cne ($ids -join ',')) { throw 'Unexpected Daemon theme catalog' }
    $names = @('Daemon.ico','Daemon.png','Daemon/themes.json')
    foreach ($id in $ids) { $names += "Daemon/$id.ico", "Daemon/$id.png" }
    $destination = Join-Path $Directory 'Assets'
    foreach ($name in $names) {
        $sourceFile = Get-Item -LiteralPath (Join-Path $Source $name)
        $targetFile = Get-Item -LiteralPath (Join-Path $destination $name)
        if ($sourceFile.Length -le 0 -or $targetFile.Length -ne $sourceFile.Length -or
            (Get-FileHash -LiteralPath $targetFile.FullName).Hash -cne (Get-FileHash -LiteralPath $sourceFile.FullName).Hash) {
            throw "Published Daemon artwork mismatch: $name"
        }
    }
    if ((Get-FileHash -LiteralPath (Join-Path $destination 'Daemon.ico')).Hash -cne
        (Get-FileHash -LiteralPath (Join-Path $destination 'Daemon/fox.ico')).Hash) { throw 'The packaged default icon must be Red fox' }
    foreach ($id in ($ids | Where-Object { $_ -cne 'fox' })) {
        $icon = Join-Path $destination "Daemon/$id.ico"
        $hash = (Get-FileHash -LiteralPath $icon -Algorithm SHA256).Hash.ToLowerInvariant()
        $alias = Join-Path $destination "Daemon/$id-$hash.ico"
        if ($StageAliases) { Copy-Item -LiteralPath $icon -Destination $alias }
        if ((Get-FileHash -LiteralPath $alias -Algorithm SHA256).Hash.ToLowerInvariant() -cne $hash) { throw "Mismatched content-addressed icon for $id" }
    }
}
function Assert-Payload([string]$Directory) {
    $files = @(Get-ChildItem -LiteralPath $Directory -Recurse -Force)
    foreach ($file in $files) { if ($file.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw 'Payload must not contain links' } }
    foreach ($name in @('Daemon.exe','Daemon.dll','Daemon.Core.dll','Daemon.deps.json','Daemon.runtimeconfig.json','coreclr.dll','hostfxr.dll','Microsoft.UI.Xaml.dll','Microsoft.WindowsAppRuntime.dll','resources.pri','Assets/Daemon.ico','Assets/Daemon.png')) {
        $file = Get-Item -LiteralPath (Join-Path $Directory $name)
        if ($file.PSIsContainer -or $file.Length -le 0) { throw "Missing/empty self-contained payload: $name" }
    }
    $exe = [IO.File]::ReadAllBytes((Join-Path $Directory 'Daemon.exe'))
    if ($exe.Length -lt 64 -or $exe[0] -ne 0x4d -or $exe[1] -ne 0x5a) { throw 'Daemon.exe is not PE' }
    $offset = [BitConverter]::ToInt32($exe,60)
    if ($offset -lt 64 -or $offset -gt $exe.Length-6 -or [BitConverter]::ToUInt32($exe,$offset) -ne 0x4550 -or [BitConverter]::ToUInt16($exe,$offset+4) -ne 0x8664) { throw 'Daemon.exe is not Windows x64' }
    $runtime = (Get-Content -LiteralPath (Join-Path $Directory 'Daemon.runtimeconfig.json') -Raw | ConvertFrom-Json -AsHashtable).runtimeOptions
    if ($runtime.ContainsKey('framework') -or $runtime.ContainsKey('frameworks') -or -not $runtime.includedFrameworks) { throw 'Framework-dependent runtime is not distributable' }
    $deps = Get-Content -LiteralPath (Join-Path $Directory 'Daemon.deps.json') -Raw | ConvertFrom-Json -AsHashtable
    if ($deps.runtimeTarget.name -notlike '*win-x64' -or -not $deps.libraries.ContainsKey("Daemon/$Version")) { throw 'Payload dependency identity mismatch' }
    $info = [Diagnostics.FileVersionInfo]::GetVersionInfo((Join-Path $Directory 'Daemon.dll'))
    if ($info.ProductVersion -cne "$Version+$Commit") { throw 'Emitted informational version/source mismatch' }
    Assert-DaemonArtwork $Directory (Join-Path $root 'apps/windows/Daemon.App/Assets') -StageAliases
    Assert-TaskbarIcon $Directory
}
function Assert-Package([string]$PackagePath, [string]$PublishDirectory) {
    $zip = [IO.Compression.ZipFile]::OpenRead($PackagePath)
    try {
        $entries = [Collections.Generic.Dictionary[string,object]]::new([StringComparer]::OrdinalIgnoreCase)
        foreach ($entry in $zip.Entries) {
            $name = $entry.FullName
            if ($name.Contains('\') -or $name.StartsWith('/') -or $name.Contains(':') -or @($name.Split('/') | Where-Object { $_ -in @('.','..') }).Count -or (($entry.ExternalAttributes -shr 16) -band 0xF000) -eq 0xA000) { throw 'Unsafe package member' }
            if (-not $entries.TryAdd($name,$entry)) { throw 'Case-ambiguous package members' }
        }
        $nuspecs = @($zip.Entries | Where-Object { $_.FullName -match '^[^/]+\.nuspec$' })
        if ($nuspecs.Count -ne 1) { throw 'Ambiguous package manifest' }
        $reader = [IO.StreamReader]::new($nuspecs[0].Open())
        try { [xml]$manifest = $reader.ReadToEnd() } finally { $reader.Dispose() }
        $identity = @{ id='DaemonWindows'; version=$Version; title='Daemon'; mainExe='Daemon.exe'; channel='win-x64'; rid='win-x64';
            shortcutLocations='StartMenu'; shortcutAumid='velopack.DaemonWindows' }
        foreach ($field in $identity.Keys) {
            $value = $manifest.SelectNodes("//*[local-name()='metadata']/*[local-name()='$field']")
            if ($value.Count -ne 1 -or $value[0].InnerText -cne $identity[$field]) { throw "Package manifest identity mismatch: $field" }
        }
        if (-not $entries.ContainsKey('lib/app/Daemon_ExecutionStub.exe') -or
            $entries.ContainsKey('lib/app/Agent.exe') -or $entries.ContainsKey('lib/app/Agent.dll') -or
            $entries.ContainsKey('lib/app/Agent.Core.dll')) { throw 'Unexpected Daemon package executable inventory' }
        foreach ($file in Get-ChildItem -LiteralPath $PublishDirectory -Recurse -File) {
            $relative = [IO.Path]::GetRelativePath($PublishDirectory,$file.FullName).Replace('\','/')
            $key = "lib/app/$relative"
            if (-not $entries.ContainsKey($key)) { throw "Published file missing from nupkg: $relative" }
            $entry = $entries[$key]
            if ($entry.Length -ne $file.Length) { throw "Packaged byte length mismatch: $relative" }
            $stream = $entry.Open()
            try { $hash = [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($stream)) } finally { $stream.Dispose() }
            if ($hash -ne (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash) { throw "Packaged hash mismatch: $relative" }
        }
    } finally { $zip.Dispose() }
}
function Artifact([string]$Path) {
    $file = Get-Item -LiteralPath $Path
    if ($file.Length -le 0) { throw 'Empty release artifact' }
    return [ordered]@{ name=$file.Name; size=$file.Length; sha256=(Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant() }
}
function Assert-Feed([string]$FeedPath, [string]$PackagePath) {
    $feed = Get-Content -LiteralPath $FeedPath -Raw | ConvertFrom-Json
    $assets = @($feed.Assets)
    if ($assets.Count -ne 1) { throw 'Feed must contain exactly one full package' }
    $a = $assets[0]; $file = Get-Item -LiteralPath $PackagePath
    if ($a.PackageId -cne 'DaemonWindows' -or $a.Version -cne $Version -or $a.Type -cne 'Full' -or $a.FileName -cne $file.Name -or $a.Size -ne $file.Length) { throw 'Feed identity mismatch' }
    $verified = $false
    foreach ($algorithm in @('SHA256','SHA1')) {
        $property = $a.PSObject.Properties[$algorithm]
        if ($property -and $property.Value) {
            if ($property.Value -ine (Get-FileHash -LiteralPath $PackagePath -Algorithm $algorithm).Hash) { throw 'Feed package hash mismatch' }
            $verified = $true
        }
    }
    if (-not $verified) { throw 'Feed has no package digest' }
}
if (-not $IsWindows) { throw 'Native Windows is required; Linux compile output cannot be released' }
Assert-SourceIdentity
$output = [IO.Path]::GetFullPath($OutputDirectory)
if ((Test-Path -LiteralPath $output) -and @(Get-ChildItem -LiteralPath $output -Force).Count) { throw 'OutputDirectory must be new/empty' }
# Intermediates never enter the recursively uploaded release asset directory.
$work = Join-Path ([IO.Path]::GetTempPath()) ('DaemonWindows-build-' + [guid]::NewGuid().ToString('N'))
$publish = Join-Path $work 'publish'; $packed = Join-Path $work 'packed'
$null = New-Item -ItemType Directory -Path $work
$previousIcon = $env:VPK_ICON
try {
    Push-Location (Join-Path $root 'apps/windows')
    try {
        Invoke-Checked 'node' @('generate-icons.mjs')
        Assert-SourceIdentity
        Invoke-Checked 'dotnet' @('tool','restore','--tool-manifest','.config/dotnet-tools.json')
        $toolVersion = & dotnet tool run vpk -- --help
        if ($LASTEXITCODE -ne 0 -or ($toolVersion -join '') -notmatch '1\.2\.161') { throw 'Pinned vpk 1.2.161 required' }
        Invoke-Checked 'dotnet' @('test','Daemon.Core.Tests/Daemon.Core.Tests.csproj','-c','Release','--results-directory',(Join-Path $work 'tests'))
        $contracts = @(Get-ChildItem -LiteralPath 'validation' -Filter '*.test.mjs' | ForEach-Object FullName)
        Invoke-Checked 'node' (@('--test') + $contracts)
        Invoke-Checked (Join-Path $PSHOME 'pwsh.exe') @('-NoProfile','-File','validation/packaging-contracts.ps1')
        Invoke-Checked 'dotnet' @('publish','Daemon.App/Daemon.App.csproj','-c','Release','-r','win-x64','--self-contained','true','-p:WindowsAppSDKSelfContained=true','-p:AppxGeneratePriEnabled=true','-p:ContinuousIntegrationBuild=true',"-p:Version=$Version","-p:InformationalVersion=$Version+$Commit",'-o',$publish)
        Assert-Payload $publish
        $env:VPK_ICON = Join-Path $publish 'Assets/Daemon.ico'
        # The legacy package used Programs\Daemon.lnk. Use a vendor-scoped path to leave it untouched.
        Invoke-Checked 'dotnet' @('tool','run','vpk','--','[win]','pack','--packId','DaemonWindows','--packVersion',$Version,'--packDir',$publish,'--mainExe','Daemon.exe','--packTitle','Daemon','--packAuthors','Everyone Software','--runtime','win-x64','--channel','win-x64','--framework','vcredist143-x64','--noPortable','--noDefaultExclude','--exclude','(?!)','--delta','None','--shortcuts','StartMenu','--outputDir',$packed,'--yes','--skip-updates')
    } finally { Pop-Location }
    Assert-SourceIdentity
    $packageName = "DaemonWindows-$Version-win-x64-full.nupkg"
    $packagePath = Join-Path $packed $packageName
    Assert-Package $packagePath $publish
    Assert-Feed (Join-Path $packed 'releases.win-x64.json') $packagePath
    $package = Artifact $packagePath
    $null = New-Item -ItemType Directory -Path $output -Force
    $rawInstaller = Join-Path $packed 'DaemonWindows-win-x64-Setup.exe'
    $installerPath = Join-Path $output "DaemonWindows-$Version-win-x64-Setup.exe"
    Copy-Item -LiteralPath $rawInstaller -Destination $installerPath
    $installer = Artifact $installerPath
    if ($installer.sha256 -cne (Artifact $rawInstaller).sha256) { throw 'Staged installer byte mismatch' }
    foreach ($name in @($package.name,'releases.win-x64.json')) { Copy-Item -LiteralPath (Join-Path $packed $name) -Destination (Join-Path $output $name) }
    if (Test-Path -LiteralPath (Join-Path $packed 'RELEASES-win-x64')) { Copy-Item -LiteralPath (Join-Path $packed 'RELEASES-win-x64') -Destination $output }
    [IO.File]::WriteAllText((Join-Path $output ($installer.name+'.sha256')),($installer.sha256+'  '+$installer.name+"`n"))
    $manifest = [ordered]@{schemaVersion=1;platform='windows';version=$Version;versionCode=[int]$Version.Split('.')[2];commit=$Commit;installer=$installer;package=$package}
    [IO.File]::WriteAllText((Join-Path $output 'daemon-windows-release.json'),(($manifest | ConvertTo-Json -Depth 5)+"`n"))
    foreach ($artifact in @($installer,$package)) {
        $copied = Artifact (Join-Path $output $artifact.name)
        if ($copied.size -ne $artifact.size -or $copied.sha256 -cne $artifact.sha256) { throw 'Staged artifact byte mismatch' }
    }
    Write-Output "Unsigned Daemon $Version packaged. Native installed-window smoke is still required."
} finally {
    $env:VPK_ICON = $previousIcon
    # Retain failed build diagnostics outside the publication inventory.
    Write-Output "Build diagnostics: $work"
}
