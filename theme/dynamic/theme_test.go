package dynamic

import (
	"image"
	"image/color"
	"testing"

	"github.com/arran4/go-pattern/dsl"
	"github.com/arran4/golang-rpg-textbox/theme/simple"
)

func TestDynamicTheme_NativeAndCustomPatterns(t *testing.T) {
	src, err := simple.New()
	if err != nil {
		t.Fatalf("simple theme: %v", err)
	}

	th := New(src, "win95_window", "fine_grid", "white")
	img := th.Frame()
	if img == nil || img.Bounds().Empty() {
		t.Fatalf("expected non-empty rendered fine_grid frame, got %v", img)
	}

	custom := NewWithFuncs(src, "win95_window", "custom_tint", "white", dsl.FuncMap{
		"custom_tint": func(args []string, input image.Image) (image.Image, error) {
			return image.NewUniform(color.RGBA{R: 21, G: 67, B: 122, A: 255}), nil
		},
	})
	cimg := custom.Frame()
	if cimg == nil || cimg.Bounds().Empty() {
		t.Fatalf("expected non-empty rendered custom_tint frame, got %v", cimg)
	}

	// Verify panel-resolution procedural background (no nine-slice distortion) with non-zero origin.
	checker := NewWithFuncs(src, "win95_window", "pixel_checker", "white", dsl.FuncMap{
		"pixel_checker": func(args []string, input image.Image) (image.Image, error) {
			b := input.Bounds()
			out := image.NewRGBA(b)
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					if (x+y)%2 == 0 {
						out.SetRGBA(x, y, color.RGBA{10, 200, 30, 255})
					} else {
						out.SetRGBA(x, y, color.RGBA{200, 10, 30, 255})
					}
				}
			}
			return out, nil
		},
	})
	dest := image.Rect(10, 20, 250, 100)
	sized, err := checker.FrameForBounds(dest)
	if err != nil {
		t.Fatalf("FrameForBounds failed: %v", err)
	}
	if sized.Bounds() != dest {
		t.Fatalf("FrameForBounds Bounds = %v, want %v", sized.Bounds(), dest)
	}
	// Sample interior pixels well inside border insets to confirm unstretched 1px checkerboard.
	cEven := color.RGBAModel.Convert(sized.At(120, 60)).(color.RGBA)
	cOdd := color.RGBAModel.Convert(sized.At(121, 60)).(color.RGBA)
	if cEven == cOdd {
		t.Fatalf("expected unstretched 1px alternating interior pixels, both sampled %+v", cEven)
	}
}
