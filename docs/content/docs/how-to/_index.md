---
title: "How-To Guides"
weight: 30
---

# How-To Guides

## Custom Dynamic Pattern Themes

Use `theme/dynamic.New` for built-in `go-pattern` DSL presets, or `theme/dynamic.NewWithFuncs` to register application-specific DSL commands cleanly without forking (see [`examples/dynamic_boxer/main.go`](https://github.com/arran4/golang-rpg-textbox/blob/main/examples/dynamic_boxer/main.go)):

```go
th := dynamic.NewWithFuncs(baseTheme, "win95_window", "custom_bg", "white", dsl.FuncMap{
	"custom_bg": func(args []string, input image.Image) (image.Image, error) {
		return image.NewUniform(color.RGBA{R: 28, G: 44, B: 68, A: 255}), nil
	},
})
```

## Supplying Rich Content Without Coupling

Pass any custom `wordwrap.Boxer` via `rpgtextbox.WithBoxer(boxer)` or a custom `rpgtextbox.TextWrapper` via `rpgtextbox.WithWrapper(wrapper)`.

## Deterministic Reveal Controls

`LetterByLetterAnimation` exposes `TotalSteps()`, `CurrentStep()`, `IsComplete()`, `Seek(step)`, `Skip()`, `Complete()`, and `Reset()`, plus `WithGraphemeSegmenter(...)` to customize segmentation.

## Click / Hover Hit Testing

Call `tb.SetSpaceMap(sm)` with an `arran4/spacemap` implementation to record `BoxShape` regions for each rendered box during `drawPage`.

## Font Loading & Legacy `freetype` Note

Prefer `golang.org/x/image/font/opentype` via `util.OpenOpenTypeFont`, `util.GetOpenTypeFace`, or `util.GetFace`. Deprecated `*truetype.Font` helpers (`util.OpenFont`, `util.GetFontFace`) remain in `util/font.go` strictly for backward compatibility with existing callers.
