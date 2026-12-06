#Requires -Version 7.2
# Execute the real packaging validators without executing the native build.
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$root = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../..'))
$Version = '0.1.123'
[xml]$shell = Get-Content -LiteralPath (Join-Path $root 'apps/windows/Daemon.App/Shell.xaml') -Raw
$controls = @{}
foreach ($element in $shell.SelectNodes('//*')) {
    $name = $element.GetAttribute('Name','http://schemas.microsoft.com/winfx/2006/xaml')
    if ($name) {
        if ($controls.ContainsKey($name)) { throw "Duplicate native XAML name: $name" }
        $controls[$name] = $element.LocalName
    }
}
foreach ($source in Get-ChildItem -LiteralPath (Join-Path $root 'apps/windows/Daemon.App') -Filter 'MainWindow*.cs') {
    foreach ($lookup in [regex]::Matches((Get-Content -LiteralPath $source.FullName -Raw),'C<(?<type>\w+)>\("(?<name>\w+)"\)')) {
        $name = $lookup.Groups['name'].Value; $type = $lookup.Groups['type'].Value
        if (-not $controls.ContainsKey($name) -or $controls[$name] -cne $type) { throw "Missing/mistyped native XAML control: $name ($type)" }
    }
}
Write-Output 'PASS runtime XAML XML and all typed native control lookups'
$namespaces = [Xml.XmlNamespaceManager]::new($shell.NameTable)
$namespaces.AddNamespace('x', 'http://schemas.microsoft.com/winfx/2006/xaml')
$view = $shell.SelectSingleNode('//*[@x:Name="SettingsView"]', $namespaces)
$viewport = $view.SelectSingleNode('./*')
if ($viewport.LocalName -cne 'Grid' -or $viewport.HasAttribute('MaxWidth') -or
    $view.GetAttribute('HorizontalScrollMode') -cne 'Disabled' -or
    $view.GetAttribute('HorizontalScrollBarVisibility') -cne 'Disabled' -or
    $view.GetAttribute('HorizontalContentAlignment') -cne 'Stretch') { throw 'Settings must use a stretched, vertical-only viewport' }
$column = $viewport.SelectSingleNode('./*[@x:Name="SettingsColumn"]', $namespaces)
if ($column.GetAttribute('MaxWidth') -cne '648') { throw 'Settings lost its page-owned width cap' }
$hosts = @($column.SelectNodes('./*/*[@x:Name and not(@x:Name="ChangelogStaging")]', $namespaces))
$expected = @('AppearanceSection','UpdatesSection','ConnectionSection','ChatGPTSection','ResearchSection','PermissionsSection','MemorySection','PasswordSection','SignOutSection')
if (($hosts | ForEach-Object { $_.GetAttribute('Name','http://schemas.microsoft.com/winfx/2006/xaml') }) -join ',' -cne ($expected -join ',')) {
    throw 'Shared Settings card hosts missing or out of order'
}
foreach ($hostNode in $hosts) {
    if ($hostNode.LocalName -cne 'ContentControl' -or $hostNode.GetAttribute('IsTabStop') -cne 'False' -or
        $hostNode.GetAttribute('HorizontalContentAlignment') -cne 'Stretch') { throw 'Settings card host must stretch without adding a tab stop' }
}
if ($hosts[1].SelectNodes('./*').Count -ne 0) { throw 'Shared update panel must not be wrapped in another card' }
foreach ($hostNode in ($hosts | Where-Object { $_.GetAttribute('Name','http://schemas.microsoft.com/winfx/2006/xaml') -cne 'UpdatesSection' })) {
    $slots = $hostNode.SelectSingleNode('./*')
    $children = $slots.SelectNodes('./*')
    if ($slots.LocalName -cne 'StackPanel' -or $children.Count -ne 2 -or $children[1].LocalName -cne 'StackPanel') {
        throw 'Expected a header and a body in each Settings card staging host'
    }
}
Write-Output 'PASS shared Settings hosts, section order, width and slots'
$tokens = $null; $errors = $null
$ast = [Management.Automation.Language.Parser]::ParseFile((Join-Path $root 'scripts/windows-build.ps1'),[ref]$tokens,[ref]$errors)
if ($errors.Count) { throw ($errors -join "`n") }
foreach ($name in @('Assert-Package','Assert-Feed','Artifact','Assert-TaskbarIcon','Assert-DaemonArtwork')) {
    $definition = $ast.Find({ param($node) $node -is [Management.Automation.Language.FunctionDefinitionAst] -and $node.Name -eq $name },$true)
    if (-not $definition) { throw "Missing production validator: $name" }
    . ([scriptblock]::Create($definition.Extent.Text))
}
function Must-Reject([scriptblock]$Action,[string]$Label) {
    $rejected = $false
    try { & $Action } catch { $rejected = $true }
    if (-not $rejected) { throw "Validator accepted $Label" }
    Write-Output "PASS reject $Label"
}
$base = Join-Path ([IO.Path]::GetTempPath()) ('Daemon-pack-contract-' + [guid]::NewGuid().ToString('N'))
$null = New-Item -ItemType Directory -Path $base
try {
    $taskbarPublish = Join-Path $base 'taskbar-publish'
    $taskbarAssets = Join-Path $taskbarPublish 'Assets'; $null = New-Item -ItemType Directory -Path $taskbarAssets
    $originalIcon = Join-Path $taskbarAssets 'Daemon.ico'
    Copy-Item -LiteralPath (Join-Path $root 'apps/windows/Daemon.App/Assets/Daemon.ico') -Destination $originalIcon
    $iconHash = (Get-FileHash -LiteralPath $originalIcon -Algorithm SHA256).Hash.ToLowerInvariant()
    $uniqueIcon = Join-Path $taskbarAssets "Daemon-$iconHash.ico"
    Copy-Item -LiteralPath $originalIcon -Destination $uniqueIcon
    Assert-TaskbarIcon $taskbarPublish
    Write-Output 'PASS exact content-addressed taskbar icon bytes'
    $sourceAssets = Join-Path $root 'apps/windows/Daemon.App/Assets'
    Copy-Item -LiteralPath (Join-Path $sourceAssets 'Daemon.png') -Destination $taskbarAssets
    Copy-Item -LiteralPath (Join-Path $sourceAssets 'Daemon') -Destination $taskbarAssets -Recurse
    Assert-DaemonArtwork $taskbarPublish $sourceAssets -StageAliases
    Assert-DaemonArtwork $taskbarPublish $sourceAssets
    Write-Output 'PASS six Daemon themes and exact deployed artwork/alias bytes'
    $marten = @(Get-ChildItem -LiteralPath (Join-Path $taskbarAssets 'Daemon') -Filter 'marten-*.ico')[0]
    Copy-Item -LiteralPath (Join-Path $taskbarAssets 'Daemon/hare.ico') -Destination $marten.FullName -Force
    Must-Reject { Assert-DaemonArtwork $taskbarPublish $sourceAssets } 'swapped theme taskbar icon bytes'
    Remove-Item -LiteralPath (Join-Path $taskbarAssets 'Daemon/barn-owl.png')
    Must-Reject { Assert-DaemonArtwork $taskbarPublish $sourceAssets } 'missing theme artwork'
    Remove-Item -LiteralPath $uniqueIcon
    Must-Reject { Assert-TaskbarIcon $taskbarPublish } 'missing content-addressed taskbar icon'
    $corruptIcon = [IO.File]::ReadAllBytes($originalIcon); $corruptIcon[0] = $corruptIcon[0] -bxor 1
    [IO.File]::WriteAllBytes($uniqueIcon,$corruptIcon)
    Must-Reject { Assert-TaskbarIcon $taskbarPublish } 'mismatched content-addressed taskbar icon bytes with unchanged length'
    Copy-Item -LiteralPath $originalIcon -Destination $uniqueIcon -Force
    Assert-TaskbarIcon $taskbarPublish
    $publish = Join-Path $base 'publish'; $null = New-Item -ItemType Directory -Path $publish
    [IO.File]::WriteAllText((Join-Path $publish 'Daemon.dll'),'explicit test payload bytes')
    $package = Join-Path $base "DaemonWindows-$Version-win-x64-full.nupkg"
    $zip = [IO.Compression.ZipFile]::Open($package,[IO.Compression.ZipArchiveMode]::Create)
    try {
        $entry = $zip.CreateEntry('DaemonWindows.nuspec'); $writer = [IO.StreamWriter]::new($entry.Open())
        try { $writer.Write("<package><metadata><id>DaemonWindows</id><version>$Version</version><title>Daemon</title><mainExe>Daemon.exe</mainExe><channel>win-x64</channel><rid>win-x64</rid><shortcutLocations>StartMenu</shortcutLocations><shortcutAumid>velopack.DaemonWindows</shortcutAumid></metadata></package>") } finally { $writer.Dispose() }
        $null = [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip,(Join-Path $publish 'Daemon.dll'),'lib/app/Daemon.dll')
        $null = $zip.CreateEntry('lib/app/Daemon_ExecutionStub.exe')
    } finally { $zip.Dispose() }
    Assert-Package $package $publish
    Write-Output 'PASS exact published package bytes'
    $artifact = Artifact $package
    $feed = Join-Path $base 'releases.win-x64.json'
    $asset = @{ PackageId='DaemonWindows'; Version=$Version; Type='Full'; FileName=$artifact.name; Size=$artifact.size; SHA256=$artifact.sha256 }
    function Save-Feed { @{Assets=@($asset)} | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath $feed }
    Save-Feed; Assert-Feed $feed $package
    Write-Output 'PASS exact feed package identity and SHA256'
    $asset.Version='0.1.122'; Save-Feed; Must-Reject { Assert-Feed $feed $package } 'wrong feed version'
    $asset.Version=$Version; $asset.SHA256=('0'*64); Save-Feed; Must-Reject { Assert-Feed $feed $package } 'wrong feed digest'
    $asset.SHA256=$artifact.sha256; $asset.PackageId='OtherApp'; Save-Feed; Must-Reject { Assert-Feed $feed $package } 'wrong package identity'
    $zip = [IO.Compression.ZipFile]::Open($package,[IO.Compression.ZipArchiveMode]::Update)
    try { $null=$zip.CreateEntry('lib/app/Agent.exe') } finally { $zip.Dispose() }
    Must-Reject { Assert-Package $package $publish } 'legacy executable in Daemon package'
    $zip = [IO.Compression.ZipFile]::Open($package,[IO.Compression.ZipArchiveMode]::Update)
    try { $zip.GetEntry('lib/app/Agent.exe').Delete() } finally { $zip.Dispose() }
    [IO.File]::WriteAllText((Join-Path $publish 'Daemon.dll'),'same length different bytes')
    Must-Reject { Assert-Package $package $publish } 'changed packaged payload bytes'
    $zip = [IO.Compression.ZipFile]::Open($package,[IO.Compression.ZipArchiveMode]::Update)
    try { $null=$zip.CreateEntry('../escape') } finally { $zip.Dispose() }
    Must-Reject { Assert-Package $package $publish } 'traversal package entry'
} finally { Remove-Item -LiteralPath $base -Force -Recurse }
