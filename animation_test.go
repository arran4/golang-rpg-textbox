package rpgtextbox

import (
	"bytes"
	"crypto/sha256"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"

	"github.com/arran4/golang-rpg-textbox/theme/simple"
	"github.com/arran4/golang-wordwrap"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
)

func TestUnisegGraphemeSegmentation(t *testing.T) {
	seg := UnisegSegmenter{}
	cases := []struct {
		name  string
		input string
		want  []string
	}{
		{"ascii", "Hello", []string{"H", "e", "l", "l", "o"}},
		{"combining_mark", "cafe\u0301!", []string{"c", "a", "f", "e\u0301", "!"}},
		{"japanese", "日本語", []string{"日", "本", "語"}},
		{"zwj_emoji", "👨‍👩‍👧‍👦!", []string{"👨‍👩‍👧‍👦", "!"}},
		{"flag_emoji", "🇦🇺🇯🇵", []string{"🇦🇺", "🇯🇵"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := seg.Graphemes(tc.input)
			if len(got) != len(tc.want) {
				t.Fatalf("Graphemes(%q) = %q (len %d), want %q (len %d)", tc.input, got, len(got), tc.want, len(tc.want))
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("cluster %d = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestLetterByLetterAnimation_GraphemeRevealStabilityAndControls(t *testing.T) {
	th, err := simple.New()
	if err != nil {
		t.Fatalf("simple theme: %v", err)
	}

	// Use multi-byte UTF-8, combining mark, Japanese, and emoji across wrapping boundaries.
	text := "Cafe\u0301 日本語 🚀 wraps cleanly across multiple lines without rewrapping mid-reveal."
	anim := NewLetterByLetterAnimation()
	tb, err := NewSimpleTextBox(th, text, image.Pt(260, 120), anim)
	if err != nil {
		t.Fatalf("NewSimpleTextBox: %v", err)
	}

	// Non-mutating MeasureFit check before reveal:
	// 1) Too small for frame borders -> Fits=false, Overflow=true, PageCount=0
	fitTooSmall, err := tb.MeasureFit(image.Pt(120, 60))
	if err != nil {
		t.Fatalf("MeasureFit tooSmall: %v", err)
	}
	if fitTooSmall.Fits || !fitTooSmall.Overflow || fitTooSmall.PageCount != 0 {
		t.Fatalf("expected border-constrained box to report Fits=false Overflow=true PageCount=0, got %+v", fitTooSmall)
	}
	// 2) Valid interior, multi-page overflow
	fitSmall, err := tb.MeasureFit(image.Pt(160, 120))
	if err != nil {
		t.Fatalf("MeasureFit small: %v", err)
	}
	if fitSmall.Fits || !fitSmall.Overflow || fitSmall.PageCount < 2 {
		t.Fatalf("expected small box to overflow across >=2 pages, got %+v", fitSmall)
	}
	fitLarge, err := tb.MeasureFit(image.Pt(900, 300))
	if err != nil {
		t.Fatalf("MeasureFit large: %v", err)
	}
	if !fitLarge.Fits || fitLarge.Overflow || fitLarge.PageCount != 1 {
		t.Fatalf("expected large box to fit on 1 page, got %+v", fitLarge)
	}

	// Render first frame to initialize layout
	dst := image.NewRGBA(image.Rect(0, 0, 260, 120))
	_, _, _, err = tb.DrawNextFrame(dst)
	if err != nil {
		t.Fatalf("DrawNextFrame initial: %v", err)
	}
	if anim.TotalSteps() == 0 {
		t.Fatalf("expected positive TotalSteps")
	}

	// Verify Seek/Complete/Reset determinism and zero layout drift between mid-reveal and Complete.
	pageSnapshot := tb.pages[0]
	initialLineCount := len(pageSnapshot.ls)
	initialFirstLineBounds := pageSnapshot.ls[0].Size()

	anim.Seek(5)
	if anim.CurrentStep() != 5 || anim.IsComplete() {
		t.Fatalf("after Seek(5): step=%d complete=%v", anim.CurrentStep(), anim.IsComplete())
	}
	midImg := image.NewRGBA(image.Rect(0, 0, 260, 120))
	if _, _, _, err := tb.DrawNextFrame(midImg); err != nil {
		t.Fatalf("DrawNextFrame mid: %v", err)
	}
	if len(tb.pages[0].ls) != initialLineCount || tb.pages[0].ls[0].Size() != initialFirstLineBounds {
		t.Fatalf("layout shifted during reveal!")
	}

	// Compare Complete() output against fresh DrawNextPageFrame on a non-animated box
	anim.Complete()
	if !anim.IsComplete() {
		t.Fatalf("expected IsComplete() == true after Complete()")
	}
	fullAnimImg := image.NewRGBA(image.Rect(0, 0, 260, 120))
	_, accept, wait, err := tb.DrawNextFrame(fullAnimImg)
	if err != nil {
		t.Fatalf("DrawNextFrame complete: %v", err)
	}
	if !accept || wait != -1 {
		t.Fatalf("expected wait=-1, userInputAccepted=true at end of page, got accept=%v wait=%v", accept, wait)
	}

	tbStatic, err := NewSimpleTextBox(th, text, image.Pt(260, 120))
	if err != nil {
		t.Fatalf("static NewSimpleTextBox: %v", err)
	}
	staticImg := image.NewRGBA(image.Rect(0, 0, 260, 120))
	if _, err := tbStatic.DrawNextPageFrame(staticImg); err != nil {
		t.Fatalf("DrawNextPageFrame: %v", err)
	}
	if encodeHash(t, fullAnimImg) != encodeHash(t, staticImg) {
		t.Fatalf("completed reveal output differs from static full-page render")
	}
}

func TestAlphaSourceImageMapper_PremultipliedTransparency(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	draw.Draw(src, src.Bounds(), image.NewUniform(color.RGBA{200, 100, 50, 255}), image.Point{}, draw.Src)

	half := NewAlphaSourceImageMapper(src, 0.5)
	r, g, b, a := half.At(0, 0).RGBA()
	if a == 65535 || a == 0 {
		t.Fatalf("expected ~50%% alpha for half-faded pixel, got alpha=%d", a)
	}
	if r > a || g > a || b > a {
		t.Fatalf("invalid premultiplied RGBA64 values: r=%d g=%d b=%d a=%d", r, g, b, a)
	}

	zero := NewAlphaSourceImageMapper(src, 0)
	zr, zg, zb, za := zero.At(0, 0).RGBA()
	if zr != 0 || zg != 0 || zb != 0 || za != 0 {
		t.Fatalf("expected fully transparent pixel at mult=0, got (%d,%d,%d,%d)", zr, zg, zb, za)
	}
}

func TestWithBoxerAndInlineImageAtomicReveal(t *testing.T) {
	th, err := simple.New()
	if err != nil {
		t.Fatalf("simple theme: %v", err)
	}
	inlineImg := image.NewRGBA(image.Rect(0, 0, 12, 12))
	draw.Draw(inlineImg, inlineImg.Bounds(), image.NewUniform(color.RGBA{255, 0, 0, 255}), image.Point{}, draw.Src)

	fd := th.FontDrawer()
	if fd == nil {
		fd = &font.Drawer{Face: basicfont.Face7x13, Src: image.Black}
	}
	contents := []*wordwrap.Content{
		wordwrap.NewContent("A"),
		wordwrap.NewContent("\u0301 "),
		wordwrap.NewImageContent(inlineImg),
		wordwrap.NewContent(" ok"),
	}
	boxer := wordwrap.NewSimpleBoxer(contents, fd)
	anim := NewLetterByLetterAnimation()

	tb, err := NewRichTextBox(th, image.Pt(240, 100), WithBoxer(boxer), anim)
	if err != nil {
		t.Fatalf("NewRichTextBox WithBoxer: %v", err)
	}

	// Render step 0 to inspect reveal plan: "A\u0301" (1 cluster across 2 boxes!) + inline image (1) + "o" (1) + "k" (1) = 4 steps
	dst := image.NewRGBA(image.Rect(0, 0, 240, 100))
	if _, _, _, err := tb.DrawNextFrame(dst); err != nil {
		t.Fatalf("DrawNextFrame: %v", err)
	}
	if got := anim.TotalSteps(); got != 4 {
		t.Fatalf("TotalSteps() = %d, want 4 (cross-box cluster A+U0301, image, o, k)", got)
	}
}

func encodeHash(t *testing.T, img image.Image) [32]byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	return sha256.Sum256(buf.Bytes())
}
