package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/theme"
)

// cards draws the experiments to choose from, each with a small drawing and what it answers
// (FR-070).
func (s *sheet) cards(of application.LaboratoryPage) {
	const (
		aside, down, inside, tall = 26, 22, 12, 230
		foot, nameUp, namesPx     = 206, 116, 48 // foot is what the words take
		oneUp, twoUp, askStep     = 56, 68, 42   // the first line of what is asked, alone and over a second
	)
	for i, card := range of.Cards {
		r := s.g.Laboratory.Cards[i]
		s.Card(r)
		asks, askUp := s.Broken(card.Asks, r.Dx()-inside-inside, atlas.AxisPx, canvas.Sans), oneUp
		if len(asks) > 1 {
			askUp = twoUp
		}
		spare := max(0, r.Dy()-foot-tall) / 2
		s.card(image.Rect(r.Min.X+aside, r.Min.Y+down+spare, r.Max.X-aside, r.Max.Y-foot+down-spare), card.View, of.Tiles)
		middle, room := (r.Min.X+r.Max.X)/2, r.Dx()-inside-inside
		s.Shrunk(card.Name, image.Pt(middle, r.Max.Y-nameUp), room, canvas.SansBold, canvas.Middle, namesPx, atlas.LongPx)
		for k, l := range asks {
			s.Label(l, image.Pt(middle, r.Max.Y-askUp+k*askStep), room, atlas.AxisPx, canvas.Sans, canvas.Middle)
		}
		s.Spot(r, SeeExperiment, int(card.View))
	}
	const wordsIn, manyDown, eachDown, eachStep, most = 14, 48, 104, 47, 6
	r := s.g.Laboratory.Words
	s.Label(of.Many, r.Min.Add(image.Pt(wordsIn, manyDown)), r.Dx()-wordsIn, atlas.LongPx, canvas.SansBold, canvas.Start)
	s.Para(of.Each, r.Min.Add(image.Pt(wordsIn, eachDown)), r.Dx()-wordsIn, most, atlas.AsidePx, eachStep)
}

func (s *sheet) card(r image.Rectangle, v application.LaboratoryView, of application.CardDrawings) {
	switch v {
	case application.OnePhoton:
		s.photonCard(r, of)
	case application.GlowingBody:
		s.bodyCard(r, of)
	case application.Refraction:
		s.laboratoryTile(r, of.Border)
	case application.TheMatrix:
		s.matrixCard(r, of.Glyphs)
	case application.OnASurface:
		s.surfaceCard(r)
	case application.DisplaySize:
		s.sizeCard(r)
	case application.OneSlit:
		s.slitsCard(r, of.Slits, of.Reach)
	case application.Polarisers:
		s.polarisersCard(r, of.Turn)
	case application.Fibre:
		s.component(opticFibre, r)
	case application.LEDColour:
		s.ledCard(r, of.LED)
	case application.Modes:
		s.resonatorCard(r, of.Halves)
	}
}

// photonCard shows a wave over its place among the colours.
func (s *sheet) photonCard(r image.Rectangle, of application.CardDrawings) {
	const (
		from, stripY, stripTall = .04, .62, .26 // of the width and the height
		waveY, waveTall, long   = .26, .15, .68
		turns, before, width    = 5, .3, 9
		out, head, edge         = 62, 34, 3
		up, wide, tall          = .02, 20, .12
	)
	w, h := float64(r.Dx()), float64(r.Dy())
	x, y := float64(r.Min.X), float64(r.Min.Y)
	strip := image.Rect(int(x+from*w), int(y+stripY*h), int(x+(1-from)*w), int(y+(stripY+stripTall)*h))
	s.visible(strip, spectrum.Seen, of.Hues, edge)
	at := float64(strip.Min.X) + spectrum.Seen.Share(of.Photon)*float64(strip.Dx())
	start := math.Max(x, at-before*long*w)
	end := [2]float64{start + long*w, y + waveY*h}
	screens.Strokes(s.Canvas, theme.Wave, width, waving([2]float64{start, end[1]}, end, waveTall*h, turns))
	pointed(s.Canvas, end, [2]float64{end[0] + out, end[1]}, width, head, theme.Wave)
	tip := float64(strip.Min.Y) - up*h
	s.Polygon(points{{at, tip}, {at - wide, tip - tall*h}, {at + wide, tip - tall*h}}, theme.Black)
}

// bodyCard shows the curve of a hot body with what eyes see of it, over that of a cooler one.
func (s *sheet) bodyCard(r image.Rectangle, of application.CardDrawings) {
	const foot, headroom, line, other, edge = 6, 24, 9, 6, 5
	hot := of.Glow[0]
	reach, top := hot.Points[len(hot.Points)-1][0], hot.Named[1]
	at := func(p [2]float64) [2]float64 {
		return [2]float64{float64(r.Min.X) + p[0]/reach*float64(r.Dx()), float64(r.Max.Y-foot) - p[1]/top*float64(r.Dy()-headroom)}
	}
	s.under(of.Body, at)
	for i, c := range of.Glow {
		var way points
		for _, p := range c.Points {
			way = append(way, at(p))
		}
		if i == 0 {
			s.stroke(way, line)
		} else {
			s.Dashed(way, other, screens.Dashes{On: 16, Off: 12}, theme.Black)
		}
	}
	x0, x1, y := float64(r.Min.X), float64(r.Max.X), float64(r.Max.Y-foot)
	s.stroke(points{{x0, float64(r.Min.Y)}, {x0, y}, {x1, y}}, edge)
}

// matrixCard shows some glyphs on a board of round lamps.
func (s *sheet) matrixCard(r image.Rectangle, glyphs []laboratory.Glyph) {
	const across, down, first, step, edge, round, dark, percent = 23, 9, 1, 7, 14, .4, .18, 100
	pitch := math.Min(float64(r.Dx()-edge-edge)/across, float64(r.Dy()-edge-edge)/down)
	x, y := float64(r.Min.X+r.Max.X)/2-pitch*across/2, float64(r.Min.Y+r.Max.Y)/2-pitch*down/2
	s.Fill(image.Rect(int(x)-edge, int(y)-edge, int(x+pitch*across)+edge, int(y+pitch*down)+edge), theme.Black)
	lit := map[[2]int]int{}
	for i, g := range glyphs {
		for _, at := range g.Lit() {
			lit[[2]int{first + step*i + at[0], first + at[1]}] = i
		}
	}
	for row := range down {
		for column := range across {
			cx, cy := x+pitch*(float64(column)+.5), y+pitch*(float64(row)+.5)
			if i, on := lit[[2]int{column, row}]; on {
				s.Disc(cx, cy, pitch*round, theme.Lamps[i%len(theme.Lamps)])
			} else {
				s.Disc(cx, cy, pitch*dark, theme.Rule)
			}
		}
	}
}

// surfaceCard shows the same light on one part of a surface and twice as far away on two.
func (s *sheet) surfaceCard(r image.Rectangle) {
	const (
		lampX, spread, reach, lamp = 74, .46, .82, 30
		near, far, line, edge, bar = .4, .8, 4, 5, 9
	)
	w := float64(r.Dx())
	at := [2]float64{float64(r.Min.X + lampX), float64(r.Min.Y+r.Max.Y) / 2}
	grow := float64(r.Dy()) * spread / (w * reach)
	edged(s.Canvas, points{at, {at[0] + w*far, at[1] - w*far*grow}, {at[0] + w*far, at[1] + w*far*grow}}, theme.Lamp, line)
	for n, k := range []float64{near, far} {
		x, half, many := at[0]+w*k, w*k*grow, n+1
		for i := range many {
			tall := 2 * half / float64(many)
			top := at[1] - half + tall*float64(i)
			fill := theme.White
			if (i+many)%2 == 0 {
				fill = theme.Rule
			}
			edged(s.Canvas, points{{x - bar, top}, {x + bar, top}, {x + bar, top + tall}, {x - bar, top + tall}}, fill, edge)
		}
	}
	s.shining(at, lamp)
}

// sizeCard shows a display of a few pixels and the angle that one of them takes up.
func (s *sheet) sizeCard(r image.Rectangle) {
	const (
		across, down, column, row = 9, 12, 8, 5
		tall, top, shape, left    = .96, .02, .75, 20
		edge, rule, line, eye     = 8, 3, 5, 15
		end                       = 30
	)
	h := float64(r.Dy()) * tall
	w := h * shape
	x, y := float64(r.Min.X+left), float64(r.Min.Y)+float64(r.Dy())*top
	s.Fill(image.Rect(int(x), int(y), int(x+w), int(y+h)), theme.White)
	for i := 1; i < across; i++ {
		s.Line(x+w*float64(i)/across, y, x+w*float64(i)/across, y+h, rule, theme.Rule)
	}
	for i := 1; i < down; i++ {
		s.Line(x, y+h*float64(i)/down, x+w, y+h*float64(i)/down, rule, theme.Rule)
	}
	framed(s.Canvas, image.Rect(int(x), int(y), int(x+w), int(y+h)), edge)
	a, b := x+w*column/across, y+h*row/down
	c, d := a+w/across, b+h/down
	edged(s.Canvas, points{{a, b}, {c, b}, {c, d}, {a, d}}, theme.Pixel, line)
	tip := [2]float64{float64(r.Max.X - end), (b + d) / 2}
	s.stroke(points{{c, b}, tip, {c, d}}, line)
	s.Disc(tip[0], tip[1], eye, theme.Black)
}
