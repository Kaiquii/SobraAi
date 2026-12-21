[CmdletBinding()]
param([switch] $SkipBuild)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$taskMobileRoot = Split-Path -Parent $PSScriptRoot
$taskRepositoryRoot = Split-Path -Parent $taskMobileRoot

if (-not $SkipBuild) {
    & (Join-Path $PSScriptRoot 'test-harness.ps1') -Mode verify
    if ($LASTEXITCODE -ne 0) { throw 'A verificação Android/KMP falhou.' }
}

$taskApkSource = Join-Path $taskMobileRoot 'app/build/outputs/apk/debug/app-debug.apk'
if (-not (Test-Path -LiteralPath $taskApkSource -PathType Leaf)) { throw 'APK debug ausente. Execute o harness primeiro.' }
$taskOutput = Join-Path $taskMobileRoot '.artifacts/widgets-test'
[IO.Directory]::CreateDirectory($taskOutput) | Out-Null
$taskApkOutput = Join-Path $taskOutput 'SobraAi-widgets-novo-visual.apk'
Copy-Item -LiteralPath $taskApkSource -Destination $taskApkOutput -Force

$taskSourcePaths = @(& git -C $taskRepositoryRoot ls-files --cached --others --exclude-standard -- mobile)
if ($LASTEXITCODE -ne 0) { throw 'Não foi possível listar os fontes do projeto.' }
$taskSourcePaths += @(
    'AGENTS.md', 'project-rules.json', 'docs/rules.md', 'docs/git.md',
    'docs/codigo-sem-comentarios.md', 'docs/paridade-web-mobile.md', 'scripts/project-rules.mjs'
)
$taskSourcePaths = @($taskSourcePaths | Sort-Object -Unique | Where-Object {
    $_ -notmatch '(^|/)(build|\.gradle|\.kotlin|\.idea|\.artifacts|\.harness|\.agents|\.codex)(/|$)' -and
    $_ -notmatch '(^|/)(local\.properties|Local\.xcconfig|\.env([^/]*))$' -and
    $_ -notmatch '\.(jks|keystore|ppk|p12|pfx|pem|der)$'
})

Add-Type -AssemblyName System.IO.Compression.FileSystem
$taskZipOutput = Join-Path $taskOutput 'SobraAi-widgets-fontes-Mac.zip'
$taskZipStream = [IO.File]::Open($taskZipOutput, [IO.FileMode]::Create)
$taskArchive = [IO.Compression.ZipArchive]::new($taskZipStream, [IO.Compression.ZipArchiveMode]::Create)
$taskInventory = [Collections.Generic.List[object]]::new()
try {
    foreach ($taskRelativePath in $taskSourcePaths) {
        $taskFilePath = Join-Path $taskRepositoryRoot $taskRelativePath
        if (-not (Test-Path -LiteralPath $taskFilePath -PathType Leaf)) { throw "Fonte ausente: $taskRelativePath" }
        [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($taskArchive, $taskFilePath,
            "SobraAi-widgets/$taskRelativePath", [IO.Compression.CompressionLevel]::Optimal) | Out-Null
        $taskInventory.Add([PSCustomObject]@{
            path = $taskRelativePath
            sha256 = (Get-FileHash -LiteralPath $taskFilePath -Algorithm SHA256).Hash
        })
    }
} finally {
    $taskArchive.Dispose()
    $taskZipStream.Dispose()
}

$taskInventory | ConvertTo-Json -Depth 3 | Set-Content -LiteralPath (Join-Path $taskOutput 'fontes-sha256.json') -Encoding utf8
$taskMetadata = [PSCustomObject]@{
    createdAtUtc = [DateTime]::UtcNow.ToString('o')
    purpose = 'Teste manual de widgets. Não destinado à publicação.'
    apk = [PSCustomObject]@{
        file = [IO.Path]::GetFileName($taskApkOutput)
        sha256 = (Get-FileHash -LiteralPath $taskApkOutput -Algorithm SHA256).Hash
        bytes = (Get-Item -LiteralPath $taskApkOutput).Length
        variant = 'debug'
        replacesPlayStoreInstallation = $false
    }
    macSources = [PSCustomObject]@{
        file = [IO.Path]::GetFileName($taskZipOutput)
        sha256 = (Get-FileHash -LiteralPath $taskZipOutput -Algorithm SHA256).Hash
        files = $taskSourcePaths.Count
        includesPrivateConfiguration = $false
        includesSignedIpa = $false
    }
    buildExecutedByPackager = -not $SkipBuild.IsPresent
    pending = @('Build/link Swift/Xcode no Mac', 'Provisionamento App Groups', 'Teste real Android/iPhone')
}
$taskMetadata | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $taskOutput 'artefatos.json') -Encoding utf8
Copy-Item -LiteralPath (Join-Path $taskMobileRoot 'docs/testar-widgets.md') -Destination (Join-Path $taskOutput 'LEIA-ANTES-DE-TESTAR.md') -Force
Write-Output "APK e fontes para Mac preparados em $taskOutput"
