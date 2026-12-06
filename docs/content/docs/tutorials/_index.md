---
title: "Tutorials"
weight: 20
---

# Tutorials

## Progressive Extended-Grapheme Reveal

```go
th, _ := simple.New()
anim := rpgtextbox.NewLetterByLetterAnimation()
tb, _ := rpgtextbox.NewSimpleTextBox(
	th,
	"Cafe\u0301 日本語 🚀",
	image.Pt(320, 120),
	anim,
)
dst := image.NewRGBA(image.Rect(0, 0, 320, 120))
_, _, _, _ = tb.DrawNextFrame(dst)
```

Use `anim.Seek(n)`, `anim.Skip()`, `anim.Complete()`, and `anim.Reset()` for deterministic seeking and cutscene playback.

## Non-Mutating Fit Check

```go
fit, err := tb.MeasureFit(image.Pt(240, 100))
if err == nil && fit.Overflow {
	// Adjust box dimensions toward fit.PreferredSize or paginate.
}
```
