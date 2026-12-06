---
title: "Getting Started"
weight: 10
---

# Getting Started

## Installation

Requires **Go 1.26+**:

```sh
go get github.com/arran4/golang-rpg-textbox@latest
```

## Quick Start

Create a `TextBox` using `theme/simple`, inspect whether text fits with `MeasureFit`, and step a grapheme-cluster typewriter reveal:

```go
package main

import (
	"fmt"
	"image"

	rpgtextbox "github.com/arran4/golang-rpg-textbox"
	"github.com/arran4/golang-rpg-textbox/theme/simple"
)

func main() {
	th, err := simple.New()
	if err != nil {
		panic(err)
	}

	anim := rpgtextbox.NewLetterByLetterAnimation()
	tb, err := rpgtextbox.NewSimpleTextBox(th, "Hi 👋🏽 café!", image.Pt(260, 110), anim)
	if err != nil {
		panic(err)
	}

	fit, err := tb.MeasureFit(image.Pt(260, 110))
	if err != nil {
		panic(err)
	}
	fmt.Printf("Fits=%v Pages=%d Lines=%d\n", fit.Fits, fit.PageCount, fit.LineCount)

	canvas := image.NewRGBA(image.Rect(0, 0, 260, 110))
	_, _, _, err = tb.DrawNextFrame(canvas)
	if err != nil {
		panic(err)
	}
}
```

See runnable programs in [`examples/basic/main.go`](https://github.com/arran4/golang-rpg-textbox/blob/main/examples/basic/main.go) and [`examples/dynamic_boxer/main.go`](https://github.com/arran4/golang-rpg-textbox/blob/main/examples/dynamic_boxer/main.go).
