package paint

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/ui/theme"
)

// naming is how the parts of a drawing are named: what the names take of its box on each side, more
// where a word asks for it, the longest line of one there, the size of the words and from line to line.
type naming struct {
	left, right         int
	mostLeft, mostRight int
	px, step            int
}

// toWords is from the middle of a part's number to its name.
const toWords = 40

// namedPart is the name of a part on its side: its lines, the middle of its height and how tall it is.
type namedPart struct {
	words   []string
	to      image.Point
	mid     int
	tall, n int
}

// named draws a stage in r with its parts numbered and named beside it, each name with a line to its
// part (FR-023). The numbers go down the left side, then down the right.
func (s *sheet) named(of *mechanisms.Stage, r image.Rectangle, as naming) {
	as, over := s.fitted(of, as, r.Dy())
	if over > 0 {
		s.Cut = append(s.Cut, fmt.Sprintf("the names of %q by %d px", of.Name, over))
	}
	at := s.stage(of, image.Rect(r.Min.X+as.left, r.Min.Y, r.Max.X-as.right, r.Max.Y), 1)
	n := 0
	for _, right := range []bool{false, true} {
		most := as.mostLeft
		if right {
			most = as.mostRight
		}
		var parts []namedPart
		for _, l := range of.Labels {
			if l.Right == right {
				parts = append(parts, s.partOf(l.Words, at(l.To), most, as))
			}
		}
		aired(parts, r.Dy())
		slices.SortStableFunc(parts, func(a, b namedPart) int { return cmp.Compare(a.to.Y, b.to.Y) })
		spreadNames(parts, r.Min.Y, r.Max.Y)
		long := 0
		for _, p := range parts {
			for _, l := range p.words {
				long = max(long, s.WidthOf(l, as.px, canvas.SansBold))
			}
		}
		for _, p := range parts {
			n++
			p.n = n
			s.namedPart(p, r, right, long, as)
		}
	}
}

// fitted is how the parts of a drawing are named so that the names on neither side need more than so
// much height: smaller, then on longer lines. over is what they need beyond it all the same.
func (s *sheet) fitted(of *mechanisms.Stage, as naming, room int) (fits naming, over int) {
	const wider, most = 10, 80 // the lines grow so much at a time and in all
	for grown := 0; ; {
		fits = as
		fits.mostLeft, fits.left = s.sideOf(of.Labels, false, as.mostLeft, as.left, as.px)
		fits.mostRight, fits.right = s.sideOf(of.Labels, true, as.mostRight, as.right, as.px)
		left, right := 0, 0
		for _, l := range of.Labels {
			if l.Right {
				right += s.partOf(l.Words, [2]float64{}, fits.mostRight, fits).tall
			} else {
				left += s.partOf(l.Words, [2]float64{}, fits.mostLeft, fits).tall
			}
		}
		over = max(left, right) - room
		switch {
		case over <= 0 || grown == most && as.px == atlas.LeastPx:
			return fits, over
		case as.px > atlas.LeastPx:
			as.px, as.step = as.px-1, as.step-1
		default:
			grown += wider
			as.mostLeft, as.mostRight = as.mostLeft+wider, as.mostRight+wider
		}
	}
}

// sideOf is the longest line of the names on a side, no shorter than their longest word, with what
// the side then takes of the box.
func (s *sheet) sideOf(of []mechanisms.Label, right bool, most, takes, px int) (int, int) {
	const leader = 24 // the least of a line from a name to its part
	for _, l := range of {
		if l.Right == right {
			for _, w := range strings.Fields(l.Words) {
				most = max(most, s.WidthOf(w, px, canvas.SansBold))
			}
		}
	}
	return most, max(takes, atlas.NumberReach+toWords+most+leader)
}

func (s *sheet) partOf(words string, to [2]float64, most int, as naming) namedPart {
	const least, air = 2 * atlas.NumberReach, 2
	lines := s.Broken(words, most, as.px, canvas.SansBold)
	p := image.Pt(int(to[0]), int(to[1]))
	return namedPart{words: lines, to: p, mid: p.Y, tall: max(least, len(lines)*as.step) + air}
}

// aired gives names more air between them where there is room for it.
func aired(of []namedPart, room int) {
	const most = 16
	for _, p := range of {
		room -= p.tall
	}
	for i := range of {
		of[i].tall += min(most, max(0, room)/len(of))
	}
}

// spreadNames sets names that would lie over each other apart, between top and foot.
func spreadNames(of []namedPart, top, foot int) {
	for i := range of {
		first := top
		if i > 0 {
			first = of[i-1].mid + of[i-1].tall/2
		}
		of[i].mid = max(of[i].mid, first+(of[i].tall+1)/2)
	}
	last := foot
	for i := len(of) - 1; i >= 0; i-- {
		of[i].mid = min(of[i].mid, last-(of[i].tall+1)/2)
		last = of[i].mid - of[i].tall/2
	}
}

// namedPart draws one name with its number at the edge of the box. Its line goes straight along until
// it is past the longest name of its side, so that it crosses none.
func (s *sheet) namedPart(p namedPart, r image.Rectangle, right bool, long int, as naming) {
	const (
		toLine              = 8 // from the words
		casing, wide        = 9, 3
		dot, dotEdge        = 7, 2
		ofLine, letters, up = 2, 0.36, 2 // half a letter's height by the size
	)
	x, a, along := r.Min.X+atlas.NumberReach, canvas.Start, 1
	if right {
		x, a, along = r.Max.X-atlas.NumberReach, canvas.End, -1
	}
	s.Numbered(image.Pt(x, p.mid), p.n)
	first := p.mid - (len(p.words)-1)*as.step/ofLine + int(letters*float64(as.px))
	mine := 0
	for i, l := range p.words {
		s.Say(l, image.Pt(x+along*toWords, first+i*as.step), as.px, canvas.SansBold, theme.Black, a)
		mine = max(mine, s.WidthOf(l, as.px, canvas.SansBold))
	}
	from := func(wide int) [2]float64 { return [2]float64{float64(x + along*(toWords+wide+toLine)), float64(p.mid)} }
	line := points{from(mine), from(long), {float64(p.to.X), float64(p.to.Y)}}
	screens.Strokes(s.Canvas, theme.White, casing, line)
	screens.Strokes(s.Canvas, theme.Black, wide, line)
	screens.Dot(s.Canvas, line[len(line)-1], dot+dotEdge, dotEdge, theme.Black, theme.White)
}
