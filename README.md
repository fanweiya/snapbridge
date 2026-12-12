# SnapBridge

Windows 原生 Go 截图标注工具。一次复制可以同时提供图片、文件和文本路径，粘贴目标自行读取支持的格式。

界面使用 MyGo 与 NuxtUI Go，截图直接保留原始 RGBA 像素，PNG 导出使用相同的标注绘制逻辑。程序使用单个 EXE，托盘、截图窗口与更新窗口均采用原生 Go 界面。

## 截图与标注

| 快捷键 | 操作 |
| --- | --- |
| PrintScreen | 区域截图 |
| Ctrl+PrintScreen | 整个虚拟桌面截图 |
| Alt+PrintScreen | 活动窗口截图 |
| Ctrl+Shift+A、F1 | 区域截图 |
| V、R、A、F、T、I、H、B | 选择、矩形、箭头、画笔、文字、序号、高亮、马赛克 |
| Ctrl+Z、Ctrl+Y | 撤销、重做 |
| Delete、Backspace | 删除选中标注；没有选中标注时撤销 |
| Ctrl+A | 选择整个截图 |
| Enter、Ctrl+C、选择工具双击 | 复制完成 |
| Ctrl+Shift+C | 复制文件路径 |
| Ctrl+S | 保存并复制 |
| Esc | 取消截图；编辑文字时取消文字 |

选区提供八个调整手柄。选择工具可以移动标注或移动裁切区域。矩形工具配合 Shift 绘制正方形。文字输入使用原生多行控件，Enter 确认、Shift+Enter 换行。放大镜显示截图像素与屏幕坐标。

取消重新选区或结束过小的选区手势时，原选区、标注与撤销记录保持完整。拖动期间使用撤销、重做、删除标注或切换工具会结束当前手势。

工具栏提供六种颜色、三种笔画尺寸，以及图片与路径、图片、路径三种剪贴板模式。每次复制都会在截图目录保存 PNG；取消截图不会创建文件。

## 后台运行

启动后程序保留在系统托盘。托盘菜单提供三种截图入口、剪贴板模式、截图目录、更新检查、Print Screen 归属设置与退出。

Windows 的 Print Screen 截图开关通过当前用户的 `Control Panel\Keyboard\PrintScreenKeyForSnippingEnabled` 设置管理。启动时接管 Print Screen，托盘菜单可以归还给系统。`Win+Shift+S` 继续由 Windows 处理。

截图保存在 `%USERPROFILE%\Pictures\SnapBridge\<年-月>`。文件名包含纳秒时间和唯一后缀，支持并发保存。

运行日志位于 `%APPDATA%\SnapBridge\logs\snapbridge.log`，记录版本、截图范围、导出阶段、输出路径、耗时和错误位置。

也可以直接打开截图界面并指定保存目录：

```powershell
SnapBridge.exe --capture=region --save-dir=D:\Screenshots
```

`--capture` 支持 `region`、`fullscreen`、`window`。

## 安装与更新

从 [Releases](https://github.com/fanweiya/snapbridge/releases) 下载 `SnapBridge.exe` 或 Windows 安装包。安装包默认使用当前用户的 `%LOCALAPPDATA%\Programs\SnapBridge`；便携版需要放在当前用户可写的目录。

自动更新通过官方发布地址检查版本，并使用系统代理设置下载更新包。更新包通过 Ed25519 签名校验。程序保留 `.mygo-files` 记录安装文件，启动后清理更新过程中的旧文件。独立图标资源已经在打包配置中排除。

## 构建

需要 Go 1.27.3 和 MyGo CLI v0.10.0：

```powershell
go install github.com/egoist/mygo/cmd/mygo@v0.10.0
powershell -ExecutionPolicy Bypass -File build.ps1
```

`build.ps1` 使用 `MYGO_UPDATER_PRIVATE_KEY` 环境变量提供更新签名私钥。构建输出位于 `build\windows-amd64`，包含 EXE、NSIS 安装包、签名更新归档与更新清单。

正式发布使用：

```powershell
pwsh -NoProfile -File build.ps1 -Upload
```

发布环境需要 `C:\workspace\fanweiya相关\publish_mygo_r2.py`、同目录 `requirements-mygo-r2.txt` 中的 Python 依赖，以及 `AWS_ACCESS_KEY_ID` 和 `AWS_SECRET_ACCESS_KEY` 环境变量。脚本在构建前检查发布依赖和凭据，上传并验证新版本文件后清理 R2 历史产物。

R2 的 `snapbridge/` 目录仅保留最新版程序、安装包、完整更新包、来自上一版本的差量包、安装脚本、校验文件和更新清单。

开发运行使用 `go run .` 或 `mygo dev`。中间结果保存在已忽略的 `.verification` 目录。

## 验证

```powershell
pwsh -NoProfile -File scripts\ci.ps1
powershell -ExecutionPolicy Bypass -File scripts\smoke-test.ps1
```

GitHub Actions 在 `main` 提交、Pull Request 和手动触发时执行 `scripts\ci.ps1`，检查 Go 格式、依赖完整性和静态问题，运行完整测试并编译 Windows 程序。验证产物和覆盖率报告保存在 `.verification\ci`。

自动化测试使用实际屏幕图像和 MyGo 视图引擎，覆盖原始像素导出、七类标注、操作历史、选区调整和文字输入。桌面验证使用 `agent-desktop` 的无障碍树与实际输入，并检查剪贴板和导出 PNG。

## 文件职责

| 文件 | 职责 |
| --- | --- |
| main.go | 托盘、截图会话、保存、剪贴板和更新窗口 |
| editor.go | 选区、标注模型、操作历史与 PNG 导出 |
| editor_view.go | 原生画布、工具栏、文字输入和快捷键 |
| overlay_windows.go | 虚拟桌面物理像素窗口定位 |
| capture_windows.go | Win32 屏幕与活动窗口捕获 |
| hotkey_windows.go | Print Screen 键盘钩子 |
| build.ps1 | 签名构建、R2 发布与历史文件清理 |
| mygo.json | 应用标识、资源、版本与发布配置 |

## 许可

[MIT](LICENSE)。使用的第三方项目包括 [MyGo](https://github.com/egoist/mygo)、[NuxtUI Go](https://github.com/josexy/nuxt-ui-go)、Go 标准库与 `golang.org/x`。
