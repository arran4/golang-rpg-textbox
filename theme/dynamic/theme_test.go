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
}
