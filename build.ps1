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
if ($Upload) {
    $publisher = 'C:\workspace\fanweiya相关\publish_mygo_r2.py'
    if (-not (Test-Path -LiteralPath $publisher -PathType Leaf)) {
        throw '缺少 MyGo R2 发布脚本。'
    }
    if (-not (Get-Command python -ErrorAction SilentlyContinue)) {
        throw '找不到 Python。'
    }
    & python -c 'import boto3, cryptography, packaging'
    if ($LASTEXITCODE -ne 0) { throw '缺少 MyGo R2 发布依赖，请安装 requirements-mygo-r2.txt。' }
    foreach ($variable in 'AWS_ACCESS_KEY_ID', 'AWS_SECRET_ACCESS_KEY') {
        if ([string]::IsNullOrWhiteSpace([Environment]::GetEnvironmentVariable($variable))) {
            throw "缺少 R2 发布环境变量：$variable"
        }
    }
    $configuration = Get-Content -LiteralPath 'mygo.json' -Raw | ConvertFrom-Json
}
if (-not $env:MYGO_UPDATER_PRIVATE_KEY) {
    $keyFile = 'C:\workspace\fanweiya相关\snapbridge-keys\mygo-update.key'
    if (-not (Test-Path -LiteralPath $keyFile -PathType Leaf)) {
        throw '缺少更新签名私钥。请设置 MYGO_UPDATER_PRIVATE_KEY。'
    }
    $env:MYGO_UPDATER_PRIVATE_KEY = (Get-Content -LiteralPath $keyFile -Raw).Trim()
}
& mygo build
if ($LASTEXITCODE -ne 0) { throw "mygo build 失败，退出码 $LASTEXITCODE" }
Get-ChildItem -LiteralPath 'build\windows-amd64' -File | Select-Object Name,Length
if ($Upload) {
    & python $publisher --prefix snapbridge --directory (Join-Path $PSScriptRoot 'build\windows-amd64') --version $configuration.version --public-key $configuration.updates.publicKey
    if ($LASTEXITCODE -ne 0) { throw 'R2 发布或历史文件清理失败。' }
}
