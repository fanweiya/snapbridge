package main

import (
	"fmt"
	"syscall"

	"github.com/egoist/mygo"
)

var setCaptureWindowPos = syscall.NewLazyDLL("user32.dll").NewProc("SetWindowPos")

func positionCaptureWindow(window *mygo.Window, capture *ScreenCapture) error {
	bounds := capture.Image.Bounds()
	result, _, err := setCaptureWindowPos.Call(window.NativeHandle(), ^uintptr(0), uintptr(capture.X), uintptr(capture.Y), uintptr(bounds.Dx()), uintptr(bounds.Dy()), 0x0010)
	if result == 0 {
		return fmt.Errorf("设置截图窗口范围失败: %w", err)
	}
	return nil
}
