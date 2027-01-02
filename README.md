<div align="center">

<img src="resources/icon.png" width="96" height="96" alt="SnapBridge">

# SnapBridge

**Capture once. Paste an image, a file or its path.**<br>
Annotate a Windows screenshot and copy all three formats in one step.

[![Release](https://img.shields.io/github/v/release/fanweiya/snapbridge?color=2563eb)](https://github.com/fanweiya/snapbridge/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/fanweiya/snapbridge/total)](https://github.com/fanweiya/snapbridge/releases)
[![Stars](https://img.shields.io/github/stars/fanweiya/snapbridge?style=flat)](https://github.com/fanweiya/snapbridge/stargazers)
[![CI](https://img.shields.io/github/actions/workflow/status/fanweiya/snapbridge/ci.yml?branch=main&label=CI)](https://github.com/fanweiya/snapbridge/actions/workflows/ci.yml)
<br>
[![Windows x64](https://img.shields.io/badge/Windows-x64-0078D4)](https://github.com/fanweiya/snapbridge/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/fanweiya/snapbridge?logo=go&logoColor=white)](go.mod)
[![License](https://img.shields.io/badge/license-MIT-15803d)](LICENSE)

**English** · [简体中文](README.zh-CN.md) &nbsp; | &nbsp; [Portable EXE](https://github.com/fanweiya/snapbridge/releases/latest/download/SnapBridge.exe) · [Windows installer](https://github.com/fanweiya/snapbridge/releases/latest) · [Changelog](CHANGELOG.md)

</div>

## Take a screenshot

1. Launch **SnapBridge.exe** from a writable folder, or run the installer from [Releases](https://github.com/fanweiya/snapbridge/releases). The installer uses `%LOCALAPPDATA%\Programs\SnapBridge` by default.
2. Press **Print Screen**, drag a rectangle and press **A** to draw an arrow. Press **Enter** to finish.
3. In the tray menu, choose the option that copies both the image and its path. Paste into an image editor, File Explorer and a text editor. Each app picks a format it accepts from the same clipboard.

Every completed copy saves a PNG in `%USERPROFILE%\Pictures\SnapBridge\YYYY-MM`. Canceling a capture creates no file. You can also set the tray menu to copy only the image or only its file path.

## Keyboard shortcuts

| Shortcut | Action |
| --- | --- |
| Print Screen, Ctrl+Shift+A or F1 | Capture a region |
| Ctrl+Print Screen / Alt+Print Screen | Capture all displays / the active window |
| V / R / A / F | Select / rectangle / arrow / freehand pen |
| T / I / H / B | Text / numbered marker / highlight / mosaic |
| Ctrl+Z / Ctrl+Y | Undo / redo |
| Delete or Backspace | Delete the selected annotation, or undo if none is selected |
| Ctrl+A | Select the full capture |
| Enter, Ctrl+C or double-click with V | Finish and copy |
| Ctrl+Shift+C / Ctrl+S | Copy the file path / save and copy |
| Esc | Cancel text editing or the capture |

Drag a handle to resize the selection. Use **V** to move an annotation or the crop. Hold **Shift** while drawing a rectangle to make a square. When editing text, **Enter** confirms and **Shift+Enter** starts a new line. The magnifier shows pixel detail and screen coordinates. The toolbar offers six colors and three stroke sizes. It sits below the selection by default; the flip button on the toolbar moves it above the selection (bottom to top for a fullscreen selection) when it covers what you want to annotate.

Toolbar prototype conclusion: option A (flipping the whole toolbar to the other side, the flip button above) shipped; option B (temporarily hiding it, the keyboard-flow variant) was dropped.

## Tray, files and updates

SnapBridge runs in the notification area. Use its tray menu to capture, open the screenshot folder, choose clipboard formats, check for updates or exit.

On startup, SnapBridge takes over Print Screen using the current user's `Control Panel\Keyboard\PrintScreenKeyForSnippingEnabled` setting. To return the key to Windows, turn off the Print Screen option in the tray menu. **Win+Shift+S** stays available.

To start a capture directly, run the following command from the app directory. The `--capture` options are `region`, `fullscreen` and `window`.

```powershell
.\SnapBridge.exe --capture=region --save-dir=D:\Screenshots
```

The log at `%APPDATA%\SnapBridge\logs\snapbridge.log` records capture bounds, export paths, timings and errors. The updater uses system proxy settings and verifies the full package's Ed25519 signature. Keep `.mygo-files` alongside the app so the updater can track installed files.

## Build and test

Use Windows x64 and the Go version in [go.mod](go.mod). For a local build or the same checks as CI, run these commands from the repository root.

```powershell
go build -trimpath -ldflags "-s -w -H windowsgui" -o SnapBridge.exe .
pwsh -NoProfile -File scripts/ci.ps1
```

[scripts/ci.ps1](scripts/ci.ps1) checks formatting, dependencies and static analysis, runs the tests and builds the Windows binary. Tests cover pixel export, annotations, undo and redo, selection handles and text input. Use [scripts/smoke-test.ps1](scripts/smoke-test.ps1) for an interactive desktop check.

[main.go](main.go) manages the tray and clipboard. [editor.go](editor.go) handles annotations and PNG export. [editor_view.go](editor_view.go) handles editing and shortcuts. Local builds need no signing key. Push a matching version tag to run the [release workflow](.github/workflows/release.yml). Only the signing step reads the project's Ed25519 key from the `update-signing` environment. The workflow signs the manifest and full package and publishes them to GitHub Releases.

The updater tries GitHub Releases directly, then gh-proxy.com and gh-proxy.org for the same public assets if a download or verification fails. It verifies the signed manifest and the package before installation. Older installations use their original address to find the transition release. Restart after updating.

CI quota routing: spending-limit/budget exhaustion counts as exhausted quota and switches to 240; payment failure/card problems do not switch; a failed or timed-out quota check defaults to route=hosted and does not block the release chain.

## License

[MIT](LICENSE)
