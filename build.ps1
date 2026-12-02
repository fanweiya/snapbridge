param([switch]$Upload)

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:Path = (Join-Path $env:USERPROFILE 'go\bin') + ';' + $env:Path
foreach ($tool in @('go', 'mygo')) {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
        throw "找不到 $tool。需要 Go 1.27.3 与 MyGo CLI v0.10.0。"
    }
}
$work = Join-Path $PSScriptRoot '.verification\tmp'
New-Item -ItemType Directory -Path $work -Force | Out-Null
$env:TEMP = $work
$env:TMP = $work
$env:GOTMPDIR = $work
if (-not $env:MYGO_UPDATER_PRIVATE_KEY) {
    $keyFile = 'C:\workspace\fanweiya相关\snapbridge-keys\mygo-update.key'
    if (-not (Test-Path -LiteralPath $keyFile -PathType Leaf)) {
        throw '缺少更新签名私钥。请设置 MYGO_UPDATER_PRIVATE_KEY。'
    }
    $env:MYGO_UPDATER_PRIVATE_KEY = (Get-Content -LiteralPath $keyFile -Raw).Trim()
}
$buildArgs = @('build')
if ($Upload) { $buildArgs += '-upload' }
& mygo @buildArgs
if ($LASTEXITCODE -ne 0) { throw "mygo build 失败，退出码 $LASTEXITCODE" }
Get-ChildItem -LiteralPath 'build\windows-amd64' -File | Select-Object Name,Length
