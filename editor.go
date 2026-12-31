package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
	xdraw "golang.org/x/image/draw"
)

type shotPoint struct{ X, Y float32 }

type annotation struct {
	Kind     string
	Box      ui.Rect
	From, To shotPoint
	// 已提交的画笔点保持只读，移动标注时创建独立切片。
	Points       []shotPoint
	Text         string
	Color        ui.Color
	Weight, Size float32
	Number       int
	Mosaic       *ui.Bitmap
}

type annotationState struct {
	Shapes []annotation
	Number int
}

type captureEditor struct {
	capture               *ScreenCapture
	bitmap                *ui.Bitmap
	window                *mygo.Window
	config                nui.AppConfig
	selection             ui.Rect
	shapes                []annotation
	history, future       []annotationState
	tool                  string
	color                 ui.Color
	weight                float32
	number                int
	selected              int
	drag                  string
	handle                string
	origin, pointer       shotPoint
	originalBox           ui.Rect
	originalShape         annotation
	originalSelected      int
	before                annotationState
	draft                 *annotation
	text                  string
	textAt                shotPoint
	textOpen, focusText   bool
	viewWidth, viewHeight float32
	toolbarFlipped        bool // 工具栏换到选区另一侧，避开要标注的位置
}

func newCaptureEditor(capture *ScreenCapture, preset image.Rectangle) *captureEditor {
	if capture == nil || capture.Image == nil || capture.Image.Bounds().Empty() {
		panic("截图图像为空")
	}
	bounds := capture.Image.Bounds()
	if bounds.Min != (image.Point{}) {
		panic(fmt.Sprintf("截图像素起点必须为零: bounds=%v", bounds))
	}
	if preset != (image.Rectangle{}) && (preset.Empty() || !preset.In(bounds)) {
		panic(fmt.Sprintf("预设选区超出截图: preset=%v bounds=%v", preset, bounds))
	}
	config := nui.DefaultApp()
	config.Mode = nui.DarkMode
	config.DisableAnimations = true
	return &captureEditor{
		capture: capture, bitmap: ui.NewBitmap(capture.Image).Pixelated(), config: config,
		selection: ui.Rect{X: float32(preset.Min.X), Y: float32(preset.Min.Y), W: float32(preset.Dx()), H: float32(preset.Dy())},
		tool:      "select", color: ui.Hex("#e53935"), weight: 4, selected: -1,
		viewWidth: float32(capture.Image.Bounds().Dx()), viewHeight: float32(capture.Image.Bounds().Dy()),
	}
}

func (e *captureEditor) scale() (float32, float32) {
	return float32(e.capture.Image.Bounds().Dx()) / e.viewWidth, float32(e.capture.Image.Bounds().Dy()) / e.viewHeight
}

func rectBetween(a, b shotPoint) ui.Rect {
	return ui.Rect{X: min(a.X, b.X), Y: min(a.Y, b.Y), W: abs(a.X - b.X), H: abs(a.Y - b.Y)}
}

func abs(value float32) float32 { return float32(math.Abs(float64(value))) }

func inside(r ui.Rect, p shotPoint) bool {
	return p.X >= r.X && p.Y >= r.Y && p.X <= r.X+r.W && p.Y <= r.Y+r.H
}

func (e *captureEditor) clamp(r ui.Rect) ui.Rect {
	w, h := float32(e.capture.Image.Bounds().Dx()), float32(e.capture.Image.Bounds().Dy())
	r.X, r.Y = max(0, min(r.X, w-1)), max(0, min(r.Y, h-1))
	r.W, r.H = max(1, min(r.W, w-r.X)), max(1, min(r.H, h-r.Y))
	return r
}

func (e *captureEditor) cropRect() image.Rectangle {
	r := e.selection
	if r.W <= 0 || r.H <= 0 {
		return e.capture.Image.Bounds()
	}
	return image.Rect(int(math.Round(float64(r.X))), int(math.Round(float64(r.Y))), int(math.Round(float64(r.X+r.W))), int(math.Round(float64(r.Y+r.H)))).Intersect(e.capture.Image.Bounds())
}

func (e *captureEditor) snapshot() annotationState {
	return annotationState{Shapes: append([]annotation(nil), e.shapes...), Number: e.number}
}

func (e *captureEditor) restore(state annotationState) {
	e.shapes, e.number = append([]annotation(nil), state.Shapes...), state.Number
	e.selected = -1
}

func (e *captureEditor) record(state annotationState) {
	e.history = append(e.history, state)
	e.future = nil
}

func (e *captureEditor) undo() {
	if e.drag != "" {
		e.pointerUp(true)
	}
	if len(e.history) == 0 {
		return
	}
	e.future = append(e.future, e.snapshot())
	e.restore(e.history[len(e.history)-1])
	e.history = e.history[:len(e.history)-1]
}

func (e *captureEditor) setTool(tool string) {
	valid := false
	for _, candidate := range shotTools {
		valid = valid || candidate.id == tool
	}
	if !valid {
		panic("未知标注工具: " + tool)
	}
	if e.drag != "" {
		e.pointerUp(true)
	}
	e.commitText()
	e.tool = tool
	e.selected = -1
}

func (e *captureEditor) redo() {
	if e.drag != "" {
		e.pointerUp(true)
	}
	if len(e.future) == 0 {
		return
	}
	e.history = append(e.history, e.snapshot())
	e.restore(e.future[len(e.future)-1])
	e.future = e.future[:len(e.future)-1]
}

func (e *captureEditor) removeSelected() {
	selected := e.selected
	if e.drag != "" {
		e.pointerUp(true)
		if selected >= 0 {
			e.selected = selected
		}
	}
	if e.selected >= 0 && e.selected < len(e.shapes) {
		e.record(e.snapshot())
		e.shapes = append(e.shapes[:e.selected], e.shapes[e.selected+1:]...)
		e.selected = -1
	} else {
		e.undo()
	}
}

func (s annotation) bounds() ui.Rect {
	switch s.Kind {
	case "rect", "highlight", "mosaic":
		return s.Box
	case "arrow":
		return rectBetween(s.From, s.To)
	case "step":
		return ui.Rect{X: s.From.X - s.Size, Y: s.From.Y - s.Size, W: 2 * s.Size, H: 2 * s.Size}
	case "text":
		longest := 1
		lines := strings.Split(s.Text, "\n")
		for _, line := range lines {
			longest = max(longest, utf8.RuneCountInString(line))
		}
		return ui.Rect{X: s.From.X, Y: s.From.Y, W: float32(longest) * s.Size, H: float32(len(lines)) * s.Size * 1.35}
	case "pen":
		if len(s.Points) == 0 {
			return ui.Rect{}
		}
		r := ui.Rect{X: s.Points[0].X, Y: s.Points[0].Y}
		maxX, maxY := r.X, r.Y
		for _, p := range s.Points {
			r.X = min(r.X, p.X)
			r.Y = min(r.Y, p.Y)
			maxX = max(maxX, p.X)
			maxY = max(maxY, p.Y)
		}
		r.W, r.H = maxX-r.X, maxY-r.Y
		return r
	}
	panic("未知标注类型: " + s.Kind)
}

func segmentDistance(p, a, b shotPoint) float32 {
	dx, dy := b.X-a.X, b.Y-a.Y
	length := dx*dx + dy*dy
	if length == 0 {
		return float32(math.Hypot(float64(p.X-a.X), float64(p.Y-a.Y)))
	}
	t := max(float32(0), min(float32(1), ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/length))
	return float32(math.Hypot(float64(p.X-a.X-t*dx), float64(p.Y-a.Y-t*dy)))
}

func (e *captureEditor) hit(p shotPoint) int {
	sx, _ := e.scale()
	for i := len(e.shapes) - 1; i >= 0; i-- {
		s := e.shapes[i]
		if s.Kind == "arrow" {
			if segmentDistance(p, s.From, s.To) <= 12*sx {
				return i
			}
		} else if s.Kind == "pen" {
			for n := 1; n < len(s.Points); n++ {
				if segmentDistance(p, s.Points[n-1], s.Points[n]) <= 10*sx {
					return i
				}
			}
		} else {
			r := s.bounds()
			r.X -= 5 * sx
			r.Y -= 5 * sx
			r.W += 10 * sx
			r.H += 10 * sx
			if inside(r, p) {
				return i
			}
		}
	}
	return -1
}

func (e *captureEditor) handleAt(p shotPoint) string {
	sx, sy := e.scale()
	r := e.selection
	if r.W <= 0 || r.H <= 0 {
		return ""
	}
	for _, h := range selectionHandles(r) {
		if abs(p.X-h.point.X) <= 6*sx && abs(p.Y-h.point.Y) <= 6*sy {
			return h.name
		}
	}
	return ""
}

type selectionHandle struct {
	name  string
	point shotPoint
}

func selectionHandles(r ui.Rect) []selectionHandle {
	x, y, mx, my := r.X, r.Y, r.X+r.W/2, r.Y+r.H/2
	right, bottom := r.X+r.W, r.Y+r.H
	return []selectionHandle{{"nw", shotPoint{x, y}}, {"n", shotPoint{mx, y}}, {"ne", shotPoint{right, y}}, {"e", shotPoint{right, my}}, {"se", shotPoint{right, bottom}}, {"s", shotPoint{mx, bottom}}, {"sw", shotPoint{x, bottom}}, {"w", shotPoint{x, my}}}
}

func (e *captureEditor) pointerDown(p shotPoint) {
	if e.drag != "" {
		e.pointerUp(true)
	}
	e.commitText()
	e.origin, e.before = p, e.snapshot()
	e.originalSelected = e.selected
	if handle := e.handleAt(p); handle != "" {
		e.drag, e.handle, e.originalBox = "handle", handle, e.selection
		return
	}
	if e.selection.W <= 0 || !inside(e.selection, p) {
		e.drag = "select"
		e.originalBox = e.selection
		e.selection = ui.Rect{X: p.X, Y: p.Y}
		e.shapes = nil
		e.number = 0
		e.selected = -1
		return
	}
	if e.tool == "select" {
		e.selected = e.hit(p)
		if e.selected >= 0 {
			e.drag = "shape"
			e.originalShape = e.shapes[e.selected]
		} else {
			e.drag = "move"
			e.originalBox = e.selection
		}
		return
	}
	sx, _ := e.scale()
	if e.tool == "text" {
		e.textAt = p
		e.text = ""
		e.textOpen = true
		e.focusText = true
		return
	}
	if e.tool == "step" {
		e.record(e.before)
		e.number++
		e.shapes = append(e.shapes, annotation{Kind: "step", From: p, Color: e.color, Size: 15 * sx, Number: e.number})
		return
	}
	e.drag = "draw"
	e.draft = &annotation{Kind: e.tool, From: p, To: p, Box: ui.Rect{X: p.X, Y: p.Y}, Color: e.color, Weight: e.weight * sx, Size: 16 * sx, Points: []shotPoint{p}}
}

func (e *captureEditor) pointerMove(p shotPoint, shift bool) {
	e.pointer = p
	switch e.drag {
	case "select":
		e.selection = e.clamp(rectBetween(e.origin, p))
	case "move":
		r := e.originalBox
		r.X = max(0, min(r.X+p.X-e.origin.X, float32(e.capture.Image.Bounds().Dx())-r.W))
		r.Y = max(0, min(r.Y+p.Y-e.origin.Y, float32(e.capture.Image.Bounds().Dy())-r.H))
		e.selection = r
	case "shape":
		s := e.originalShape
		dx, dy := p.X-e.origin.X, p.Y-e.origin.Y
		s.Box.X += dx
		s.Box.Y += dy
		s.From.X += dx
		s.From.Y += dy
		s.To.X += dx
		s.To.Y += dy
		s.Points = append([]shotPoint(nil), s.Points...)
		for i := range s.Points {
			s.Points[i].X += dx
			s.Points[i].Y += dy
		}
		e.prepareMosaic(&s)
		e.shapes[e.selected] = s
	case "handle":
		r := e.originalBox
		if strings.Contains(e.handle, "w") {
			x := max(0, min(p.X, r.X+r.W-4))
			r.W += r.X - x
			r.X = x
		}
		if strings.Contains(e.handle, "e") {
			r.W = max(4, p.X-r.X)
		}
		if strings.Contains(e.handle, "n") {
			y := max(0, min(p.Y, r.Y+r.H-4))
			r.H += r.Y - y
			r.Y = y
		}
		if strings.Contains(e.handle, "s") {
			r.H = max(4, p.Y-r.Y)
		}
		e.selection = e.clamp(r)
	case "draw":
		s := e.draft
		s.Box = rectBetween(e.origin, p)
		if shift && s.Kind == "rect" {
			s.Box.W = max(s.Box.W, s.Box.H)
			s.Box.H = s.Box.W
		}
		s.To = p
		if s.Kind == "pen" {
			s.Points = append(s.Points, p)
		}
		e.prepareMosaic(s)
	}
}

func (e *captureEditor) pointerUp(canceled bool) {
	if canceled || e.drag == "select" && (e.selection.W < 6 || e.selection.H < 6) {
		if e.drag == "shape" {
			e.restore(e.before)
		}
		if e.drag == "select" {
			e.selection = e.originalBox
			e.restore(e.before)
			e.selected = e.originalSelected
		}
		if e.drag == "move" || e.drag == "handle" {
			e.selection = e.originalBox
		}
		e.draft = nil
		e.drag = ""
		return
	}
	if e.drag == "select" {
		e.history, e.future = nil, nil
	}
	if e.drag == "draw" && e.draft != nil {
		s := *e.draft
		keep := s.Box.W > 3 && s.Box.H > 3
		if s.Kind == "pen" {
			keep = len(s.Points) > 1
		}
		if s.Kind == "arrow" {
			keep = math.Hypot(float64(s.To.X-s.From.X), float64(s.To.Y-s.From.Y)) > 6
		}
		if keep {
			e.record(e.before)
			e.shapes = append(e.shapes, s)
		}
	}
	if e.drag == "shape" && e.shapes[e.selected].From != e.originalShape.From {
		e.record(e.before)
	}
	e.draft = nil
	e.drag = ""
}

func (e *captureEditor) commitText() {
	if !e.textOpen {
		return
	}
	if strings.TrimSpace(e.text) != "" {
		e.record(e.snapshot())
		sx, _ := e.scale()
		e.shapes = append(e.shapes, annotation{Kind: "text", From: e.textAt, Text: e.text, Size: 16 * sx, Color: e.color})
	}
	e.text = ""
	e.textOpen = false
	e.focusText = false
}

func (e *captureEditor) prepareMosaic(s *annotation) {
	if s.Kind != "mosaic" || s.Box.W < 1 || s.Box.H < 1 {
		return
	}
	r := image.Rect(int(s.Box.X), int(s.Box.Y), int(s.Box.X+s.Box.W), int(s.Box.Y+s.Box.H)).Intersect(e.capture.Image.Bounds())
	if r.Empty() {
		s.Mosaic = nil
		return
	}
	sx, _ := e.scale()
	block := max(6, int(8*sx))
	small := image.NewRGBA(image.Rect(0, 0, max(1, r.Dx()/block), max(1, r.Dy()/block)))
	xdraw.ApproxBiLinear.Scale(small, small.Bounds(), e.capture.Image, r, xdraw.Src, nil)
	s.Mosaic = ui.NewBitmap(small).Pixelated()
	s.Box = ui.Rect{X: float32(r.Min.X), Y: float32(r.Min.Y), W: float32(r.Dx()), H: float32(r.Dy())}
}

func (e *captureEditor) encodePNG() ([]byte, error) {
	for _, value := range []float32{e.selection.X, e.selection.Y, e.selection.W, e.selection.H} {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return nil, fmt.Errorf("选区包含无效坐标: selection=%v", e.selection)
		}
	}
	if e.selection != (ui.Rect{}) && (e.selection.W <= 0 || e.selection.H <= 0) {
		return nil, fmt.Errorf("选区尺寸无效: selection=%v", e.selection)
	}
	r := e.cropRect()
	if r.Empty() {
		return nil, fmt.Errorf("选区没有可导出像素: selection=%v bounds=%v", e.selection, e.capture.Image.Bounds())
	}
	var output image.Image = e.capture.Image.SubImage(r)
	if len(e.shapes) != 0 {
		bitmap := ui.NewBitmap(e.capture.Image)
		output = ui.Render(func(c *ui.Context) {
			ui.Box(c).Fill().Draw(func(p *ui.Painter, box ui.Rect) {
				p.ImageRegion(bitmap, ui.Rect{X: float32(r.Min.X), Y: float32(r.Min.Y), W: float32(r.Dx()), H: float32(r.Dy())}, box, ui.ImageOptions{})
				p.Transform(ui.Translation(-float32(r.Min.X), -float32(r.Min.Y)), 0, 0, func() { e.paintAnnotations(p) })
			})
		}, r.Dx(), r.Dy(), 1)
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, output); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
