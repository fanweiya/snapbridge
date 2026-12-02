$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root
$work = Join-Path $root '.verification\ci'
$temporary = Join-Path $work 'tmp'
$cache = Join-Path $work 'go-cache'
New-Item -ItemType Directory -Path $temporary, $cache -Force | Out-Null
$env:TEMP = $temporary
$env:TMP = $temporary
$env:TMPDIR = $temporary
$env:GOTMPDIR = $temporary
$env:GOCACHE = $cache

function Invoke-Go([string[]]$GoArguments) {
    & go @GoArguments
    if ($LASTEXITCODE -ne 0) { throw "go $($GoArguments -join ' ') 失败，退出码 $LASTEXITCODE" }
}

$files = & git ls-files '*.go'
if ($LASTEXITCODE -ne 0) { throw '无法读取 Go 文件清单。' }
$unformatted = foreach ($file in $files) {
    $formatted = & gofmt $file
    if ($LASTEXITCODE -ne 0) { throw "gofmt 检查失败：$file" }
    $actual = [IO.File]::ReadAllText((Join-Path $root $file)).Replace("`r`n", "`n")
    if ($actual -cne (($formatted -join "`n") + "`n")) { $file }
}
if ($unformatted) { throw "以下文件需要 gofmt：`n$($unformatted -join "`n")" }

Invoke-Go -GoArguments @('mod', 'verify')
Invoke-Go -GoArguments @('vet', './...')
Invoke-Go -GoArguments @('test', '-count=1', '-timeout=10m', "-coverprofile=$work\coverage.out", './...')
Invoke-Go -GoArguments @('build', '-trimpath', '-ldflags=-s -w -H=windowsgui', '-o', (Join-Path $work 'SnapBridge.exe'), '.')
