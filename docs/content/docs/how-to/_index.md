---
title: "How-To Guides"
weight: 30
---

# How-To Guides

## Custom Dynamic Pattern Themes

Use `theme/dynamic.New` for built-in `go-pattern` DSL presets, or `theme/dynamic.NewWithFuncs` to register application-specific DSL commands cleanly without forking.

## Supplying Rich Content Without Coupling

Pass any custom `wordwrap.Boxer` via `rpgtextbox.WithBoxer(boxer)` or a custom `rpgtextbox.TextWrapper` via `rpgtextbox.WithWrapper(wrapper)`.

## Click / Hover Hit Testing

Call `tb.SetSpaceMap(sm)` with an `arran4/spacemap` implementation to record `BoxShape` regions for each rendered box during `drawPage`.
