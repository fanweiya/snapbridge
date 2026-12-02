package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestNativeEditorSelectionFrames(t *testing.T) {
	e, tt := capturedEditor(t)
	dragEditor(tt, 80, 70, 680, 470)
	primary := e.config.Resolve(false, ui.Preferences{}).Primary
	frameColor := color.RGBA{R: primary.R, G: primary.G, B: primary.B, A: primary.A}
	t.Logf("选中边框颜色: #%02x%02x%02x", primary.R, primary.G, primary.B)
	assertFrame := func(label string, selected bool) {
		t.Helper()
		info, ok := tt.Access(label)
		if !ok {
			t.Fatalf("没有找到选项: %s", label)
		}
		r := info.Bounds
		picture := tt.Image()
		for _, point := range []image.Point{
			image.Pt(int(r.X+r.W/2), int(r.Y)), image.Pt(int(r.X+r.W/2), int(r.Y)+1),
			image.Pt(int(r.X), int(r.Y+r.H/2)), image.Pt(int(r.X)+1, int(r.Y+r.H/2)),
		} {
			pixel := picture.RGBAAt(point.X, point.Y)
			if (pixel == frameColor) != selected {
				t.Fatalf("%s 边框像素错误 (%d,%d): %v，选中=%v，主题色=%v", label, point.X, point.Y, pixel, selected, frameColor)
			}
		}
	}
	colors := []struct{ name, hex string }{{"红色", "#e53935"}, {"橙色", "#fb8c00"}, {"绿色", "#43a047"}, {"蓝色", "#1e88e5"}, {"白色", "#ffffff"}, {"黑色", "#212121"}}
	for _, chosen := range colors {
		clickEditor(t, tt, "标注颜色 "+chosen.name)
		tt.Move(30, 30)
		for _, entry := range colors {
			label := "标注颜色 " + entry.name
			assertFrame(label, entry.name == chosen.name)
			info, _ := tt.Access(label)
			r := info.Bounds
			want := ui.Hex(entry.hex)
			found := false
			picture := tt.Image()
			for y := int(r.Y + 3); y < int(r.Y+r.H-3); y++ {
				for x := int(r.X + 3); x < int(r.X+r.W-3); x++ {
					pixel := picture.RGBAAt(x, y)
					found = found || pixel.R == want.R && pixel.G == want.G && pixel.B == want.B
				}
			}
			if !found {
				t.Fatalf("%s 的色点没有保持原始颜色", label)
			}
			outline := ui.Hex("#94a3b8")
			if entry.name == "黑色" {
				outline = ui.Hex("#e2e8f0")
			}
			foundOutline := false
			for y := int(r.Y+r.H/2) - 7; y <= int(r.Y+r.H/2)+7; y++ {
				for x := int(r.X+r.W/2) - 7; x <= int(r.X+r.W/2)+7; x++ {
					pixel := picture.RGBAAt(x, y)
					foundOutline = foundOutline || pixel.R == outline.R && pixel.G == outline.G && pixel.B == outline.B
				}
			}
			if !foundOutline {
				t.Fatalf("%s 的色点轮廓没有显示，选中=%v", label, entry.name == chosen.name)
			}
		}
	}
	for _, chosen := range []string{"小号", "中号", "大号"} {
		clickEditor(t, tt, chosen+"笔画")
		tt.Move(30, 30)
		for _, label := range []string{"小号", "中号", "大号"} {
			assertFrame(label+"笔画", label == chosen)
		}
	}
}

func capturedEditor(t *testing.T) (*captureEditor, *ui.Tester) {
	t.Helper()
	capture, err := CaptureScreen()
	if err != nil {
		t.Fatal(err)
	}
	e := newCaptureEditor(capture, image.Rectangle{})
	b := capture.Image.Bounds()
	return e, ui.NewTester(e.view, b.Dx(), b.Dy())
}

func dragEditor(tt *ui.Tester, x1, y1, x2, y2 float32) {
	tt.Press(x1, y1)
	tt.Move(x2, y2)
	tt.Release(x2, y2)
}

func clickEditor(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestNativeEditorPreservesScreenshotPixels(t *testing.T) {
	e, tt := capturedEditor(t)
	dragEditor(tt, 80, 70, 580, 370)
	if e.cropRect() != image.Rect(80, 70, 580, 370) {
		t.Fatalf("选区错误: %v", e.cropRect())
	}
	data, err := e.encodePNG()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds() != image.Rect(0, 0, 500, 300) {
		t.Fatalf("导出尺寸错误: %v", decoded.Bounds())
	}
	for y := 0; y < 300; y++ {
		for x := 0; x < 500; x++ {
			actual := color.RGBAModel.Convert(decoded.At(x, y)).(color.RGBA)
			expected := e.capture.Image.RGBAAt(x+80, y+70)
			if actual != expected {
				t.Fatalf("截图像素改变 (%d,%d): %v != %v", x, y, actual, expected)
			}
		}
	}
}

func TestNativeEditorToolsAndHistory(t *testing.T) {
	e, tt := capturedEditor(t)
	dragEditor(tt, 80, 70, 680, 470)
	for _, tool := range []struct{ label, kind string }{{"矩形", "rect"}, {"箭头", "arrow"}, {"画笔", "pen"}, {"高亮", "highlight"}, {"马赛克", "mosaic"}} {
		count := len(e.shapes)
		clickEditor(t, tt, tool.label)
		dragEditor(tt, 140, 140, 260, 220)
		if len(e.shapes) != count+1 || e.shapes[count].Kind != tool.kind {
			t.Fatalf("%s没有创建: %+v", tool.label, e.shapes)
		}
	}
	clickEditor(t, tt, "序号")
	tt.ClickAt(340, 180)
	if len(e.shapes) != 6 || e.shapes[5].Number != 1 {
		t.Fatal("序号标注错误")
	}
	clickEditor(t, tt, "文字")
	tt.ClickAt(330, 260)
	if !e.textOpen {
		t.Fatal("文字输入没有打开")
	}
	if _, ok := tt.Access("标注文字"); !ok {
		t.Fatal("文字输入无障碍信息缺失")
	}
	tt.Type("原生截图")
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("中文标注")
	tt.Key(0, ui.KeyEnter)
	if e.textOpen || len(e.shapes) != 7 || e.shapes[6].Text != "原生截图\n中文标注" {
		t.Fatalf("文字提交错误: text=%q shapes=%+v", e.text, e.shapes)
	}
	data, err := e.encodePNG()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	for range 7 {
		tt.Key(ui.Ctrl, ui.KeyZ)
	}
	if len(e.shapes) != 0 {
		t.Fatal("撤销没有恢复初始标注状态")
	}
	for range 7 {
		tt.Key(ui.Ctrl, ui.KeyY)
	}
	if len(e.shapes) != 7 {
		t.Fatal("重做没有恢复全部标注")
	}
	clickEditor(t, tt, "选择")
	tt.ClickAt(340, 180)
	if e.selected < 0 {
		t.Fatal("没有选中序号")
	}
	if len(e.history) != 7 {
		t.Fatal("单击选择改变了撤销历史")
	}
	original := e.shapes[5].From
	tt.Advance(time.Second)
	dragEditor(tt, 340, 180, 360, 200)
	if e.shapes[5].From == original || len(e.history) != 8 {
		t.Fatalf("移动标注没有记录撤销历史: from=%v original=%v history=%d selected=%d", e.shapes[5].From, original, len(e.history), e.selected)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if e.shapes[5].From != original || len(e.history) != 7 {
		t.Fatal("撤销移动没有恢复标注位置")
	}
	tt.ClickAt(340, 180)
	clickEditor(t, tt, "矩形")
	if e.selected != -1 {
		t.Fatal("切换工具没有取消形状选择")
	}
}

func TestNativeEditorScaleAndInputComposition(t *testing.T) {
	e, tt := capturedEditor(t)
	tt.SetScale(1.5)
	dragEditor(tt, 80, 70, 680, 470)
	clickEditor(t, tt, "文字")
	tt.ClickAt(180, 160)
	tt.Compose("中文", 2)
	tt.Type("中文")
	tt.Compose("", 0)
	tt.Type("输入")
	tt.Key(0, ui.KeyEnter)
	if e.textOpen || len(e.shapes) != 1 || e.shapes[0].Text != "中文输入" {
		t.Fatalf("组合输入提交错误: %+v", e.shapes)
	}
	before := e.selection
	clickEditor(t, tt, "选择")
	sx, sy := e.scale()
	right, bottom := (before.X+before.W)/sx, (before.Y+before.H)/sy
	dragEditor(tt, right, bottom, right+30, bottom+20)
	if e.selection.W <= before.W || e.selection.H <= before.H {
		t.Fatal("选区调整没有生效")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	if e.cropRect() != e.capture.Image.Bounds() {
		t.Fatal("全选没有覆盖原始截图")
	}
}

func TestNativeEditorDIPCoordinates(t *testing.T) {
	for _, scale := range []float32{1.25, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			e, tt := capturedEditor(t)
			b := e.capture.Image.Bounds()
			tt.SetSize(int(float32(b.Dx())/scale), int(float32(b.Dy())/scale))
			tt.SetScale(scale)
			dragEditor(tt, 40, 40, 240, 220)
			sx, sy := e.scale()
			expected := image.Rect(int(math.Round(float64(40*sx))), int(math.Round(float64(40*sy))), int(math.Round(float64(240*sx))), int(math.Round(float64(220*sy))))
			if e.cropRect() != expected {
				t.Fatalf("DIP选区转换错误: %v != %v", e.cropRect(), expected)
			}
			before := e.selection
			tt.Press(45, 45)
			tt.Move(55, 55)
			tt.CancelPress()
			if e.selection != before {
				t.Fatal("取消移动没有恢复选区")
			}
		})
	}
}
