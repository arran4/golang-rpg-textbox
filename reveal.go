package rpgtextbox

import (
	"strings"
	"time"

	"github.com/arran4/golang-wordwrap"
	"github.com/rivo/uniseg"
)

// GraphemeSegmenter splits a UTF-8 string into extended grapheme clusters.
type GraphemeSegmenter interface {
	Graphemes(s string) []string
}

// UnisegSegmenter implements GraphemeSegmenter using Unicode UAX #29 extended grapheme clusters.
type UnisegSegmenter struct{}

// Graphemes splits s into extended grapheme clusters.
func (UnisegSegmenter) Graphemes(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		out = append(out, g.Str())
	}
	return out
}

type revealStep struct {
	targetBoxOffset int
	prefixInBox     string
}

// buildPageRevealSteps segments a laid-out page into deterministic reveal steps.
// Text boxes on a line are segmented by extended grapheme clusters (including clusters
// spanning consecutive text boxes), and non-text boxes (such as inline images) reveal atomically.
func buildPageRevealSteps(page *Page, seg GraphemeSegmenter) []revealStep {
	if page == nil {
		return nil
	}
	if seg == nil {
		seg = UnisegSegmenter{}
	}

	var steps []revealStep
	boxOffset := 0
	for _, line := range page.ls {
		boxes := line.Boxes()
		i := 0
		for i < len(boxes) {
			b := boxes[i]
			if b == nil || b.Whitespace() {
				boxOffset++
				i++
				continue
			}

			txt := b.TextValue()
			if txt == "" {
				// Non-text inline box (e.g., ImageBox): reveal atomically in one step.
				steps = append(steps, revealStep{
					targetBoxOffset: boxOffset,
					prefixInBox:     "",
				})
				boxOffset++
				i++
				continue
			}

			// Collect maximal contiguous run of non-whitespace text boxes on this line so
			// grapheme clusters that cross styled-span boundaries reveal as single clusters.
			type spanRange struct {
				boxOffset int
				byteStart int
				byteEnd   int
				text      string
			}
			var combined strings.Builder
			var spans []spanRange
			for i < len(boxes) {
				cb := boxes[i]
				if cb == nil || cb.Whitespace() || cb.TextValue() == "" {
					break
				}
				ct := cb.TextValue()
				start := combined.Len()
				combined.WriteString(ct)
				spans = append(spans, spanRange{
					boxOffset: boxOffset,
					byteStart: start,
					byteEnd:   combined.Len(),
					text:      ct,
				})
				boxOffset++
				i++
			}

			clusters := seg.Graphemes(combined.String())
			bytePos := 0
			spanIdx := 0
			for _, cl := range clusters {
				bytePos += len(cl)
				for spanIdx+1 < len(spans) && bytePos > spans[spanIdx].byteEnd {
					spanIdx++
				}
				sp := spans[spanIdx]
				localEnd := bytePos - sp.byteStart
				if localEnd < 0 {
					localEnd = 0
				}
				if localEnd > len(sp.text) {
					localEnd = len(sp.text)
				}
				steps = append(steps, revealStep{
					targetBoxOffset: sp.boxOffset,
					prefixInBox:     sp.text[:localEnd],
				})
			}
		}
	}
	return steps
}

// SetSegmenter configures the grapheme segmenter used by LetterByLetterAnimation.
func (lyl *LetterByLetterAnimation) SetSegmenter(seg GraphemeSegmenter) {
	if seg != nil {
		lyl.segmenter = seg
		lyl.plannedPage = nil
	}
}

// WithGraphemeSegmenter returns a TextBox Option that configures a custom GraphemeSegmenter
// when LetterByLetterAnimation is active (or registers a LetterByLetterAnimation with seg).
func WithGraphemeSegmenter(seg GraphemeSegmenter) Option {
	return graphemeSegmenterOption{seg: seg}
}

type graphemeSegmenterOption struct {
	seg GraphemeSegmenter
}

func (o graphemeSegmenterOption) apply(box *TextBox) {
	if o.seg == nil {
		return
	}
	if lyl, ok := box.animation.(*LetterByLetterAnimation); ok {
		lyl.SetSegmenter(o.seg)
		return
	}
	anim := NewLetterByLetterAnimation()
	anim.SetSegmenter(o.seg)
	anim.apply(box)
}

// TotalSteps returns the total number of grapheme/object reveal steps for the active page.
func (lyl *LetterByLetterAnimation) TotalSteps() int {
	lyl.ensureRevealPlan()
	return len(lyl.steps)
}

// CurrentStep returns the number of reveal steps currently visible on the active page.
func (lyl *LetterByLetterAnimation) CurrentStep() int {
	return lyl.step
}

// IsComplete reports whether all reveal steps for the active page have been revealed.
func (lyl *LetterByLetterAnimation) IsComplete() bool {
	if lyl.page == nil {
		return false
	}
	lyl.ensureRevealPlan()
	return lyl.step >= len(lyl.steps)
}

// Seek jumps deterministically to a specific reveal step on the active page (clamped to [0, TotalSteps()]).
func (lyl *LetterByLetterAnimation) Seek(step int) {
	lyl.ensureRevealPlan()
	if step < 0 {
		step = 0
	}
	if step > len(lyl.steps) {
		step = len(lyl.steps)
	}
	lyl.step = step
}

// Skip reveals the remainder of the active page immediately.
func (lyl *LetterByLetterAnimation) Skip() {
	lyl.Complete()
}

// Complete reveals all steps on the active page immediately.
func (lyl *LetterByLetterAnimation) Complete() {
	lyl.ensureRevealPlan()
	lyl.step = len(lyl.steps)
}

// Reset resets reveal progress back to step 0.
func (lyl *LetterByLetterAnimation) Reset() {
	lyl.step = 0
	lyl.boxNumber = 0
	lyl.letterNumber = 0
}

func (lyl *LetterByLetterAnimation) ensureRevealPlan() {
	if lyl.page != nil && lyl.plannedPage != lyl.page {
		lyl.steps = buildPageRevealSteps(lyl.page, lyl.segmenter)
		lyl.plannedPage = lyl.page
	}
}

func (lyl *LetterByLetterAnimation) drawStep(target wordwrap.Image) (finished bool, userInputAccepted bool, waitTime time.Duration, err error) {
	if lyl.layout == nil {
		lyl.layout, lyl.page, err = lyl.tb.getNextPage(target.Bounds())
		if err != nil {
			return
		}
		if lyl.layout == nil || lyl.page == nil {
			finished = true
			waitTime = -1
			return
		}
		lyl.step = 0
		lyl.plannedPage = nil
	}

	lyl.ensureRevealPlan()
	total := len(lyl.steps)

	var opts []wordwrap.DrawOption
	if lyl.step < total {
		if lyl.step == 0 {
			opts = append(opts, wordwrap.BoxDrawMap(func(box wordwrap.Box, _ *wordwrap.DrawConfig, _ *wordwrap.BoxPositionStats) wordwrap.Box {
				return nil
			}))
		} else {
			cur := lyl.steps[lyl.step-1]
			opts = append(opts, wordwrap.BoxDrawMap(func(box wordwrap.Box, _ *wordwrap.DrawConfig, stats *wordwrap.BoxPositionStats) wordwrap.Box {
				if stats.PageBoxOffset < cur.targetBoxOffset {
					return box
				}
				if stats.PageBoxOffset == cur.targetBoxOffset {
					if box.TextValue() == "" || cur.prefixInBox == box.TextValue() {
						return box
					}
					if cur.prefixInBox == "" {
						return nil
					}
					b, _ := wordwrap.NewSimpleTextBox(box.FontDrawer(), cur.prefixInBox)
					return b
				}
				return nil
			}))
		}
	}

	var done bool
	done, err = lyl.tb.drawPage(target, lyl.layout, lyl.page, opts...)
	if err != nil {
		return
	}

	if lyl.step >= total {
		finished = done
		userInputAccepted = true
		lyl.layout = nil
		lyl.page = nil
		lyl.plannedPage = nil
		lyl.steps = nil
		lyl.step = 0
		lyl.boxNumber = 0
		lyl.letterNumber = 0
		waitTime = -1
	} else {
		lyl.step++
		if lyl.WaitTimeFunc != nil {
			waitTime = lyl.WaitTimeFunc(lyl)
		} else {
			waitTime = time.Second / 10
		}
	}
	return
}
