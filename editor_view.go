package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

var shotTools = []struct {
	id, label string
	key       ui.Key
}{
	{"select", "选择", ui.KeyV}, {"rect", "矩形", ui.KeyR}, {"arrow", "箭头", ui.KeyA}, {"pen", "画笔", ui.KeyF},
	{"text", "文字", ui.KeyT}, {"step", "序号", ui.KeyI}, {"highlight", "高亮", ui.KeyH}, {"mosaic", "马赛克", ui.KeyB},
}

func (e *captureEditor) view(c *ui.Context) {
	theme := nui.App(c, e.config)
	e.viewWidth, e.viewHeight = c.Size()
	if e.viewWidth <= 0 || e.viewHeight <= 0 {
		return
	}
	if !e.textOpen {
		c.OnWindowShortcut(0, ui.KeyEscape, e.cancel)
		c.OnWindowShortcut(0, ui.KeyEnter, func() { e.finish("") })
		c.OnWindowShortcut(ui.Ctrl, ui.KeyC, func() { e.finish("") })
		c.OnWindowShortcut(ui.Ctrl|ui.Shift, ui.KeyC, func() { e.finish("path") })
		c.OnWindowShortcut(ui.Ctrl, ui.KeyS, func() { e.finish("") })
		c.OnWindowShortcut(ui.Ctrl, ui.KeyZ, e.undo)
		c.OnWindowShortcut(ui.Ctrl, ui.KeyY, e.redo)
		c.OnWindowShortcut(ui.Ctrl, ui.KeyA, func() { b := e.capture.Image.Bounds(); e.selection = ui.Rect{W: float32(b.Dx()), H: float32(b.Dy())} })
		c.OnWindowShortcut(0, ui.KeyDelete, e.removeSelected)
		c.OnWindowShortcut(0, ui.KeyBackspace, e.removeSelected)
		for _, tool := range shotTools {
			c.OnWindowShortcut(0, tool.key, func() { e.setTool(tool.id) })
		}
	}
	ui.Box(c.Key("capture-root")).Fill().Children(func() {
		ui.Box(c.Key("capture-canvas")).Fill().Focusable().Label("截图画布").Draw(e.paint).HandleInput(e.input)
		if e.selection.W > 0 && e.selection.H > 0 && e.drag != "select" && e.drag != "handle" {
			e.toolbar(c, theme)
		}
		if e.textOpen {
			e.textField(c, theme)
		}
		ui.Row(c.Key("capture-help")).Absolute().Left(12).Bottom(12).Padding(7, 12).Radius(6).Background(ui.RGBA(15, 23, 42, 0.94)).PassThrough().Children(func() {
			ui.Text(c, "拖拽框选 · Enter 复制 · Ctrl+S 保存 · Esc 取消").FontSize(12).TextColor(ui.Hex("#e2e8f0"))
		})
	})
}

func (e *captureEditor) input(event ui.InputEvent) bool {
	sx, sy := e.scale()
	p := shotPoint{max(0, min(event.X*sx, float32(e.capture.Image.Bounds().Dx()))), max(0, min(event.Y*sy, float32(e.capture.Image.Bounds().Dy())))}
	switch event.Kind {
	case ui.InputPointerDown:
		if event.Button != 0 {
			return false
		}
		if event.Clicks >= 2 && e.tool == "select" && e.selection.W > 0 {
			e.finish("")
			return true
		}
		e.pointerDown(p)
		return true
	case ui.InputPointerMove:
		e.pointerMove(p, event.Mods&ui.Shift != 0)
		return true
	case ui.InputPointerUp:
		if event.Button != 0 {
			return false
		}
		e.pointerUp(event.Canceled)
		return true
	}
	return false
}

func (e *captureEditor) toolbar(c *ui.Context, t nui.Theme) {
	sx, sy := e.scale()
	width, height := min(float32(590), e.viewWidth-24), float32(136)
	x := max(12, min(e.selection.X/sx, e.viewWidth-width-12))
	y := toolbarY(e.selection.Y/sy, e.selection.H/sy, e.viewHeight, height, e.toolbarFlipped)
	ui.Column(c.Key("annotation-toolbar")).Absolute().Left(x).Top(y).Width(width).Padding(10).Gap(6).Radius(9).Background(t.Background).Border(1, t.Border).ZIndex(10).Label("标注工具").Children(func() {
		ui.Row(c.Key("tools")).Gap(3).Children(func() {
			for _, tool := range shotTools {
				nui.Button(c.Key("tool-"+tool.id), t, tool.label, nui.ButtonOptions{Size: nui.SM, Variant: nui.Ghost, Active: e.tool == tool.id, ActiveVariant: nui.Solid, AccessibleLabel: tool.label}).OnClick(func() { e.setTool(tool.id) })
			}
		})
		ui.Row(c.Key("appearance")).Gap(4).AlignItems(ui.Center).Children(func() {
			for _, entry := range []struct{ name, hex string }{{"红色", "#e53935"}, {"橙色", "#fb8c00"}, {"绿色", "#43a047"}, {"蓝色", "#1e88e5"}, {"白色", "#ffffff"}, {"黑色", "#212121"}} {
				color := ui.Hex(entry.hex)
				selected := e.color == color
				nui.Button(c.Key("color-"+entry.name), t, "", nui.ButtonOptions{
					Size: nui.SM, Variant: nui.Ghost, Active: selected, ActiveVariant: nui.Outline, AccessibleLabel: "标注颜色 " + entry.name,
					Style: func(root, label, leading, trailing ui.Element) {
						selectionFrame(root, t, selected)
					},
				}).Size(30, 32).Padding(0).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					outline := ui.Hex("#94a3b8")
					if entry.name == "黑色" {
						outline = ui.Hex("#e2e8f0")
					}
					ui.Box(c).Size(14, 14).Radius(7).Background(color).Border(2, outline)
				}).OnClick(func() { e.color = color })
			}
			for _, entry := range []struct {
				label string
				value float32
			}{{"小号", 2}, {"中号", 4}, {"大号", 8}} {
				selected := e.weight == entry.value
				nui.Button(c.Key("weight-"+entry.label), t, entry.label, nui.ButtonOptions{
					Size: nui.SM, Variant: nui.Ghost, Active: selected, ActiveVariant: nui.Outline, AccessibleLabel: entry.label + "笔画",
					Style: func(root, label, leading, trailing ui.Element) { selectionFrame(root, t, selected) },
				}).OnClick(func() { e.weight = entry.value })
			}
			nui.Button(c.Key("clipboard-mode"), t, "模式："+clipModeLabel(currentClipMode()), nui.ButtonOptions{Size: nui.SM, Variant: nui.Outline, AccessibleLabel: "切换剪贴板模式"}).OnClick(func() {
				switch currentClipMode() {
				case "both":
					setClipMode("image")
				case "image":
					setClipMode("path")
				case "path":
					setClipMode("both")
				}
			})
		})
		ui.Row(c.Key("actions")).Gap(5).AlignItems(ui.Center).Children(func() {
			nui.Button(c.Key("undo"), t, "撤销", nui.ButtonOptions{Size: nui.SM, Variant: nui.Ghost, Disabled: len(e.history) == 0}).OnClick(e.undo)
			nui.Button(c.Key("redo"), t, "重做", nui.ButtonOptions{Size: nui.SM, Variant: nui.Ghost, Disabled: len(e.future) == 0}).OnClick(e.redo)
			nui.Button(c.Key("save"), t, "保存", nui.ButtonOptions{Size: nui.SM, Variant: nui.Outline}).OnClick(func() { e.finish("") })
			nui.Button(c.Key("copy-path"), t, "复制路径", nui.ButtonOptions{Size: nui.SM, Variant: nui.Outline}).OnClick(func() { e.finish("path") })
			nui.Button(c.Key("copy"), t, "复制完成", nui.ButtonOptions{Size: nui.SM, Variant: nui.Solid}).OnClick(func() { e.finish("") })
			nui.Button(c.Key("cancel"), t, "取消", nui.ButtonOptions{Size: nui.SM, Variant: nui.Ghost}).OnClick(e.cancel)
			nui.Button(c.Key("toolbar-flip"), t, "换边", nui.ButtonOptions{Size: nui.SM, Variant: nui.Ghost, AccessibleLabel: "工具栏换到选区另一侧"}).OnClick(func() { e.toolbarFlipped = !e.toolbarFlipped })
			r := e.cropRect()
			ui.Textf(c, "%d × %d", r.Dx(), r.Dy()).FontSize(12).TextColor(t.Muted)
		})
	})
}

// toolbarY 决定工具栏纵坐标：默认贴选区下沿，放不下翻到上沿；
// flipped 时上下互换，全屏选区则在视口上下沿之间切换。
func toolbarY(selY, selH, viewH, height float32, flipped bool) float32 {
	below := selY + selH + 12
	above := selY - height - 12
	y := below
	if flipped {
		y = above
	}
	if y+height > viewH-36 || y < 12 {
		other := above
		if flipped {
			other = below
		}
		if other >= 12 && other+height <= viewH-36 {
			y = other
		} else if flipped {
			y = 12
		} else {
			y = viewH - height - 36
		}
	}
	return max(12, min(y, viewH-height-36))
}

func selectionFrame(button ui.Element, theme nui.Theme, selected bool) {
	if selected {
		button.Border(2, theme.Primary).Background(theme.Primary.Alpha(.12))
	} else {
		button.Border(2, ui.Transparent)
	}
}

func clipModeLabel(mode string) string {
	switch mode {
	case "both":
		return "图片与路径"
	case "image":
		return "图片"
	case "path":
		return "路径"
	}
	panic("未知的复制方式: " + mode)
}

func (e *captureEditor) textField(c *ui.Context, t nui.Theme) {
	sx, sy := e.scale()
	x := max(8, min(e.textAt.X/sx, e.viewWidth-300))
	y := max(8, min(e.textAt.Y/sy, e.viewHeight-160))
	nui.Textarea(c.Key("annotation-text"), t, &e.text, nui.TextareaOptions{
		InputOptions: nui.InputOptions{Label: "标注文字", Placeholder: "输入文字，Enter 确认，Shift+Enter 换行", Style: func(root, editor, leading, trailing ui.Element) {
			if e.focusText {
				editor.AutoFocus()
				e.focusText = false
			}
			editor.OnTextKey(func(key ui.TextKey) bool {
				if key.Key == ui.KeyEscape {
					e.textOpen = false
					e.text = ""
					key.SetText("")
					return true
				}
				if key.Key == ui.KeyEnter && key.Mods&ui.Shift == 0 {
					e.text = key.Text()
					e.commitText()
					key.SetText("")
					return true
				}
				return false
			})
		}}, Rows: 2, MaxRows: 5, AutoResize: true,
	}).Absolute().Left(x).Top(y).Width(292).ZIndex(20)
}

func (e *captureEditor) paint(p *ui.Painter, r ui.Rect) {
	sx, sy := e.scale()
	p.Transform(ui.Scaling(1/sx, 1/sy), 0, 0, func() {
		p.Image(e.bitmap, ui.Rect{W: float32(e.capture.Image.Bounds().Dx()), H: float32(e.capture.Image.Bounds().Dy())}, ui.FillBox)
		p.Fill(ui.Rect{W: float32(e.capture.Image.Bounds().Dx()), H: float32(e.capture.Image.Bounds().Dy())}, ui.RGBA(0, 0, 0, 0.5), 0)
		if e.selection.W > 0 && e.selection.H > 0 {
			p.ImageRegion(e.bitmap, e.selection, e.selection, ui.ImageOptions{})
			p.Clip(e.selection, 0, func() {
				e.paintAnnotations(p)
				if e.draft != nil {
					paintAnnotation(p, *e.draft)
				}
			})
			p.Stroke(e.selection, ui.Hex("#3b82f6"), 0, sx)
		}
	})
	if e.selection.W > 0 && e.selection.H > 0 {
		for _, h := range selectionHandles(e.selection) {
			p.Fill(ui.Rect{X: h.point.X/sx - 3, Y: h.point.Y/sy - 3, W: 6, H: 6}, ui.Hex("#ffffff"), 1)
		}
		if e.selected >= 0 && e.selected < len(e.shapes) {
			b := e.shapes[e.selected].bounds()
			b.X /= sx
			b.Y /= sy
			b.W /= sx
			b.H /= sy
			p.Stroke(b, ui.Hex("#60a5fa"), 0, 1)
		}
	} else if e.drag == "" {
		e.paintMagnifier(p)
	}
}

func (e *captureEditor) paintMagnifier(p *ui.Painter) {
	sx, sy := e.scale()
	x := max(8, min(e.pointer.X/sx+22, e.viewWidth-116))
	y := max(8, min(e.pointer.Y/sy+22, e.viewHeight-140))
	p.Fill(ui.Rect{X: x - 4, Y: y - 4, W: 104, H: 124}, ui.Hex("#0f172a"), 5)
	size := float32(16)
	src := ui.Rect{X: max(0, min(e.pointer.X-size/2, float32(e.capture.Image.Bounds().Dx())-size)), Y: max(0, min(e.pointer.Y-size/2, float32(e.capture.Image.Bounds().Dy())-size)), W: size, H: size}
	p.ImageRegion(e.bitmap, src, ui.Rect{X: x, Y: y, W: 96, H: 96}, ui.ImageOptions{})
	p.Line(x+48, y, x+48, y+96, 1, ui.Hex("#3b82f6"))
	p.Line(x, y+48, x+96, y+48, 1, ui.Hex("#3b82f6"))
	p.Text(x, y+101, fmt.Sprintf("%d, %d", int(e.pointer.X)+e.capture.X, int(e.pointer.Y)+e.capture.Y), 11, ui.Hex("#ffffff"))
}

func (e *captureEditor) paintAnnotations(p *ui.Painter) {
	for _, shape := range e.shapes {
		paintAnnotation(p, shape)
	}
}

func paintAnnotation(p *ui.Painter, s annotation) {
	switch s.Kind {
	case "rect":
		p.Stroke(s.Box, s.Color, 0, s.Weight)
	case "highlight":
		color := s.Color
		color.A = 97
		p.Fill(s.Box, color, 0)
	case "mosaic":
		if s.Mosaic != nil {
			p.Image(s.Mosaic, s.Box, ui.FillBox)
		}
	case "pen":
		if len(s.Points) < 2 {
			return
		}
		path := (&ui.Path{}).MoveTo(s.Points[0].X, s.Points[0].Y)
		for _, point := range s.Points[1:] {
			path.LineTo(point.X, point.Y)
		}
		p.StrokePath(path, s.Weight, s.Color)
	case "arrow":
		dx, dy := s.To.X-s.From.X, s.To.Y-s.From.Y
		if dx == 0 && dy == 0 {
			return
		}
		angle := math.Atan2(float64(dy), float64(dx))
		head := max(s.Weight*3.2, 12)
		point := func(offset float64) shotPoint {
			return shotPoint{s.To.X - float32(math.Cos(angle+offset))*head, s.To.Y - float32(math.Sin(angle+offset))*head}
		}
		left, right := point(-0.42), point(0.42)
		p.StrokePath((&ui.Path{}).MoveTo(s.From.X, s.From.Y).LineTo(s.To.X-float32(math.Cos(angle))*head*0.72, s.To.Y-float32(math.Sin(angle))*head*0.72), s.Weight, s.Color)
		p.FillPath((&ui.Path{}).MoveTo(s.To.X, s.To.Y).LineTo(left.X, left.Y).LineTo(right.X, right.Y).Close(), s.Color)
	case "text":
		for i, line := range strings.Split(s.Text, "\n") {
			p.RichText(s.From.X, s.From.Y+float32(i)*s.Size*1.35, 0, ui.Span{Text: line, Font: "Microsoft YaHei UI", Size: s.Size, Weight: 600, Color: s.Color})
		}
	case "step":
		p.FillPath((&ui.Path{}).Circle(s.From.X, s.From.Y, s.Size), s.Color)
		span := ui.Span{Text: fmt.Sprint(s.Number), Size: s.Size * 1.2, Weight: 700, Color: ui.Hex("#ffffff")}
		w, h := p.MeasureText(0, span)
		p.RichText(s.From.X-w/2, s.From.Y-h/2, 0, span)
	default:
		panic("未知标注类型: " + s.Kind)
	}
}
