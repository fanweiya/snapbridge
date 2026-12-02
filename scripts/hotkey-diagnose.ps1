param([string]$AppName='SnapBridge.exe')
$ErrorActionPreference='Stop'
$root=Split-Path -Parent $PSScriptRoot
$work=Join-Path $root '.verification\tmp'
New-Item -ItemType Directory -Path $work -Force|Out-Null
$env:TEMP=$work
$env:TMP=$work
# agent-desktop 的按键列表不包含 Print Screen，此处发送实际 Windows 键盘事件。
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class SnapBridgeKeyboard {
    [DllImport("user32.dll")] public static extern void keybd_event(byte key, byte scan, uint flags, UIntPtr extra);
}
'@
function Invoke-Desktop([string[]]$InputArgs) {
    $raw=& agent-desktop @InputArgs
    $result=$raw|ConvertFrom-Json
    if (-not $result.ok) {throw $raw}
    return $result.data
}
foreach ($key in @('printscreen','ctrl+printscreen','alt+printscreen','ctrl+shift+a','f1')) {
    if ($key.EndsWith('printscreen')) {
        $modifier=0
        if ($key.StartsWith('ctrl+')) {$modifier=0x11}
        if ($key.StartsWith('alt+')) {$modifier=0x12}
        if ($modifier) {[SnapBridgeKeyboard]::keybd_event($modifier,0,0,[UIntPtr]::Zero)}
        [SnapBridgeKeyboard]::keybd_event(0x2c,0,0,[UIntPtr]::Zero)
        Start-Sleep -Milliseconds 60
        [SnapBridgeKeyboard]::keybd_event(0x2c,0,2,[UIntPtr]::Zero)
        if ($modifier) {[SnapBridgeKeyboard]::keybd_event($modifier,0,2,[UIntPtr]::Zero)}
    } else {
        Invoke-Desktop -InputArgs @('--headed','press',$key)|Out-Null
    }
    Invoke-Desktop -InputArgs @('wait','--window','SnapBridge','--app',$AppName,'--timeout','10000')|Out-Null
    $state=Invoke-Desktop -InputArgs @('snapshot','--app',$AppName,'-i','--include-bounds')
    Write-Output "$key 已打开 $($state.window.title)"
    Invoke-Desktop -InputArgs @('--headed','press','escape','--app',$AppName)|Out-Null
    $remaining=Invoke-Desktop -InputArgs @('list-windows','--app',$AppName)
    if ($remaining.Count -gt 0) {throw '截图取消后窗口仍然存在'}
}
