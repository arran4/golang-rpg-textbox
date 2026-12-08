# golang-rpg-textbox

[![Go Reference](https://pkg.go.dev/badge/github.com/arran4/golang-rpg-textbox.svg)](https://pkg.go.dev/github.com/arran4/golang-rpg-textbox)

An RPG dialogue box layout, pagination, theme composition, and progressive reveal library for Go built on [`golang-wordwrap`](https://github.com/arran4/golang-wordwrap) and [`golang-frame`](https://github.com/arran4/golang-frame).

- **Developer Portal:** <https://arran4.github.io/golang-rpg-textbox/>
- **API Reference:** <https://pkg.go.dev/github.com/arran4/golang-rpg-textbox>

## What It Does

- Lays out RPG dialogue windows with nine-slice frames, optional avatars, nameplates, and "more" chevrons.
- Supports progressive extended-grapheme reveal (`LetterByLetterAnimation` via `rivo/uniseg`), `BoxByBoxAnimation`, and `FadeAnimation` without rewrapping or resizing mid-reveal.
- Provides non-mutating fit measurement (`MeasureFit`) reporting preferred size, line count, page count, and overflow before rendering.
- Populates `arran4/spacemap` hit regions (`BoxShape`) for interactive dialogue options.
- Composes themes from directories (`theme/fromdirpng`), procedural `go-pattern` DSL expressions (`theme/dynamic`), or embedded defaults (`theme/simple`).

## What It Deliberately Does Not Do

- Does not bundle an audio engine, input loop, or Ebiten dependency.
- Does not require a concrete rich-text module (`WithBoxer` / `WithWrapper` accept structural interfaces).

## Installation

Requires Go 1.26+:

```sh
go get github.com/arran4/golang-rpg-textbox@latest
```

## Minimal Example

```go
th, err := simple.New()
if err != nil {
	panic(err)
}
anim := rpgtextbox.NewLetterByLetterAnimation()
tb, err := rpgtextbox.NewSimpleTextBox(th, "Hello, adventurer! 🚀", image.Pt(320, 120), anim)
if err != nil {
	panic(err)
}
fit, err := tb.MeasureFit(image.Pt(320, 120))
_ = fit
dst := image.NewRGBA(image.Rect(0, 0, 320, 120))
_, _, _, err = tb.DrawNextFrame(dst)
```

## Documentation & License

- Full tutorials, theme guides, and architecture diagrams live at <https://arran4.github.io/golang-rpg-textbox/>.
- MIT License — see [LICENSE](LICENSE).
