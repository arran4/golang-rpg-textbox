package rpgtextbox

import (
	"errors"
	"image"
)

// FitResult reports non-mutating layout and fit metrics for a TextBox at a candidate size.
type FitResult struct {
	Fits          bool
	Overflow      bool
	PreferredSize image.Point
	MinSize       image.Point
	ContentRect   image.Rectangle
	LineCount     int
	PageCount     int
}

// MeasureFit evaluates how the TextBox content fits within destSize without mutating
// the TextBox pagination cursor, laid-out pages, or animation state.
func (tb *TextBox) MeasureFit(destSize image.Point) (FitResult, error) {
	if tb == nil || tb.theme == nil {
		return FitResult{}, errors.New("textbox or theme is nil")
	}

	destRect := image.Rectangle{Max: destSize}
	layout, err := NewSimpleLayout(tb, destRect)
	if err != nil {
		return FitResult{}, err
	}

	frameMargins := image.Point{
		X: layout.FrameRect().Dx() - layout.TextRect().Dx(),
		Y: layout.FrameRect().Dy() - layout.TextRect().Dy(),
	}
	if layout.NameRect().Dy() > 0 && layout.FrameRect().Min.Y > destRect.Min.Y {
		frameMargins.Y += layout.NameRect().Dy()
	}

	var w TextWrapper
	if tb.measureFactory != nil {
		w = tb.measureFactory()
	} else if tb.wrapper == nil {
		return FitResult{}, errors.New("textbox has no wrapper")
	} else {
		// Fall back to existing page 0 metrics if a custom non-reconstructible wrapper was supplied.
		if len(tb.pages) == 0 {
			return FitResult{}, errors.New("MeasureFit requires reconstructible wrapper args")
		}
		p0 := tb.pages[0]
		maxW, totalH := 0, 0
		for _, l := range p0.ls {
			s := l.Size()
			if s.Dx() > maxW {
				maxW = s.Dx()
			}
			totalH += s.Dy()
		}
		overflow := tb.wrapper.HasNext() || len(tb.pages) > 1
		pages := len(tb.pages)
		if tb.wrapper.HasNext() {
			pages++
		}
		return FitResult{
			Fits:          !overflow,
			Overflow:      overflow,
			PreferredSize: image.Pt(maxW+frameMargins.X, totalH+frameMargins.Y),
			MinSize:       frameMargins,
			ContentRect:   layout.TextRect(),
			LineCount:     len(p0.ls),
			PageCount:     pages,
		}, nil
	}

	// 1. Measure natural unconstrained dimensions to establish PreferredSize.
	unboundedTextRect := image.Rect(0, 0, 100000, 100000)
	if tb.measureFactory != nil {
		uw := tb.measureFactory()
		uLines, uEnd, uErr := uw.TextToRect(unboundedTextRect)
		if uErr != nil {
			return FitResult{}, uErr
		}
		maxW := 0
		for _, l := range uLines {
			if dx := l.Size().Dx(); dx > maxW {
				maxW = dx
			}
		}
		preferred := image.Pt(maxW+frameMargins.X, uEnd.Y+frameMargins.Y)

		// 2. Measure actual wrapping and page count at destSize.
		textRect := layout.TextRect()
		if textRect.Empty() {
			return FitResult{
				Fits:          false,
				Overflow:      true,
				PreferredSize: preferred,
				MinSize:       frameMargins,
				ContentRect:   image.Rectangle{},
				LineCount:     0,
				PageCount:     0,
			}, nil
		}
		pageCount := 0
		firstPageLines := 0
		for {
			ls, _, err := w.TextToRect(textRect)
			if err != nil {
				return FitResult{}, err
			}
			if len(ls) == 0 {
				break
			}
			if pageCount == 0 {
				firstPageLines = len(ls)
			}
			pageCount++
			if !w.HasNext() {
				break
			}
		}

		fits := pageCount <= 1 && !w.HasNext()
		return FitResult{
			Fits:          fits,
			Overflow:      !fits,
			PreferredSize: preferred,
			MinSize:       frameMargins,
			ContentRect:   textRect,
			LineCount:     firstPageLines,
			PageCount:     pageCount,
		}, nil
	}

	return FitResult{}, nil
}
