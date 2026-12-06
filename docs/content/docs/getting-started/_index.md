---
title: "Getting Started"
weight: 10
---

# Getting Started

Requires **Go 1.26+**:

```sh
go get github.com/arran4/golang-rpg-textbox@latest
```

Create a `TextBox` using a `theme.Theme`, optionally pass `NewLetterByLetterAnimation()`, inspect fit with `MeasureFit`, and draw frames via `DrawNextFrame` or `DrawNextPageFrame`.
