param(
    [string]$Executable,
    [string]$AppName = 'SnapBridge.exe',
    [switch]$Existing
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root
$out = Join-Path $root '.verification\desktop'
New-Item -ItemType Directory -Path $out -Force | Out-Null
if (-not $Executable) { $Executable = Join-Path $root 'build\windows-amd64\SnapBridge.exe' }

function Invoke-Desktop([string[]]$InputArgs) {
    $raw = & agent-desktop @InputArgs
    $result = $raw | ConvertFrom-Json
    if (-not $result.ok) { throw $raw }
    return $result.data
}
function Find-Node($Node, [string]$Name, [string]$Action) {
    if ($Node.name -eq $Name -and $Node.ref_id -and $Node.available_actions -contains $Action) { return $Node }
    foreach ($child in $Node.children) {
        $found = Find-Node $child $Name $Action
        if ($found) { return $found }
    }
}
function Read-Window {
    return Invoke-Desktop -InputArgs @('snapshot','--app',$AppName,'--include-bounds','--timeout-ms','10000')
}
function Click-Control([string]$Name, [switch]$ClosesWindow) {
    $state = Read-Window
    $control = Find-Node $state.tree $Name 'Click'
    if (-not $control) { throw "找不到控件: $Name" }
    Invoke-Desktop -InputArgs @('click',$control.ref_id) | Out-Null
    if (-not $ClosesWindow) { Read-Window | Out-Null }
}

Invoke-Desktop -InputArgs @('status') | Out-Null
Invoke-Desktop -InputArgs @('skills','get','platform') | Out-Null
if (-not $Existing) {
    $started = Invoke-Desktop -InputArgs @('launch',$Executable,'--no-attach','--arg=--capture=region',"--arg=--save-dir=$out",'--cwd',$root)
} else {
    Invoke-Desktop -InputArgs @('--headed','press','ctrl+shift+a') | Out-Null
}
Invoke-Desktop -InputArgs @('wait','--window','SnapBridge','--app',$AppName,'--timeout','10000') | Out-Null
Invoke-Desktop -InputArgs @('--headed','focus-window','--app',$AppName) | Out-Null
Read-Window | Out-Null
Invoke-Desktop -InputArgs @('--headed','drag','--from-xy','150,250','--to-xy','750,700','--duration','1000') | Out-Null
Invoke-Desktop -InputArgs @('wait','--text','矩形','--app',$AppName,'--timeout','10000') | Out-Null
Read-Window | ConvertTo-Json -Depth 50 | Set-Content -LiteralPath (Join-Path $out 'selected.json') -Encoding utf8
Click-Control '矩形'
Invoke-Desktop -InputArgs @('--headed','drag','--from-xy','220,330','--to-xy','370,430','--duration','600') | Out-Null
Read-Window | Out-Null
Click-Control '文字'
Invoke-Desktop -InputArgs @('--headed','mouse-click','--xy','430,350') | Out-Null
$state = Read-Window
$field = Find-Node $state.tree '标注文字' 'SetValue'
if (-not $field) { throw '没有找到原生文字输入框' }
Invoke-Desktop -InputArgs @('set-value',$field.ref_id,'原生截图验证') | Out-Null
$state = Read-Window
$field = Find-Node $state.tree '标注文字' 'SetValue'
if ($field.value -ne '原生截图验证') { throw '原生文字输入回读不一致' }
Invoke-Desktop -InputArgs @('--headed','press','return','--app',$AppName) | Out-Null
Read-Window | Out-Null
Click-Control '复制完成' -ClosesWindow
$windows=Invoke-Desktop -InputArgs @('list-windows','--app',$AppName)
if ($windows.Count -gt 0) { throw '复制完成后截图窗口仍然存在' }
$clipboard = Invoke-Desktop -InputArgs @('clipboard-get','--format','text')
if (-not (Test-Path -LiteralPath $clipboard.text -PathType Leaf)) { throw '剪贴板文件路径不存在' }
$picture = Invoke-Desktop -InputArgs @('clipboard-get','--format','image','--out',(Join-Path $out 'clipboard.png'))
if ($picture.width -ne 600 -or $picture.height -ne 450) { throw '截图尺寸不正确' }
$files = Invoke-Desktop -InputArgs @('clipboard-get','--format','file-urls')
$record = @{ path=$clipboard.text; picture=$picture; fileList=$files; nativeText='原生截图验证'; region='600x450' }
$record | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath (Join-Path $out 'verification.json') -Encoding utf8
$record | ConvertTo-Json -Depth 10
if ($started) { Stop-Process -Id $started.pid -ErrorAction Stop }
