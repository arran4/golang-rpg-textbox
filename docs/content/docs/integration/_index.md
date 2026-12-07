---
title: "Integration"
weight: 50
---

# Integration

## Ecosystem Building Blocks

- **`golang-frame`:** Renders nine-slice window borders and exposes safe `MiddleRect` / `ComputeNineSlice` interiors.
- **`golang-wordwrap`:** Provides line folding, pagination, `BoxDrawMap` / `BoxRecorder` hooks, and atomic box wrapping.
- **`go-pattern` & `spacemap`:** Drive procedural dynamic backgrounds (`theme/dynamic`) and interactive box hit-testing (`SetSpaceMap`).

## Integrating with `golang-rich-text` (Structural Interfaces)

`golang-rpg-textbox` avoids a direct dependency on `github.com/arran4/golang-rich-text` while supporting it via structural interfaces:

- `*richtext.RichBoxer` implements `wordwrap.Boxer` and `wordwrap.PostBoxOptionAdder` (`rpgtextbox.WithBoxer(richBoxer)`).
- `*richtext.Wrapper` implements `rpgtextbox.TextWrapper` (`TextToRect`, `RenderLines`, `HasNext`): pass `rpgtextbox.WithWrapper(richWrapper)` directly, or `rpgtextbox.WithWrapperFactory(func() rpgtextbox.TextWrapper { ... })` so `MeasureFit` can evaluate candidate dimensions cleanly without mutating cursor state.
- Custom themes can implement optional `theme.SizedFrame` (`FrameForBounds(dest image.Rectangle)`) to render procedural backgrounds directly at panel resolution (`theme/dynamic` implements `theme.SizedFrame` using `frame.Section5`).
- External extensions can attach custom `PostDrawer` and `AnimationRenderer` implementations via `rpgtextbox.WithPostDrawer(...)` and `rpgtextbox.WithAnimationMode(...)`.

Once `arran4/golang-rich-text` is published publicly, cross-library examples live in the downstream `golang-rich-text/examples/rpgtextbox` sub-module so neither library creates circular dependencies.
