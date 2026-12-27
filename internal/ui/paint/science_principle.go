package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/domain/science"
	"luminarium/internal/ui/theme"
)

// Principle draws one principle: its drawing, its formula where it has one, its words and where it
// leads (FR-061, FR-062). Says is what came of asking for its article.
func (p *Painter) Principle(h worded.Head, of application.PrinciplePage, says string) atlas.Drawn {
	s := p.head(h)
	at := p.g.Science
	told := make([]string, len(of.Told))
	for i, t := range of.Told {
		told[i] = atlas.Legible(t, p.has)
	}
	switch foot := s.Over(of.Also, at.Leads); {
	case of.Total != nil:
		s.totalReflection(of, told, foot)
	case of.Formula != nil:
		s.principleDrawing(of.ID, at.Drawing)
		s.principleWithFormula(of.Formula, told, foot)
	default:
		s.principleDrawing(of.ID, at.Alone)
		flow := at.Told
		flow.Foot = foot
		s.principleTold(told, flow)
	}
	s.LeadOn(of.Also, at.Leads, FollowPrinciple)
	var own []atlas.Button
	if of.Try != "" {
		own = []atlas.Button{{Label: of.Try, Act: TryIt}}
	}
	s.Footed(own, of.Article, says)
	return s.Finish(h)
}

// principleDrawing shows the drawing of a principle on a card.
func (s *sheet) principleDrawing(id string, r image.Rectangle) {
	const inside, most = 30, 5
	s.Card(r)
	s.principleSketched(id, r.Inset(inside), most)
}

// principleTold writes sentences as large as all of them have room; where the smallest type has none for all,
// as many of the first as it has.
func (s *sheet) principleTold(of []string, flow atlas.Flow) {
	n := len(of)
	for n > 1 && s.FlowEnd([]atlas.Said{{Words: strings.Join(of[:n], " ")}}, flow, atlas.AxisPx) > flow.Foot {
		n--
	}
	s.Flowed([]atlas.Said{{Words: strings.Join(of[:n], " ")}}, flow, atlas.FigurePx, atlas.AxisPx)
}

// principleWithFormula writes a formula beside the drawing with what its letters are under it, then the words
// under both. A formula too long for that stands under the drawing, across the page.
func (s *sheet) principleWithFormula(of *application.FormulaPage, told []string, foot int) {
	const under, across, usual = 54, 170, 50
	at := s.g.Science
	x, w := s.g.Across()
	letters, end := at.Letters, at.Drawing.Max.Y
	if s.formulaDrawn(of.Of, image.Point{}, usual, false) <= at.Formula.Dx() {
		s.formulaIn(of.Of, at.Formula)
	} else {
		letters.TitleY = at.Formula.Min.Y + usual
		end += across
		s.formulaIn(of.Of, image.Rect(x, at.Drawing.Max.Y, x+w, end))
	}
	end = max(end, s.formulaLetters(of, letters, atlas.KeyPx, true))
	s.principleTold(told, atlas.Flow{Beside: atlas.Column{X: x, Room: w, TitleY: end + under}, Foot: foot})
}

// formulaLetters writes what each letter of a formula is, with its unit where they are told; it answers
// where the line under the last one is.
func (s *sheet) formulaLetters(of *application.FormulaPage, at atlas.Column, px int, draws bool) (end int) {
	const (
		signPx, side, names      = 48, 8, 100
		up, down, after, thinTwo = 2, 14, 46, 2
		most                     = 4
	)
	y, wide := at.TitleY, names
	for _, l := range of.Letters { // room for the widest letter
		wide = max(wide, s.formulaDrawn(l.Letter, image.Point{}, signPx, false)+side+side+side)
	}
	for _, l := range of.Letters {
		words := l.Means
		if of.Units && l.Unit != "" {
			words += ": " + l.Unit
		}
		room := at.Room - wide
		lines := s.Broken(words, room, px, canvas.Sans)
		if draws {
			s.formulaDrawn(l.Letter, image.Pt(at.X+side, y), signPx, true)
			for i, line := range lines {
				s.Label(line, image.Pt(at.X+wide, y-up+i*formulaLine(px)), room, px, canvas.Sans, canvas.Start)
			}
			if len(lines) > most {
				s.Cut = append(s.Cut, words)
			}
		}
		end = y - up + (len(lines)-1)*formulaLine(px) + down + up
		if draws {
			s.Fill(image.Rect(at.X, end, at.X+at.Room, end+thinTwo), theme.Rule)
		}
		y = end + after
	}
	return end
}

// formulaLine is from one line of a meaning to the next.
func formulaLine(px int) int { return px * 7 / 6 }

// Shares of a formula's size: how much smaller what is lowered is and how far down, where the line
// of a fraction is, what is over and under it and the air beside it.
const (
	underSize, underDown = .6, .2
	barUp, barThick      = .34, .08
	overUp, belowDown    = .6, .58
	overLowered          = .16
	barAir               = .16
)

// formulaDrawn writes the pieces of a formula from a place on; it answers how wide they are.
func (s *sheet) formulaDrawn(of []science.Part, at image.Point, px int, draws bool) int {
	size := func(share float64) int { return int(share * float64(px)) }
	say := func(words string, at image.Point, px int) int {
		if draws {
			s.Say(words, at, px, canvas.SerifBold, theme.Black, canvas.Start)
		}
		return s.WidthOf(words, px, canvas.SerifBold)
	}
	from := at.X
	for _, p := range of {
		if len(p.Up) == 0 {
			at.X += say(p.Text, at, px)
			if p.Under != "" {
				at.X += say(p.Under, at.Add(image.Pt(1, size(underDown))), size(underSize)) + 1
			}
			continue
		}
		up, down := s.formulaDrawn(p.Up, at, px, false), s.formulaDrawn(p.Down, at, px, false)
		wide := max(up, down) + size(barAir)
		rise := size(overUp)
		for _, q := range p.Up {
			if q.Under != "" {
				rise = size(overUp + overLowered)
			}
		}
		mid := at.X + size(barAir)/2 + wide/2
		s.formulaDrawn(p.Up, image.Pt(mid-up/2, at.Y-rise), px, draws)
		s.formulaDrawn(p.Down, image.Pt(mid-down/2, at.Y+size(belowDown)), px, draws)
		if y := at.Y - size(barUp); draws {
			s.Fill(image.Rect(mid-wide/2, y-size(barThick)/2, mid+wide/2, y+size(barThick)/2), theme.Black)
		}
		at.X += wide + size(barAir)
	}
	return at.X - from
}

// formulaIn writes a formula in the middle of its room, as large as it goes.
func (s *sheet) formulaIn(of []science.Part, r image.Rectangle) {
	const most, least, drop = 76, 38, .3
	px := most
	for px > least && s.formulaDrawn(of, image.Point{}, px, false) > r.Dx() {
		px--
	}
	wide := s.formulaDrawn(of, image.Point{}, px, false)
	if wide > r.Dx() {
		s.Cut = append(s.Cut, "a formula by "+of[0].Text)
	}
	s.formulaDrawn(of, image.Pt(r.Min.X+(r.Dx()-wide)/2, r.Min.Y+r.Dy()/2+int(drop*float64(px))), px, true)
}
