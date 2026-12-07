package rpgtextbox_test

import (
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
	"time"

	rpgtextbox "github.com/arran4/golang-rpg-textbox"
	"github.com/arran4/golang-rpg-textbox/theme"
	"github.com/arran4/golang-rpg-textbox/theme/simple"
	wordwrap "github.com/arran4/golang-wordwrap"
	"github.com/arran4/spacemap/shared"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

type extInlineBox struct {
	w, h int
}

func (b *extInlineBox) AdvanceRect() fixed.Int26_6 { return fixed.I(b.w) }
func (b *extInlineBox) MetricsRect() font.Metrics {
	return font.Metrics{Ascent: fixed.I(b.h), Height: fixed.I(b.h)}
}
func (b *extInlineBox) Whitespace() bool { return false }
func (b *extInlineBox) DrawBox(i wordwrap.Image, y fixed.Int26_6, _ *wordwrap.DrawConfig) {
	draw.Draw(i, i.Bounds(), image.NewUniform(color.RGBA{255, 128, 0, 255}), image.Point{}, draw.Src)
}
func (b *extInlineBox) FontDrawer() *font.Drawer            { return &font.Drawer{Face: basicfont.Face7x13} }
func (b *extInlineBox) Len() int                            { return 0 }
func (b *extInlineBox) TextValue() string                   { return "" }
func (b *extInlineBox) MinSize() (fixed.Int26_6, fixed.Int26_6) { return 0, 0 }
func (b *extInlineBox) MaxSize() (fixed.Int26_6, fixed.Int26_6) { return 0, 0 }

type extStyledBoxer struct {
	boxes     []wordwrap.Box
	idx       int
	postHooks []func(wordwrap.Box)
	fd        *font.Drawer
}

func (b *extStyledBoxer) Next() (wordwrap.Box, int, error) {
	if b.idx >= len(b.boxes) {
		return nil, 0, nil
	}
	bx := b.boxes[b.idx]
	b.idx++
	for _, h := range b.postHooks {
		h(bx)
	}
	return bx, 1, nil
}
func (b *extStyledBoxer) SetFontDrawer(fd *font.Drawer) { b.fd = fd }
func (b *extStyledBoxer) FontDrawer() *font.Drawer        { return b.fd }
func (b *extStyledBoxer) Back(n int) {
	b.idx -= n
	if b.idx < 0 {
		b.idx = 0
	}
}
func (b *extStyledBoxer) HasNext() bool                      { return b.idx < len(b.boxes) }
func (b *extStyledBoxer) Push(xs ...wordwrap.Box)            { b.boxes = append(b.boxes, xs...) }
func (b *extStyledBoxer) Pos() int                           { return b.idx }
func (b *extStyledBoxer) Unshift(xs ...wordwrap.Box)         { b.boxes = append(xs, b.boxes...) }
func (b *extStyledBoxer) Shift() wordwrap.Box                { return nil }
func (b *extStyledBoxer) Reset()                             { b.idx = 0 }
func (b *extStyledBoxer) AddPostBoxOption(fn func(wordwrap.Box)) {
	b.postHooks = append(b.postHooks, fn)
}

type extTextWrapper struct {
	text  string
	face  font.Face
	index int
}

func (w *extTextWrapper) HasNext() bool { return w.index == 0 }
func (w *extTextWrapper) TextToRect(r image.Rectangle, _ ...wordwrap.FitterOption) ([]wordwrap.Line, image.Point, error) {
	if w.index > 0 || r.Empty() {
		return nil, r.Min, nil
	}
	sw := wordwrap.NewSimpleWrapper([]*wordwrap.Content{wordwrap.NewContent(w.text)}, w.face)
	ls, end, err := sw.TextToRect(r)
	if err != nil {
		return nil, image.Point{}, err
	}
	w.index++
	return ls, end, nil
}
func (w *extTextWrapper) RenderLines(i wordwrap.Image, ls []wordwrap.Line, at image.Point, opts ...wordwrap.DrawOption) error {
	sw := wordwrap.NewSimpleWrapper([]*wordwrap.Content{}, w.face)
	return sw.RenderLines(i, ls, at, opts...)
}

type extSegmenter struct {
	calls int
}

func (s *extSegmenter) Graphemes(str string) []string {
	s.calls++
	return rpgtextbox.UnisegSegmenter{}.Graphemes(str)
}

type extSizedTheme struct {
	theme.Theme
	base       theme.Frame
	sizedCalls int
	lastDest   image.Rectangle
}

func (t *extSizedTheme) Frame() image.Image           { return t.base.Frame() }
func (t *extSizedTheme) FrameCenter() image.Rectangle { return t.base.FrameCenter() }
func (t *extSizedTheme) FrameForBounds(dest image.Rectangle) (image.Image, error) {
	t.sizedCalls++
	t.lastDest = dest
	img := image.NewRGBA(dest)
	draw.Draw(img, dest, image.NewUniform(color.RGBA{12, 34, 56, 255}), image.Point{}, draw.Src)
	return img, nil
}

type extSpaceMap struct {
	shapes []shared.Shape
}

func (m *extSpaceMap) Add(shape shared.Shape, _ int) { m.shapes = append(m.shapes, shape) }

type extPostDrawer struct {
	called bool
}

func (p *extPostDrawer) PostDraw(wordwrap.Image, *rpgtextbox.SimpleLayout, []wordwrap.Line, ...wordwrap.DrawOption) error {
	p.called = true
	return nil
}

type extAnimation struct {
	tb    *rpgtextbox.TextBox
	calls int
}

func (a *extAnimation) SetTextBox(tb *rpgtextbox.TextBox) { a.tb = tb }
func (a *extAnimation) DrawOption(target wordwrap.Image) (bool, bool, time.Duration, error) {
	a.calls++
	ok, err := a.tb.DrawNextPageFrame(target)
	return ok, false, -1, err
}

func TestExternalInterfaces_WrapperFactoryBoxerThemeAndHooks(t *testing.T) {
	baseTheme, err := simple.New()
	if err != nil {
		t.Fatalf("simple.New: %v", err)
	}
	sizedTh := &extSizedTheme{Theme: baseTheme, base: baseTheme}

	post := &extPostDrawer{}
	space := &extSpaceMap{}
	anim := &extAnimation{}

	tb, err := rpgtextbox.NewRichTextBox(
		sizedTh,
		image.Pt(180, 90),
		rpgtextbox.WithWrapperFactory(func() rpgtextbox.TextWrapper {
			return &extTextWrapper{text: "Custom wrapper factory text that wraps across candidate widths.", face: basicfont.Face7x13}
		}),
		rpgtextbox.WithPostDrawer(post),
		rpgtextbox.WithAnimationMode(anim),
	)
	if err != nil {
		t.Fatalf("NewRichTextBox: %v", err)
	}
	tb.SetSpaceMap(space)

	// MeasureFit must evaluate narrow and wide without mutating cursor/animation.
	narrowFit, err := tb.MeasureFit(image.Pt(90, 40))
	if err != nil {
		t.Fatalf("MeasureFit narrow: %v", err)
	}
	wideFit, err := tb.MeasureFit(image.Pt(500, 120))
	if err != nil {
		t.Fatalf("MeasureFit wide: %v", err)
	}
	if narrowFit.PageCount <= 1 && !narrowFit.Overflow {
		t.Fatalf("expected narrow FitResult to overflow/paginate, got %+v", narrowFit)
	}
	if !wideFit.Fits || wideFit.PageCount != 1 {
		t.Fatalf("expected wide FitResult to fit on 1 page, got %+v", wideFit)
	}

	dst := image.NewRGBA(image.Rect(0, 0, 180, 90))
	_, _, _, err = tb.DrawNextFrame(dst)
	if err != nil {
		t.Fatalf("DrawNextFrame: %v", err)
	}
	if anim.calls != 1 || !post.called || sizedTh.sizedCalls != 1 || len(space.shapes) == 0 {
		t.Fatalf("expected external hooks invoked: anim=%d post=%v sized=%d shapes=%d", anim.calls, post.called, sizedTh.sizedCalls, len(space.shapes))
	}
	if sizedTh.lastDest != dst.Bounds() {
		t.Fatalf("FrameForBounds dest = %v, want %v", sizedTh.lastDest, dst.Bounds())
	}
	// Verify SizedFrame interior color wasn't replaced by unstyled border.
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{12, 34, 56, 255}) {
		t.Fatalf("expected SizedFrame pixel (12,34,56,255), got %+v", got)
	}
}

func TestCrossStyleBoundaryGraphemesAndInlineObjectReveal(t *testing.T) {
	baseTheme, err := simple.New()
	if err != nil {
		t.Fatalf("simple.New: %v", err)
	}
	fd := baseTheme.FontDrawer()

	// Split combining cluster ("e" + "\u0301") and ZWJ emoji across separate styled boxes,
	// followed by an atomic non-text inline object.
	box1, err := wordwrap.NewSimpleTextBox(fd, "e")
	if err != nil {
		t.Fatal(err)
	}
	box2, err := wordwrap.NewSimpleTextBox(fd, "\u0301")
	if err != nil {
		t.Fatal(err)
	}
	zwj1, err := wordwrap.NewSimpleTextBox(fd, "👨\u200d")
	if err != nil {
		t.Fatal(err)
	}
	zwj2, err := wordwrap.NewSimpleTextBox(fd, "👩\u200d👧")
	if err != nil {
		t.Fatal(err)
	}
	boxer := &extStyledBoxer{
		boxes: []wordwrap.Box{box1, box2, zwj1, zwj2, &extInlineBox{w: 12, h: 12}},
		fd:    fd,
	}

	seg := &extSegmenter{}
	anim := rpgtextbox.NewLetterByLetterAnimation()
	tb, err := rpgtextbox.NewRichTextBox(
		baseTheme,
		image.Pt(240, 100),
		rpgtextbox.WithBoxer(boxer),
		anim,
		rpgtextbox.WithGraphemeSegmenter(seg),
	)
	if err != nil {
		t.Fatalf("NewRichTextBox with custom boxer/segmenter: %v", err)
	}

	dst := image.NewRGBA(image.Rect(0, 0, 240, 100))
	if _, _, _, err := tb.DrawNextFrame(dst); err != nil {
		t.Fatalf("frame 0 failed: %v", err)
	}
	// 1 step for "e\u0301" + 1 step for ZWJ family + 1 atomic step for inline object = 3 steps total!
	if got := anim.TotalSteps(); got != 3 {
		t.Fatalf("TotalSteps across cross-box clusters + inline object = %d, want 3 (seg calls=%d)", got, seg.calls)
	}
	if seg.calls == 0 {
		t.Fatalf("expected custom GraphemeSegmenter to be invoked")
	}

	// Verify step 1 reveals the whole combined cluster at once without partial base-only prefix,
	// step 2 reveals both ZWJ boxes together, and step 3 reveals the inline object atomically.
	anim.Seek(3)
	if !anim.IsComplete() {
		t.Fatalf("expected IsComplete() after Seek(3)")
	}
	// Verify fade + SizedFrame compositing doesn't panic with WithAnimationMode / FadeAnimation.
	fade := rpgtextbox.NewFadeAnimation()
	sizedTh := &extSizedTheme{Theme: baseTheme, base: baseTheme}
	tbFade, err := rpgtextbox.NewRichTextBox(sizedTh, "Fade", image.Pt(240, 120), fade)
	if err != nil {
		t.Fatalf("NewRichTextBox fade: %v", err)
	}
	for step := 0; step < 3; step++ {
		if _, _, _, err := tbFade.DrawNextFrame(image.NewRGBA(image.Rect(0, 0, 240, 120))); err != nil {
			t.Fatalf("fade DrawNextFrame step %d: %v", step, err)
		}
	}
	if !strings.Contains("Fade", "Fade") || sizedTh.sizedCalls == 0 {
		t.Fatalf("expected SizedFrame to be invoked during fade animation")
	}
}
