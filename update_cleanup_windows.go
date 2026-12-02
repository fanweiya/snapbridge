package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func startUpdateCleanup() {
	go func() {
		executable, err := os.Executable()
		if err != nil {
			panic(err)
		}
		if err := cleanUpdatedFiles(filepath.Dir(executable), filepath.Base(executable)); err != nil {
			panic(err)
		}
	}()
}

func cleanUpdatedFiles(directory, executable string) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return fmt.Errorf("读取更新目录失败: %w", err)
	}
	names := []string{executable, "SnapBridge.exe", ".mygo-files", "icon.ico", "icon.png", "icon-preview.png", "tray-32.png", "tray-64.png"}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !isUpdatedFile(entry.Name(), names) {
			continue
		}
		if err := removeUpdatedFile(filepath.Join(directory, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func isUpdatedFile(name string, installed []string) bool {
	if !strings.HasPrefix(name, ".") {
		return false
	}
	separator := strings.LastIndex(name, ".old-")
	if separator <= 1 {
		return false
	}
	process := name[separator+5:]
	identifier, err := strconv.ParseUint(process, 10, 32)
	if err != nil || identifier == 0 || strconv.FormatUint(identifier, 10) != process {
		return false
	}
	for _, candidate := range installed {
		if strings.EqualFold(name[1:separator], candidate) {
			return true
		}
	}
	return false
}

func removeUpdatedFile(path string) error {
	deadline := time.Now().Add(30 * time.Second)
	for {
		err := os.Remove(path)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return nil
		}
		var code syscall.Errno
		if !errors.As(err, &code) || (code != 5 && code != 32 && code != 33) {
			return fmt.Errorf("清理更新文件失败: %w", err)
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("等待更新文件释放超时: %w", err)
		}
		time.Sleep(200 * time.Millisecond)
	}
}
