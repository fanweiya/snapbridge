<div align="center">

<img src="resources/icon.png" width="96" height="96" alt="SnapBridge">

# SnapBridge

**截图标注后，一次复制图片、文件和路径**<br>
在不同软件中粘贴同一张截图，由接收软件选择支持的格式。

[![最新版本](https://img.shields.io/github/v/release/fanweiya/snapbridge?color=2563eb)](https://github.com/fanweiya/snapbridge/releases/latest)
[![下载量](https://img.shields.io/github/downloads/fanweiya/snapbridge/total)](https://github.com/fanweiya/snapbridge/releases)
[![收藏数](https://img.shields.io/github/stars/fanweiya/snapbridge?style=flat)](https://github.com/fanweiya/snapbridge/stargazers)
[![CI](https://img.shields.io/github/actions/workflow/status/fanweiya/snapbridge/ci.yml?branch=main&label=CI)](https://github.com/fanweiya/snapbridge/actions/workflows/ci.yml)
<br>
[![Windows x64](https://img.shields.io/badge/Windows-x64-0078D4)](https://github.com/fanweiya/snapbridge/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/fanweiya/snapbridge?logo=go&logoColor=white)](go.mod)
[![许可证](https://img.shields.io/badge/license-MIT-15803d)](LICENSE)

[English](README.md) · **简体中文** &nbsp; | &nbsp; [下载便携版](https://github.com/fanweiya/snapbridge/releases/latest/download/SnapBridge.exe) · [Windows 安装包](https://github.com/fanweiya/snapbridge/releases/latest) · [更新日志](CHANGELOG.md)

</div>

## 截取第一张图片

1. 在当前用户可写的目录中运行 **SnapBridge.exe**，或从 [Releases](https://github.com/fanweiya/snapbridge/releases) 下载安装包。默认安装位置为 `%LOCALAPPDATA%\Programs\SnapBridge`。
2. 按 **Print Screen**，拖动鼠标框选区域，按 **A** 绘制箭头，再按 **Enter** 完成截图。
3. 在托盘菜单中选择「图片 + 路径」，依次在图像编辑器、文件资源管理器和纯文本编辑器中粘贴。三个软件可以分别读取图片、文件和路径。

每次完成复制都会在 `%USERPROFILE%\Pictures\SnapBridge\年-月` 中保存 PNG。取消截图不会创建文件。托盘菜单还提供「只要图片」和「只要路径」两种复制方式。

## 快捷键

| 快捷键 | 操作 |
| --- | --- |
| Print Screen、Ctrl+Shift+A 或 F1 | 区域截图 |
| Ctrl+Print Screen / Alt+Print Screen | 截取全部显示器画面或当前活动窗口 |
| V / R / A / F | 选择、矩形、箭头、画笔 |
| T / I / H / B | 文字、序号、高亮、马赛克 |
| Ctrl+Z / Ctrl+Y | 撤销或重做 |
| Delete 或 Backspace | 删除选中标注，未选中时撤销上一步操作 |
| Ctrl+A | 选择整个截图 |
| Enter、Ctrl+C 或使用选择工具双击 | 完成并复制 |
| Ctrl+Shift+C / Ctrl+S | 复制文件路径或保存并复制 |
| Esc | 取消文字编辑或取消截图 |

拖动选区边缘的手柄可以调整范围。按 **V** 移动标注或裁剪区域。绘制矩形时按住 **Shift** 可以得到正方形。编辑文字时，**Enter** 确认输入，**Shift+Enter** 换行。放大镜显示像素细节和屏幕坐标。工具栏提供六种颜色和三种笔画尺寸。工具栏默认贴在选区下沿，点工具栏上的「换边」按钮可翻到选区上沿，全屏选区时在贴底与贴顶之间切换，工具栏挡住要标的内容时用它让开。

工具栏三原型结论：A 整栏换边方案已落地（即上文「换边」按钮），B 临时隐藏（键盘流）方案已弃用。

## 托盘、文件与更新

程序启动后常驻系统托盘。通过托盘菜单可以截图、打开截图目录、选择复制方式、检查更新和退出。

SnapBridge 启动时通过当前用户的 `Control Panel\Keyboard\PrintScreenKeyForSnippingEnabled` 设置接管 Print Screen。取消勾选托盘菜单中的「接管 Print Screen 键」即可将按键归还给 Windows。**Win+Shift+S** 仍然可以使用。

在程序目录中执行以下命令可以直接进入截图界面并指定保存目录。`--capture` 支持 `region`、`fullscreen` 和 `window`。

```powershell
.\SnapBridge.exe --capture=region --save-dir=D:\Screenshots
```

`%APPDATA%\SnapBridge\logs\snapbridge.log` 记录截图范围、导出路径、耗时和错误信息。自动更新使用系统代理设置，下载完整更新包并校验 Ed25519 签名。请保留程序旁的 `.mygo-files`，供更新时核对已安装文件。

## 构建与测试

在 Windows x64 上安装 [go.mod](go.mod) 指定的 Go 版本。进入仓库根目录，执行本地构建和持续集成检查。

```powershell
go build -trimpath -ldflags "-s -w -H windowsgui" -o SnapBridge.exe .
pwsh -NoProfile -File scripts/ci.ps1
```

[scripts/ci.ps1](scripts/ci.ps1) 检查格式、依赖和静态问题，运行测试并编译 Windows 程序。测试覆盖像素导出、标注、撤销重做、选区调整和文字输入。桌面交互验证使用 [scripts/smoke-test.ps1](scripts/smoke-test.ps1)。

[main.go](main.go) 管理托盘和剪贴板，[editor.go](editor.go) 负责标注和 PNG 导出，[editor_view.go](editor_view.go) 处理编辑交互和快捷键。本地构建无需私钥。推送与版本号匹配的标签后，[发布流程](.github/workflows/release.yml) 仅在签名步骤读取 `update-signing` 环境中的项目专用 Ed25519 私钥，签署更新清单和完整包，自动发布到 GitHub Releases。

检查更新和下载完整包时优先直连 GitHub Releases。下载或验证失败时，依次通过 gh-proxy.com 和 gh-proxy.org 读取同一份公开文件。程序会验证清单签名，并在安装前校验完整包。旧版通过原地址获取过渡更新，安装后重启即可。

CI 额度路由：spending limit/budget 耗尽属额度耗尽、切 240；付款失败/卡异常不切；判定失败/超时默认 route=hosted，不挂发布链。

## 许可证

[MIT](LICENSE)
