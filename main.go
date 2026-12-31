package main

import (
	"flag"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

const appVersion = "0.2.10"

var (
	saveDir   string
	stateMu   sync.Mutex
	clipMode  = "both"
	captureMu sync.Mutex
	overlayMu sync.Mutex
	overlay   *mygo.Window
	tray      *mygo.Tray
)

func must(err error) {
	if err != nil {
		log.Panicf("version=%s error=%v", appVersion, err)
	}
}

func openRuntimeLog(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
}

func currentClipMode() string {
	stateMu.Lock()
	defer stateMu.Unlock()
	return clipMode
}

func validClipMode(mode string) bool {
	return mode == "image" || mode == "both" || mode == "path"
}

func setClipMode(mode string) {
	if !validClipMode(mode) {
		panic("未知的复制方式: " + mode)
	}
	stateMu.Lock()
	clipMode = mode
	stateMu.Unlock()
	refreshTrayMenu()
}

func openSaveDir() {
	must(os.MkdirAll(saveDir, 0o755))
	must(mygo.Shell.OpenPath(saveDir))
}

func writeShot(data []byte) (string, error) {
	now := time.Now()
	dir := filepath.Join(saveDir, now.Format("2006-01"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, "shot_"+now.Format("20060102_150405.000000000")+"_*.png")
	if err != nil {
		return "", err
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return "", writeErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	return file.Name(), nil
}

func fileURL(path string) ([]byte, error) {
	data, err := transfer.FileData(path)
	if err != nil {
		return nil, err
	}
	return data.Read(transfer.FileList)
}

func copyShot(path string, data []byte, mode string) error {
	if mode == "" {
		mode = currentClipMode()
	}
	if !validClipMode(mode) {
		return fmt.Errorf("未知的复制方式: %s", mode)
	}
	if mode == "image" {
		return mygo.Clipboard.Write(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, data))))
	}
	files, err := fileURL(path)
	if err != nil {
		return err
	}
	item := transfer.NewItem(transfer.Bytes(transfer.FileList, files), transfer.Bytes(transfer.Text, []byte(path)))
	if mode == "both" {
		item = transfer.NewItem(transfer.Bytes(transfer.FileList, files), transfer.Bytes(transfer.Text, []byte(path)), transfer.Bytes(transfer.PNG, data))
	}
	return mygo.Clipboard.Write(transfer.New(item))
}

func openCapture(mode string) {
	validateCaptureMode(mode)
	if !captureMu.TryLock() {
		log.Printf("operation=capture status=ignored reason=busy mode=%s", mode)
		return
	}
	defer captureMu.Unlock()
	started := time.Now()
	log.Printf("operation=capture status=start mode=%s", mode)
	closeOverlay()
	capture, err := CaptureScreen()
	must(err)
	bounds := capture.Image.Bounds()
	preset := image.Rectangle{}
	switch mode {
	case "region":
	case "fullscreen":
		preset = bounds
	case "window":
		window, err := ForegroundWindowRect()
		must(err)
		preset = window.Sub(image.Pt(capture.X, capture.Y)).Intersect(bounds)
		if preset.Empty() {
			panic("活动窗口没有可截取的区域")
		}
	default:
		panic("未知截图模式: " + mode)
	}
	log.Printf("operation=capture status=captured mode=%s bounds=%v origin=(%d,%d) elapsed=%s", mode, bounds, capture.X, capture.Y, time.Since(started))
	editor := newCaptureEditor(capture, preset)
	window := mygo.NewWindow(mygo.WindowOptions{
		Title: "SnapBridge", Width: 800, Height: 600,
		Content: ui.View(editor.view), Frameless: true, AlwaysOnTop: true,
		SkipTaskbar: true, Hidden: true, DisableResize: true, DisableMove: true,
		DisableMinimize: true, DisableMaximize: true, DisableShadow: true,
		DisableFullScreen: true, BackgroundColor: "#000000",
	})
	editor.window = window
	overlayMu.Lock()
	overlay = window
	overlayMu.Unlock()
	window.OnReadyToShow(func() {
		must(positionCaptureWindow(window, capture))
		window.Show()
		window.Focus()
	})
	window.OnClosed(func() {
		overlayMu.Lock()
		if overlay == window {
			overlay = nil
		}
		overlayMu.Unlock()
	})
}

func isCurrentOverlay(window *mygo.Window) bool {
	overlayMu.Lock()
	defer overlayMu.Unlock()
	return window != nil && overlay == window && !window.IsDestroyed()
}

func closeOverlay() {
	overlayMu.Lock()
	window := overlay
	overlay = nil
	overlayMu.Unlock()
	if window != nil && !window.IsDestroyed() {
		window.Close()
		dwmFlush()
	}
}

func (e *captureEditor) finish(mode string) {
	if mode == "" {
		mode = currentClipMode()
	}
	if !validClipMode(mode) {
		panic("未知的复制方式: " + mode)
	}
	if !captureMu.TryLock() {
		return
	}
	defer captureMu.Unlock()
	if !isCurrentOverlay(e.window) {
		return
	}
	if e.drag != "" {
		e.pointerUp(false)
	}
	e.commitText()
	started := time.Now()
	log.Printf("operation=export status=start mode=%s rect=%v annotations=%d", mode, e.cropRect(), len(e.shapes))
	data, err := e.encodePNG()
	must(err)
	log.Printf("operation=export status=encoded bytes=%d elapsed=%s", len(data), time.Since(started))
	path, err := writeShot(data)
	must(err)
	must(copyShot(path, data, mode))
	log.Printf("operation=export status=complete mode=%s path=%q bytes=%d elapsed=%s", mode, path, len(data), time.Since(started))
	closeOverlay()
}

func validateCaptureMode(mode string) {
	if mode != "region" && mode != "fullscreen" && mode != "window" {
		panic("未知截图模式: " + mode)
	}
}

func (e *captureEditor) cancel() {
	if !captureMu.TryLock() {
		return
	}
	defer captureMu.Unlock()
	if isCurrentOverlay(e.window) {
		closeOverlay()
	}
}

func buildTrayMenu() *mygo.Menu {
	radio := func(label, mode string) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Type: mygo.MenuItemRadio, Checked: currentClipMode() == mode, Click: func(*mygo.MenuItem, *mygo.Window) { setClipMode(mode) }}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "SnapBridge v" + appVersion, Disabled: true}, mygo.Separator(),
		{Label: "区域截图", Accelerator: "PrintScreen", Click: func(*mygo.MenuItem, *mygo.Window) { openCapture("region") }},
		{Label: "全屏截图", Accelerator: "Ctrl+PrintScreen", Click: func(*mygo.MenuItem, *mygo.Window) { openCapture("fullscreen") }},
		{Label: "当前窗口", Accelerator: "Alt+PrintScreen", Click: func(*mygo.MenuItem, *mygo.Window) { openCapture("window") }},
		mygo.Separator(),
		{Label: "复制内容", Submenu: []*mygo.MenuItem{radio("图片 + 路径", "both"), radio("只要图片", "image"), radio("只要路径", "path")}},
		{Label: "打开截图目录", Click: func(*mygo.MenuItem, *mygo.Window) { openSaveDir() }},
		updater.MenuItem(),
		{Label: "接管 Print Screen 键", Type: mygo.MenuItemCheckbox, Checked: snippingKeyOwned(), Click: func(item *mygo.MenuItem, _ *mygo.Window) {
			must(setSnippingKeyOwned(item.Checked))
			refreshTrayMenu()
		}}, mygo.Separator(),
		{Label: "退出 SnapBridge", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
}

func refreshTrayMenu() {
	if tray != nil {
		tray.SetMenu(buildTrayMenu())
	}
}

func setupTray() {
	var err error
	tray, err = mygo.NewTray(mygo.TrayOptions{ID: "main", Icon: trayIconPNG(), ToolTip: "SnapBridge v" + appVersion + " · PrintScreen 截图", Menu: buildTrayMenu()})
	must(err)
}

func registerHotkeys() {
	if !snippingKeyOwned() {
		must(setSnippingKeyOwned(true))
	}
	must(startSnapshotHook())
	for _, accelerator := range []string{"Ctrl+Shift+A", "F1"} {
		must(mygo.GlobalShortcut.Register(accelerator, func() { openCapture("region") }))
	}
}

func main() {
	configureUpdates()
	home, err := os.UserHomeDir()
	must(err)
	captureMode := flag.String("capture", "", "启动后打开截图：region/fullscreen/window")
	directory := flag.String("save-dir", filepath.Join(home, "Pictures", "SnapBridge"), "截图保存目录")
	flag.Parse()
	if *captureMode != "" {
		validateCaptureMode(*captureMode)
	}
	saveDir, err = filepath.Abs(*directory)
	must(err)
	configuration, err := os.UserConfigDir()
	must(err)
	logFile, err := openRuntimeLog(filepath.Join(configuration, "SnapBridge", "logs", "snapbridge.log"))
	must(err)
	log.SetOutput(logFile)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.Lshortfile)
	defer func() { must(logFile.Close()) }()
	log.Printf("operation=startup version=%s save_dir=%q", appVersion, saveDir)
	startUpdateCleanup()
	mygo.App.SetLanguages("zh-Hans", "en")
	mygo.Use(native.New(updater.Options{Icon: appIconPNG()}))
	mygo.App.WhenReady(func() {
		setupTray()
		registerHotkeys()
		if *captureMode != "" {
			openCapture(*captureMode)
		}
	})
	mygo.App.OnWindowAllClosed(func() {})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
