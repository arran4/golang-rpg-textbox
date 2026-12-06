package main

import (
	"fmt"
	"image"
	"image/draw"

	frame "github.com/arran4/golang-frame"
	rpgtextbox "github.com/arran4/golang-rpg-textbox"
	"github.com/arran4/golang-rpg-textbox/theme/simple"
)

func main() {
	th, err := simple.New()
	if err != nil {
		panic(err)
	}

	dest := image.Rect(0, 0, 280, 120)
	fr := frame.NewFrame(dest, th.Frame(), th.FrameCenter(), frame.Stretched)
	fmt.Printf("Safe interior rect from golang-frame: %v\n", fr.MiddleRect())

	anim := rpgtextbox.NewLetterByLetterAnimation()
	tb, err := rpgtextbox.NewSimpleTextBox(
		th,
		"Hello 👋🏽 café! Deterministic grapheme-cluster reveal across pages.",
		dest.Size(),
		anim,
	)
	if err != nil {
		panic(err)
	}

	fit, err := tb.MeasureFit(dest.Size())
	if err != nil {
		panic(err)
	}
	fmt.Printf("FitResult: fits=%v pages=%d lines=%d minSize=%v\n", fit.Fits, fit.PageCount, fit.LineCount, fit.MinSize)

	canvas := image.NewRGBA(dest)
	draw.Draw(canvas, canvas.Bounds(), image.Black, image.Point{}, draw.Src)

	steps := 0
	page1Steps := 0
	for {
		lastPage, _, wait, err := tb.DrawNextFrame(canvas)
		if err != nil {
			panic(err)
		}
		if steps == 0 {
			page1Steps = anim.TotalSteps()
		}
		steps++
		if steps == 3 && !anim.IsComplete() {
			anim.Complete()
		}
		if lastPage && wait < 0 {
			break
		}
		if steps > 200 {
			break
		}
	}
	fmt.Printf("Rendered complete reveal in %d draw call(s) (page1Steps=%d)\n", steps, page1Steps)
}
