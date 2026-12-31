package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
)

func imageEditor(t testing.TB) *captureEditor {
	t.Helper()
	file, err := os.Open("resources/icon.png")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	}()
	decoded, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	bitmap := image.NewRGBA(decoded.Bounds())
	draw.Draw(bitmap, bitmap.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
	return newCaptureEditor(&ScreenCapture{Image: bitmap}, bitmap.Bounds())
}

func drawTestAnnotation(e *captureEditor, tool string) {
	bounds := e.capture.Image.Bounds()
	w, h := float32(bounds.Dx()), float32(bounds.Dy())
	e.setTool(tool)
	e.pointerDown(shotPoint{w * .2, h * .2})
	e.pointerMove(shotPoint{w * .4, h * .4}, false)
	e.pointerUp(false)
}

func TestCancelReselectionPreservesRedaction(t *testing.T) {
	e := imageEditor(t)
	w, h := float32(e.capture.Image.Bounds().Dx()), float32(e.capture.Image.Bounds().Dy())
	e.selection.W, e.selection.H = w*.6, h*.6
	drawTestAnnotation(e, "mosaic")
	selection, shapes, history := e.selection, e.snapshot(), len(e.history)
	before, err := e.encodePNG()
	if err != nil {
		t.Fatal(err)
	}
	e.setTool("select")
	e.pointerDown(shotPoint{w * .75, h * .75})
	e.pointerMove(shotPoint{w * .9, h * .9}, false)
	e.pointerUp(true)
	if e.selection != selection || !reflect.DeepEqual(e.snapshot(), shapes) || len(e.history) != history {
		t.Fatalf("取消重新选区后原有选区、遮挡标注或历史改变: selection=%v shapes=%d history=%d", e.selection, len(e.shapes), len(e.history))
	}
	after, err := e.encodePNG()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("取消重新选区后导出内容发生改变")
	}
}

func TestSmallReselectionPreservesHistoryAndRedo(t *testing.T) {
	e := imageEditor(t)
	w, h := float32(e.capture.Image.Bounds().Dx()), float32(e.capture.Image.Bounds().Dy())
	e.selection.W, e.selection.H = w*.6, h*.6
	drawTestAnnotation(e, "mosaic")
	drawTestAnnotation(e, "arrow")
	e.undo()
	before, selection := e.snapshot(), e.selection
	e.setTool("select")
	e.pointerDown(shotPoint{w * .75, h * .75})
	e.pointerMove(shotPoint{w*.75 + 1, h*.75 + 1}, false)
	e.pointerUp(false)
	if e.selection != selection || !reflect.DeepEqual(e.snapshot(), before) || len(e.future) != 1 {
		t.Fatal("过小的重新选区改变了原标注或重做记录")
	}
	e.redo()
	if len(e.shapes) != 2 {
		t.Fatal("重新选区后无法重做标注")
	}
}

func TestPenMoveKeepsHistoryPointsIndependent(t *testing.T) {
	e := imageEditor(t)
	drawTestAnnotation(e, "pen")
	original := append([]shotPoint(nil), e.shapes[0].Points...)
	before := e.snapshot()
	e.setTool("select")
	first := original[0]
	e.pointerDown(first)
	e.pointerMove(shotPoint{first.X + 20, first.Y + 20}, false)
	e.pointerUp(false)
	if !reflect.DeepEqual(before.Shapes[0].Points, original) {
		t.Fatal("移动画笔修改了历史状态的坐标")
	}
	moved := append([]shotPoint(nil), e.shapes[0].Points...)
	e.undo()
	if !reflect.DeepEqual(e.shapes[0].Points, original) {
		t.Fatal("撤销后画笔坐标没有恢复")
	}
	e.redo()
	if !reflect.DeepEqual(e.shapes[0].Points, moved) {
		t.Fatal("重做后画笔坐标没有恢复")
	}
}

func TestUndoDuringDragEndsGesture(t *testing.T) {
	e := imageEditor(t)
	drawTestAnnotation(e, "rect")
	e.setTool("select")
	point := e.shapes[0].From
	e.pointerDown(point)
	if e.drag != "shape" {
		t.Fatal("没有开始移动标注")
	}
	e.pointerMove(shotPoint{point.X + 10, point.Y + 10}, false)
	e.undo()
	e.pointerMove(shotPoint{point.X + 30, point.Y + 30}, false)
	e.pointerUp(false)
	if e.drag != "" || len(e.shapes) != 0 {
		t.Fatal("撤销后手势或标注状态不正确")
	}
	e.redo()
	if len(e.shapes) != 1 || e.shapes[0].From != point {
		t.Fatal("拖动期间撤销后无法恢复原标注")
	}
}

func TestDeleteDuringDragEndsGesture(t *testing.T) {
	e := imageEditor(t)
	drawTestAnnotation(e, "rect")
	original := e.shapes[0].From
	e.setTool("step")
	e.pointerDown(shotPoint{700, 700})
	e.setTool("select")
	e.pointerDown(shotPoint{300, 300})
	if e.drag != "shape" || e.selected != 0 {
		t.Fatal("没有选中矩形标注")
	}
	e.pointerMove(shotPoint{310, 310}, false)
	e.removeSelected()
	e.pointerMove(shotPoint{330, 330}, false)
	e.pointerUp(false)
	if e.drag != "" || len(e.shapes) != 1 || e.shapes[0].Kind != "step" {
		t.Fatal("拖动期间删除影响了其他标注或手势状态")
	}
	e.undo()
	if len(e.shapes) != 2 || e.shapes[0].From != original {
		t.Fatal("撤销删除后原始标注没有恢复")
	}
}

func TestImagePNGExportKeepsCropPixels(t *testing.T) {
	e := imageEditor(t)
	e.selection = ui.Rect{X: 40, Y: 30, W: 500, H: 400}
	data, err := e.encodePNG()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds() != image.Rect(0, 0, 500, 400) {
		t.Fatalf("导出选区尺寸错误: %v", decoded.Bounds())
	}
	checked := 0
	for y := 0; y < 400; y++ {
		for x := 0; x < 500; x++ {
			expected := e.capture.Image.RGBAAt(x+40, y+30)
			if expected.A != 255 {
				continue
			}
			r, g, b, a := decoded.At(x, y).RGBA()
			if r != uint32(expected.R)*257 || g != uint32(expected.G)*257 || b != uint32(expected.B)*257 || a != 65535 {
				t.Fatalf("原始不透明像素改变: (%d,%d)", x, y)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("实际图片中没有可核验的不透明像素")
	}
}

func TestImagePNGExportRejectsInvalidSelection(t *testing.T) {
	e := imageEditor(t)
	for _, selection := range []ui.Rect{{X: float32(math.NaN()), W: 20, H: 20}, {W: -1, H: 20}, {X: 20000, Y: 20000, W: 20, H: 20}} {
		e.selection = selection
		if _, err := e.encodePNG(); err == nil {
			t.Fatalf("无效选区没有报错: %v", selection)
		}
	}
}

func TestInvalidCopyModeFailsBeforePathAccess(t *testing.T) {
	if err := copyShot("\x00", nil, "invalid"); err == nil || !strings.Contains(err.Error(), "未知的复制方式") {
		t.Fatalf("复制模式没有在访问路径前验证: %v", err)
	}
}

func TestEditorRejectsInvalidArguments(t *testing.T) {
	if scenario := os.Getenv("SNAPBRIDGE_TEST_ARGUMENT"); scenario != "" {
		e := imageEditor(t)
		switch scenario {
		case "preset":
			bounds := e.capture.Image.Bounds()
			newCaptureEditor(e.capture, image.Rect(0, 0, bounds.Dx()+1, bounds.Dy()))
		case "origin":
			bounds := e.capture.Image.Bounds()
			cropped := e.capture.Image.SubImage(image.Rect(1, 1, bounds.Dx(), bounds.Dy())).(*image.RGBA)
			newCaptureEditor(&ScreenCapture{Image: cropped}, image.Rectangle{})
		case "tool":
			e.setTool("unsupported")
		case "mode":
			openCapture("unsupported")
		}
		t.Fatal("错误参数没有在入口终止")
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for scenario, message := range map[string]string{"preset": "预设选区超出截图", "origin": "截图像素起点必须为零", "tool": "未知标注工具", "mode": "未知截图模式"} {
		t.Run(scenario, func(t *testing.T) {
			command := exec.Command(executable, "-test.run=^TestEditorRejectsInvalidArguments$", "-test.count=1")
			command.Env = append(os.Environ(), "SNAPBRIDGE_TEST_ARGUMENT="+scenario)
			output, err := command.CombinedOutput()
			if _, ok := err.(*exec.ExitError); !ok || !bytes.Contains(output, []byte("panic: "+message)) {
				t.Fatalf("错误参数未产生明确的入口错误: %s %v %s", scenario, err, output)
			}
		})
	}
}

func TestConcurrentShotWrites(t *testing.T) {
	e := imageEditor(t)
	data, err := e.encodePNG()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(".verification", "engineering-review", "concurrent-write")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	directory, err := os.MkdirTemp(root, "run-")
	if err != nil {
		t.Fatal(err)
	}
	original := saveDir
	saveDir = directory
	t.Cleanup(func() { saveDir = original })
	var workers sync.WaitGroup
	paths := make(chan string, 16)
	errors := make(chan error, 16)
	for range 16 {
		workers.Go(func() {
			path, err := writeShot(data)
			if err != nil {
				errors <- err
				return
			}
			paths <- path
		})
	}
	workers.Wait()
	close(paths)
	close(errors)
	for err := range errors {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for path := range paths {
		if seen[path] {
			t.Fatalf("并发保存复用了文件名: %s", path)
		}
		seen[path] = true
		stored, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(stored, data) {
			t.Fatalf("并发保存内容不同: %s %v", path, err)
		}
	}
	if len(seen) != 16 {
		t.Fatalf("并发保存数量不同: %d", len(seen))
	}
}

var benchmarkPNG []byte
var benchmarkSnapshot annotationState

func BenchmarkImagePNGExport(b *testing.B) {
	e := imageEditor(b)
	bounds := e.capture.Image.Bounds()
	b.SetBytes(int64(bounds.Dx() * bounds.Dy() * 4))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		var err error
		benchmarkPNG, err = e.encodePNG()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkImageContourSnapshot(b *testing.B) {
	e := imageEditor(b)
	bounds := e.capture.Image.Bounds()
	e.setTool("pen")
	started := false
	for y := 8; y < bounds.Dy()-8; y++ {
		for x := 8; x < bounds.Dx()-8; x++ {
			if e.capture.Image.RGBAAt(x, y).A == 0 {
				continue
			}
			point := shotPoint{float32(x), float32(y)}
			if !started {
				e.pointerDown(point)
				started = true
			} else {
				e.pointerMove(point, false)
			}
			break
		}
	}
	e.pointerUp(false)
	if len(e.shapes) != 1 || e.shapes[0].Kind != "pen" {
		b.Fatal("实际图像轮廓没有生成画笔标注")
	}
	b.ReportAllocs()
	b.ResetTimer()
	b.ReportMetric(float64(len(e.shapes[0].Points)), "points")
	for range b.N {
		benchmarkSnapshot = e.snapshot()
	}
}

// 导出判据比解码像素不比压缩字节：马赛克必须真的改变遮挡区，
// 区外保持底图，取消重选前后像素相同，撤销/重做/确认重选分别成立。
func TestExportPixelsMosaicCancelUndoRedoReselect(t *testing.T) {
	base := image.NewRGBA(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			if (x/10+y/10)%2 == 0 {
				base.Set(x, y, color.RGBA{255, 255, 255, 255})
			} else {
				base.Set(x, y, color.RGBA{0, 0, 0, 255})
			}
		}
	}
	e := newCaptureEditor(&ScreenCapture{Image: base}, image.Rect(0, 0, 120, 120))
	e.setTool("mosaic")
	e.pointerDown(shotPoint{40, 40})
	e.pointerMove(shotPoint{80, 80}, false)
	e.pointerUp(false)
	decode := func() image.Image {
		data, err := e.encodePNG()
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	before := decode()
	if b := before.Bounds(); b.Dx() != 120 || b.Dy() != 120 {
		t.Fatalf("导出尺寸应为 120x120，得到 %v", b)
	}
	changed, outside := 0, 0
	for y := 0; y < 120; y++ {
		for x := 0; x < 120; x++ {
			got := before.At(x, y)
			want := base.At(x, y)
			gr, gg, gb, _ := got.RGBA()
			wr, wg, wb, _ := want.RGBA()
			same := gr == wr && gg == wg && gb == wb
			if x >= 44 && x < 76 && y >= 44 && y < 76 && !same {
				changed++
			}
			if (x < 36 || x >= 84 || y < 36 || y >= 84) && !same {
				outside++
			}
		}
	}
	if changed == 0 {
		t.Fatal("马赛克遮挡区像素未改变，导出漏画遮挡")
	}
	if outside != 0 {
		t.Fatalf("遮挡区外 %d 个像素被改变", outside)
	}
	e.setTool("select")
	e.pointerDown(shotPoint{150, 150})
	e.pointerMove(shotPoint{180, 180}, false)
	e.pointerUp(true) // 取消这次拖动
	after := decode()
	for y := 0; y < 120; y++ {
		for x := 0; x < 120; x++ {
			ar, ag, ab, _ := after.At(x, y).RGBA()
			br, bg, bb, _ := before.At(x, y).RGBA()
			if ar != br || ag != bg || ab != bb {
				t.Fatalf("取消重选后像素 (%d,%d) 改变", x, y)
			}
		}
	}
	e.undo()
	undone := decode()
	ur, _, _, _ := undone.At(60, 60).RGBA()
	wr, _, _, _ := base.At(60, 60).RGBA()
	if ur != wr {
		t.Fatal("撤销后遮挡区应回到底图")
	}
	e.redo()
	redone := decode()
	rr, _, _, _ := redone.At(60, 60).RGBA()
	br2, _, _, _ := before.At(60, 60).RGBA()
	if rr != br2 {
		t.Fatal("重做后遮挡区应恢复")
	}
	e.setTool("select")
	e.pointerDown(shotPoint{150, 150})
	e.pointerMove(shotPoint{180, 180}, false)
	e.pointerUp(false) // 确认重选
	reselected := decode()
	if b := reselected.Bounds(); b.Dx() != 30 || b.Dy() != 30 {
		t.Fatalf("确认重选后导出应为 30x30，得到 %v", b)
	}
}

func TestToolbarYFlip(t *testing.T) {
	// 普通选区：默认下沿，换边到上沿。
	if y := toolbarY(200, 100, 800, 136, false); y != 312 {
		t.Fatalf("默认应在选区下方，得到 %v", y)
	}
	if y := toolbarY(200, 100, 800, 136, true); y != 52 {
		t.Fatalf("换边应在选区上方，得到 %v", y)
	}
	// 全屏选区：默认贴底，换边贴顶。
	if y := toolbarY(0, 800, 800, 136, false); y != 800-136-36 {
		t.Fatalf("全屏默认应贴底，得到 %v", y)
	}
	if y := toolbarY(0, 800, 800, 136, true); y != 12 {
		t.Fatalf("全屏换边应贴顶，得到 %v", y)
	}
}
