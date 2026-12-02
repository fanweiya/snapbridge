package main

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func copyCleanupExecutable(t *testing.T, destination string) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.Open(executable)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := source.Close(); err != nil {
			t.Error(err)
		}
	})
	target, err := os.Create(destination)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(target, source); err != nil {
		t.Fatal(err)
	}
	if err := target.Close(); err != nil {
		t.Fatal(err)
	}
}

func cleanupTestDirectory(t *testing.T) string {
	t.Helper()
	if err := os.MkdirAll(".verification", 0o755); err != nil {
		t.Fatal(err)
	}
	directory, err := os.MkdirTemp(".verification", "update-cleanup-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(directory); err != nil {
			t.Error(err)
		}
	})
	return directory
}

func TestUpdatedFileCleanupWaitsForWindowsHandle(t *testing.T) {
	directory := cleanupTestDirectory(t)
	old := filepath.Join(directory, ".SnapBridge.exe.old-"+strconv.Itoa(os.Getpid()))
	copyCleanupExecutable(t, old)
	path, err := windows.UTF16PtrFromString(old)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(path, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			if err := windows.CloseHandle(handle); err != nil {
				t.Error(err)
			}
		}
	})
	finished := make(chan error, 1)
	go func() { finished <- cleanUpdatedFiles(directory, "SnapBridge.exe") }()
	select {
	case err := <-finished:
		t.Fatalf("文件仍然占用时清理提前结束: %v", err)
	case <-time.After(500 * time.Millisecond):
	}
	if err := windows.CloseHandle(handle); err != nil {
		t.Fatal(err)
	}
	closed = true
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("释放文件后清理没有完成")
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("旧程序文件仍然存在: %v", err)
	}
}

func TestUpdatedFileCleanupPreservesOtherEntries(t *testing.T) {
	directory := cleanupTestDirectory(t)
	process := strconv.Itoa(os.Getpid())
	removed := []string{".SnapBridge.exe.old-" + process, ".PortableSnap.exe.old-" + process, "..mygo-files.old-" + process, ".icon.ico.old-" + process, ".icon.png.old-" + process}
	kept := []string{"SnapBridge.exe", "icon.ico", ".notes.old-" + process, ".SnapBridge.exe.old-0", ".SnapBridge.exe.old-invalid"}
	for _, name := range append(removed, kept...) {
		copyCleanupExecutable(t, filepath.Join(directory, name))
	}
	oldDirectory := filepath.Join(directory, ".icon-preview.png.old-"+process)
	if err := os.Mkdir(oldDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := cleanUpdatedFiles(directory, "PortableSnap.exe"); err != nil {
		t.Fatal(err)
	}
	for _, name := range removed {
		if _, err := os.Stat(filepath.Join(directory, name)); !os.IsNotExist(err) {
			t.Errorf("旧文件仍然存在 %s: %v", name, err)
		}
	}
	for _, name := range append(kept, filepath.Base(oldDirectory)) {
		if _, err := os.Stat(filepath.Join(directory, name)); err != nil {
			t.Errorf("需要保留的内容被删除 %s: %v", name, err)
		}
	}
}
