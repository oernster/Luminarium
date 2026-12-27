package paint

import (
	"fmt"
	"image"
	"slices"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/theme"
)

// laserPart is something told on a family's page: how tall it is and how it is drawn from a baseline.
type laserPart struct {
	tall int
	draw func(y int)
}

// laserHand is how large the words on a page are written: its first ones and those of its passages, with
// how much is between two lines, from one figure to the next and from one under its name.
type laserHand struct{ told, px, lead, fact, stack int }

// laserHands are they from the largest, for a wide page and for a tall one.
var (
	laserHandsWide = []laserHand{{37, 36, 7, 56, 68}, {36, 35, 7, 56, 68}, {35, 34, 7, 56, 68}, {34, 34, 5, 50, 62}}
	laserHandsTall = []laserHand{{40, 38, 7, 56, 68}, {39, 37, 7, 56, 68}, {38, 36, 7, 56, 68}, {36, 34, 7, 50, 60}, {34, 34, 5, 50, 56}}
)

// laserPage draws a family (FR-036): its picture (its words where there is none); what
// it is made of and what drives it; what harm it may do; where it lies on the axis and where it leads.
func (p *Painter) laserPage(s *sheet, of application.LaserPage, hues []spectrum.Hue) {
	g, hands := p.g.Lasers.One, laserHandsTall
	if s.g.Wide() {
		hands = laserHandsWide
	}
	told, firsts := of.Told, of.Firsts
	switch {
	case of.Stage != nil:
		s.laserDrawing(of, g.Box)
	case of.Photo != nil:
		g = p.g.Lasers.Photo
		p.laserPhotograph(s, of, g.Box)
	default:
		s.laserWords(of, g.Box, hands)
		told, firsts = nil, nil
	}
	facts := func(firsts int) []worded.Row { return slices.Concat(of.Facts, of.Firsts[:firsts]) }
	if s.g.Wide() {
		s.laserFlow(g.Beside, hands, len(told), len(firsts), func(told, firsts int, as laserHand) []laserPart {
			return slices.Concat(s.laserTold(of.Told[:told], g.Beside, as), s.laserFacts(facts(firsts), g.Beside, as),
				s.laserPassages(of, g.Beside, as), s.laserHarm(of, g.Beside, as))
		})
	} else {
		s.laserFlow(g.Beside, hands, len(told), len(firsts), func(told, firsts int, as laserHand) []laserPart {
			return slices.Concat(s.laserTold(of.Told[:told], g.Beside, as), s.laserStacked(facts(firsts), g.Beside, as))
		})
		s.laserFlow(g.Under, hands, 0, 0, func(_, _ int, as laserHand) []laserPart {
			return slices.Concat(s.laserPassages(of, g.Under, as), s.laserHarm(of, g.Under, as))
		})
	}
	s.laserAxis(of, hues)
	s.LeadOn(of.Links, g.Ways, LasersFollow)
}

// laserFlow draws parts under one another in r with as much told and as many first dates as fit, in the
// largest hand that has room for them. The last hand is a tight one: it is for what else has no room.
func (s *sheet) laserFlow(r image.Rectangle, hands []laserHand, told, firsts int, parts func(told, firsts int, as laserHand) []laserPart) {
	var last []laserPart
	tight := len(hands) - 1
	for _, some := range [][]laserHand{hands[:tight], hands[tight:]} {
		for t := told; t >= min(told, 1); t-- {
			for f := firsts; f >= 0; f-- {
				for _, as := range some {
					if last = parts(t, f, as); laserTall(last) <= r.Dy() {
						s.laserParts(last, r)
						return
					}
				}
			}
		}
	}
	s.Cut = append(s.Cut, fmt.Sprintf("what is told of a laser, %d over", laserTall(last)-r.Dy()))
	s.laserParts(last, r)
}

func laserTall(of []laserPart) (tall int) {
	for _, p := range of {
		tall += p.tall
	}
	return tall
}

func (s *sheet) laserParts(of []laserPart, r image.Rectangle) {
	y := r.Min.Y
	for _, p := range of {
		p.draw(y)
		y += p.tall
	}
}

// laserTold are the first words, as one passage.
func (s *sheet) laserTold(of []string, r image.Rectangle, as laserHand) []laserPart {
	const more, after, most = 3, 14, 20
	px, step := as.told, as.lead+more
	if len(of) == 0 {
		return nil
	}
	words := strings.Join(of, " ")
	return []laserPart{{len(s.Broken(words, r.Dx(), px, canvas.Sans))*(px+step) + after, func(y int) {
		s.Para(words, image.Pt(r.Min.X, y), r.Dx(), most, px, px+step)
	}}}
}

// laserFacts are figures, each beside its name; one with no room there stands under it, in as many lines
// as it takes.
func (s *sheet) laserFacts(of []worded.Row, r image.Rectangle, as laserHand) (parts []laserPart) {
	const px, least, rule, air = 40, 34, 18, 24
	for _, row := range of {
		left := r.Dx() - s.WidthOf(row.Label, px, canvas.Sans) - air
		if s.WidthOf(row.Value, least, canvas.SansBold) > left {
			parts = append(parts, s.laserStacked([]worded.Row{row}, r, as)...)
			continue
		}
		parts = append(parts, laserPart{as.fact, func(y int) {
			s.Say(row.Label, image.Pt(r.Min.X, y), px, canvas.Sans, theme.Black, canvas.Start)
			s.Shrunk(row.Value, image.Pt(r.Max.X, y), left, canvas.SansBold, canvas.End, px, least)
			s.Ruled(r.Min.X, r.Max.X, y+rule)
		}})
	}
	return parts
}

// laserStacked are figures under their names.
func (s *sheet) laserStacked(of []worded.Row, r image.Rectangle, as laserHand) (parts []laserPart) {
	const labelPx, px, step, rule = 36, 40, 46, 18
	for _, row := range of {
		lines := s.Broken(row.Value, r.Dx(), px, canvas.SansBold)
		parts = append(parts, laserPart{len(lines)*step + as.stack, func(y int) {
			s.Label(row.Label, image.Pt(r.Min.X, y), r.Dx(), labelPx, canvas.Sans, canvas.Start)
			for _, l := range lines {
				y += step
				s.Shrunk(l, image.Pt(r.Min.X, y), r.Dx(), canvas.SansBold, canvas.Start, px, atlas.LeastPx)
			}
			s.Ruled(r.Min.X, r.Max.X, y+rule)
		}})
	}
	return parts
}

// laserPassages are what drives a family and what it served, each beside its heading.
func (s *sheet) laserPassages(of application.LaserPage, r image.Rectangle, as laserHand) (parts []laserPart) {
	const after, most, rule = 18, 12, 18
	label := s.g.Lasers.One.Label
	px, step := as.px, as.px+as.lead
	for _, v := range of.Passages {
		lines := len(s.Broken(v.Words, r.Dx()-label, px, canvas.Sans))
		parts = append(parts, laserPart{lines*step + after, func(y int) {
			s.Label(v.Head, image.Pt(r.Min.X, y), label, px, canvas.SansBold, canvas.Start)
			end := s.Para(v.Words, image.Pt(r.Min.X+label, y), r.Dx()-label, most, px, step)
			s.Ruled(r.Min.X, r.Max.X, end-step+rule)
		}})
	}
	return parts
}

// laserHarm is the line on harm with who sets the limits, under a bar of its own (FR-037).
func (s *sheet) laserHarm(of application.LaserPage, r image.Rectangle, as laserHand) []laserPart {
	const bar, up, down, most = 52, 24, 74, 12
	px, step := as.px, as.px+as.lead
	lines := len(s.Broken(of.Harm, r.Dx(), px, canvas.Sans))
	return []laserPart{{down + (lines-1)*step, func(y int) {
		s.Barred(image.Rect(r.Min.X, y-up, r.Max.X, y-up+bar), "Harm")
		s.Para(of.Harm, image.Pt(r.Min.X, y+down), r.Dx(), most, px, step)
	}}}
}

// laserWords is a family with no picture: its words in the place of one, with when it was first made as far
// as there is room for that too. What the axis under them cannot show stands at the foot.
func (s *sheet) laserWords(of application.LaserPage, r image.Rectangle, hands []laserHand) {
	const down, px, step, most, after, larger = 32, 34, 42, 4, 30, 42
	panel := len(s.Broken(of.Panel, r.Dx(), px, canvas.Sans)) * step
	at := image.Rect(r.Min.X, r.Min.Y+down, r.Max.X, r.Max.Y-panel)
	hands = slices.Clone(hands)
	hands[0].told = larger // there is more room here than beside a picture
	s.laserFlow(at, hands, len(of.Told), len(of.Firsts), func(told, firsts int, as laserHand) (parts []laserPart) {
		for _, t := range of.Told[:told] {
			parts = append(parts, s.laserTold([]string{t}, at, as)...)
		}
		return append(parts, s.laserFacts(of.Firsts[:firsts], at, as)...)
	})
	s.Para(of.Panel, image.Pt(at.Min.X, at.Max.Y+after), at.Dx(), most, px, step)
}

// laserPhotograph shows a photograph over what is on it and whose it is.
func (p *Painter) laserPhotograph(s *sheet, of application.LaserPage, r image.Rectangle) {
	const inside, px, step, up, down, tag, on = 14, 32, 38, 10, 34, 56, 42
	s.Card(r)
	at := r.Inset(inside)
	lines := s.Broken(of.Photo.Words+" "+of.Panel, at.Dx(), px, canvas.Sans)
	at.Max.Y -= len(lines)*step + up
	for i, l := range lines {
		s.Label(l, image.Pt(at.Min.X, at.Max.Y+down+i*step), at.Dx(), px, canvas.Sans, canvas.Start)
	}
	if of.Photo.Notice != "" {
		at.Max.Y -= tag
		s.Notice(of.Photo.Notice, image.Pt(at.Min.X, at.Max.Y+on))
	}
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.Photo.Key, Held: true, Box: at})
}
