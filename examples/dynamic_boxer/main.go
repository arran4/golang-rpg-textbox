package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"github.com/arran4/go-pattern/dsl"
	rpgtextbox "github.com/arran4/golang-rpg-textbox"
	"github.com/arran4/golang-rpg-textbox/theme/dynamic"
	"github.com/arran4/golang-rpg-textbox/theme/simple"
	wordwrap "github.com/arran4/golang-wordwrap"
)

func main() {
	base, err := simple.New()
	if err != nil {
		panic(err)
	}

	th := dynamic.NewWithFuncs(base, "win95_window", "slate_gradient", "white", dsl.FuncMap{
		"slate_gradient": func(args []string, input image.Image) (image.Image, error) {
			return image.NewUniform(color.RGBA{R: 28, G: 44, B: 68, A: 255}), nil
		},
	})

	badge := image.NewRGBA(image.Rect(0, 0, 12, 12))
	draw.Draw(badge, badge.Bounds(), image.NewUniform(color.RGBA{R: 240, G: 190, B: 60, A: 255}), image.Point{}, draw.Src)

	boxer := wordwrap.NewSimpleBoxer([]*wordwrap.Content{
		wordwrap.NewContent("Quest "),
		wordwrap.NewImageContent(badge),
		wordwrap.NewContent(" Reward"),
	}, th.FontDrawer())

	anim := rpgtextbox.NewLetterByLetterAnimation()
	tb, err := rpgtextbox.NewSimpleTextBox(
		th,
		"",
		image.Pt(260, 100),
		rpgtextbox.WithBoxer(boxer),
		anim,
	)
	if err != nil {
		panic(err)
	}

	dst := image.NewRGBA(image.Rect(0, 0, 260, 100))
	for i := 0; i < 30; i++ {
		last, _, _, err := tb.DrawNextFrame(dst)
		if err != nil {
			panic(err)
		}
		if anim.IsComplete() && last {
			break
		}
	}
	fmt.Printf("Rendered custom dynamic+boxer textbox (steps=%d, complete=%v)\n", anim.TotalSteps(), anim.IsComplete())
}
