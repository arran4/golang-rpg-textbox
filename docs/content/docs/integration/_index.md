---
title: "Integration"
weight: 50
---

# Integration

## Ecosystem Building Blocks

- **`golang-frame`:** Renders nine-slice window borders and exposes safe `MiddleRect` / `ComputeNineSlice` interiors.
- **`golang-wordwrap`:** Provides line folding, pagination, `BoxDrawMap` / `BoxRecorder` hooks, and atomic box wrapping.
- **`go-pattern` & `spacemap`:** Drive procedural dynamic backgrounds (`theme/dynamic`) and interactive box hit-testing (`SetSpaceMap`).

## Integrating Custom Content and Rendering

- Pass a custom `wordwrap.Boxer` to `rpgtextbox.WithBoxer` to supply styled text or inline content. Implement `wordwrap.PostBoxOptionAdder` to support post-box options.
- Pass a custom `rpgtextbox.TextWrapper` to `rpgtextbox.WithWrapper`. Use `rpgtextbox.WithWrapperFactory` to create a fresh wrapper when `MeasureFit` evaluates candidate dimensions.
- Custom themes can implement optional `theme.SizedFrame` (`FrameForBounds(dest image.Rectangle)`) to render procedural backgrounds directly at panel resolution (`theme/dynamic` implements `theme.SizedFrame` using `frame.Section5`).
- External extensions can attach custom `PostDrawer` and `AnimationRenderer` implementations via `rpgtextbox.WithPostDrawer(...)` and `rpgtextbox.WithAnimationMode(...)`.
