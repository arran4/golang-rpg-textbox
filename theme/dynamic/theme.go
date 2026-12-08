package dynamic

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"github.com/arran4/go-pattern/dsl"
	pattern_cli "github.com/arran4/go-pattern/pkg/pattern-cli"
	frame "github.com/arran4/golang-frame"
	"github.com/arran4/golang-frame/frames"
	"github.com/arran4/golang-rpg-textbox/theme"
	"github.com/arran4/golang-rpg-textbox/theme/cache"
	"golang.org/x/image/font"
)

type t struct {
	cache.Source
	frameName  string
	patternStr string
	fontColor  string
	extraFuncs dsl.FuncMap
}

func New(source cache.Source, frameName, patternStr, fontColor string) *t {
	return NewWithFuncs(source, frameName, patternStr, fontColor, nil)
}

// NewWithFuncs creates a dynamic theme with optional extra pattern DSL commands
// merged on top of pattern-cli's built-in commands.
func NewWithFuncs(source cache.Source, frameName, patternStr, fontColor string, extraFuncs dsl.FuncMap) *t {
	return &t{
		Source:     source,
		frameName:  frameName,
		patternStr: patternStr,
		fontColor:  fontColor,
		extraFuncs: extraFuncs,
	}
}

var _ theme.Theme = (*t)(nil)
var _ theme.Frame = (*t)(nil)
var _ theme.SizedFrame = (*t)(nil)

func (t *t) resolveFrameImage() (image.Image, error) {
	if t.frameName != "" {
		if def, ok := frames.ByName[t.frameName]; ok {
			return def.Image, nil
		}
		return nil, fmt.Errorf("unknown frame: %s", t.frameName)
	}
	if t.Source == nil {
		return nil, fmt.Errorf("dynamic theme has nil source theme")
	}
	return t.Source.Frame(), nil
}

// FrameForBounds renders the procedural pattern directly at the panel's full
// destination resolution and overlays the stretched nine-slice border cleanly.
func (t *t) FrameForBounds(dest image.Rectangle) (image.Image, error) {
	fImg, err := t.resolveFrameImage()
	if err != nil {
		return nil, err
	}
	dest = dest.Canon()
	if dest.Empty() {
		return image.NewRGBA(dest), nil
	}
	fc := t.FrameCenter()
	if t.patternStr == "" {
		return frame.NewFrame(dest, fImg, fc, frame.Stretched), nil
	}

	p, err := dsl.Parse(t.patternStr)
	if err != nil {
		return nil, fmt.Errorf("invalid pattern %q: %w", t.patternStr, err)
	}
	fm := make(dsl.FuncMap)
	pattern_cli.RegisterGeneratedCommands(fm)
	for k, fn := range t.extraFuncs {
		fm[k] = fn
	}

	bgImg, err := p.Execute(fm, image.NewRGBA(image.Rect(0, 0, dest.Dx(), dest.Dy())))
	if err != nil {
		return nil, fmt.Errorf("failed to execute pattern: %w", err)
	}

	result := image.NewRGBA(dest)
	framed := frame.NewFrame(dest, fImg, fc, frame.Stretched, &frame.Section5{
		Image:   bgImg,
		Replace: true,
	})
	draw.Draw(result, dest, framed, dest.Min, draw.Src)
	return result, nil
}

func (t *t) Frame() image.Image {
	fImg, err := t.resolveFrameImage()
	if err != nil {
		panic(err)
	}

	if t.patternStr != "" {
		res, err := t.FrameForBounds(fImg.Bounds())
		if err != nil {
			panic(err)
		}
		return res
	}

	return fImg
}

func (t *t) FrameCenter() image.Rectangle {
	if t.frameName != "" {
		if def, ok := frames.ByName[t.frameName]; ok {
			return def.Middle
		}
	}
	return t.Source.FrameCenter()
}
func (t *t) FontDrawer() *font.Drawer {
	fd := t.Source.FontDrawer()
	switch t.fontColor {
	case "white":
		fd.Src = image.NewUniform(color.RGBA{240, 240, 240, 255})
	case "black", "":
		fd.Src = image.NewUniform(color.Black)
	default:
		// fallback
		fd.Src = image.NewUniform(color.Black)
	}
	return fd
}
