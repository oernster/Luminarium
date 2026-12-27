package paint

import (
	"image"
	"math"
	"slices"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/ui/theme"
)

// What stands under a drawing: its size, from line to line and up from the foot of the box.
const (
	laserNotePx   = 32
	laserNoteStep = 36
	laserNoteUp   = 20
	laserInside   = 20 // from the edge of the box
)

// laserDrawing draws the stage of a mechanism in the box of a family's page. The ruby laser has the
// names of its parts beside them; on any other they are numbered and listed under it.
func (s *sheet) laserDrawing(of application.LaserPage, r image.Rectangle) {
	s.Card(r)
	lines := s.Broken(of.Schema, r.Dx()-2*laserInside, laserNotePx, canvas.Sans)
	foot := r.Max.Y - laserNoteUp - (len(lines)-1)*laserNoteStep
	for i, l := range lines {
		s.Say(l, image.Pt(r.Min.X+r.Dx()/2, foot+i*laserNoteStep), laserNotePx, canvas.Sans, theme.Black, canvas.Middle)
	}
	room := image.Rect(r.Min.X, r.Min.Y, r.Max.X, foot-laserNoteStep)
	if levels := laserLevels(of.Stage); levels != nil {
		s.laserRuby(of.Stage, levels, room)
		return
	}
	s.laserNumbered(of.Stage, room)
}

// The levels of the atoms as the drawing of the ruby laser names them.
const (
	laserUpper = "broad upper band"
	laserWait  = "level where atoms wait"
	laserDrop  = "drop with red light"
	laserLow   = "lowest level"
)

// laserLevels is where each of those stands; nil for a drawing without all of them.
func laserLevels(of *mechanisms.Stage) map[string]float64 {
	at := map[string]float64{}
	for _, l := range of.Lines {
		at[l.Name] = l.Points[0][1]
	}
	for _, name := range []string{laserUpper, laserWait, laserDrop, laserLow} {
		if _, ok := at[name]; !ok {
			return nil
		}
	}
	return at
}

// laserRuby is the rod between its mirrors and its lamps over the levels of its atoms, which stand
// nearer to it than in the drawing of the whole mechanism.
func (s *sheet) laserRuby(of *mechanisms.Stage, levels map[string]float64, r image.Rectangle) {
	const (
		scale, left, top, lift = 8.4, 64, 20, 7.4
		boldPx, px, small      = 36, 34, 12
		mirrorUp, mirrorDown   = 25, 50.2 // the baselines over a mirror and under it
	)
	raised := *of
	raised.Lines = slices.Clone(of.Lines)
	for i, l := range raised.Lines {
		if _, level := levels[l.Name]; level && l.Style != mechanisms.Light {
			raised.Lines[i].Points = []outlines.Point{{l.Points[0][0], l.Points[0][1] - lift}, {l.Points[1][0], l.Points[1][1] - lift}}
		}
	}
	box := raised.Box()
	from := image.Pt(r.Min.X+left, r.Min.Y+top)
	at := s.stage(&raised, image.Rectangle{Min: from, Max: from.Add(image.Pt(int((box[2]-box[0])*scale), int((box[3]-box[1])*scale)))}, 1)
	say := func(x, y float64, words string, size int, a canvas.Anchor) {
		p := at(outlines.Point{x, y})
		s.Label(words, image.Pt(int(p[0]), int(p[1])), r.Max.X-int(p[0]), size, canvas.SansBold, a)
	}
	for _, v := range of.Surfaces {
		switch v.Name {
		case "flash lamp":
			for _, g := range v.Shapes {
				m := middle(mapped(g.Outline, at))
				s.Say(v.Name, image.Pt(int(m[0]), int(m[1])+screens.LabelDrop(boldPx)), boldPx, canvas.SansBold, theme.Black, canvas.Middle)
			}
		case "raised atom", "atom at rest":
			for _, g := range v.Shapes {
				s.laserAtom(middle(mapped(g.Outline, at)), v.Name == "raised atom")
			}
		case "ruby rod":
			say(48, mirrorDown, v.Name, boldPx, canvas.Middle)
		case "full mirror":
			say(8.5, mirrorUp, "full", px, canvas.Start)
			say(8.5, mirrorDown, "mirror", px, canvas.Start)
		case "mirror that lets a little through":
			say(79.6, mirrorUp, "leaky", px, canvas.Start)
			say(79.6, mirrorDown, "mirror", px, canvas.Start)
		}
	}
	const beside = 62 // of the drawing's own units
	level := func(name, words string, down int, y float64) {
		p := at(outlines.Point{beside, y - lift})
		s.Label(words, image.Pt(int(p[0]), int(p[1])+down), r.Max.X-int(p[0])-small, px, canvas.Sans, canvas.Start)
	}
	level(laserUpper, laserUpper, small, levels[laserUpper]+1)
	level(laserWait, "atoms wait here", small, levels[laserWait])
	level(laserDrop, laserDrop, small, (levels[laserWait]+levels[laserLow])/2)
	level(laserLow, laserLow, small, levels[laserLow])
	s.laserAtoms(image.Pt(r.Min.X, r.Max.Y-small))
}

// laserAtom is one of the rod or of the key: black with a white edge where it is raised, else white with
// a black one.
func (s *sheet) laserAtom(at [2]float64, raised bool) {
	const round, thin, edge = 15, 4, 6
	if raised {
		screens.Dot(s.Canvas, at, round, thin, theme.Black, theme.White)
	} else {
		screens.Dot(s.Canvas, at, round, edge, theme.White, theme.Black)
	}
}

// laserAtoms is the key of the atoms and of the light, from the baseline at.
func (s *sheet) laserAtoms(at image.Point) {
	const px, first, up, toWords, apart, wave, swing, turns, width = 34, 44, 12, 26, 50, 110, 9, 3, 5
	y := float64(at.Y - up)
	x := at.X + first
	s.laserAtom([2]float64{float64(x), y}, true)
	x = s.Say("raised atom", image.Pt(x+toWords, at.Y), px, canvas.Sans, theme.Black, canvas.Start) + apart
	s.laserAtom([2]float64{float64(x), y}, false)
	x = s.Say("atom at rest", image.Pt(x+toWords, at.Y), px, canvas.Sans, theme.Black, canvas.Start) + apart - toWords/2
	photon(s.Canvas, [2]float64{float64(x), y}, [2]float64{float64(x + wave), y}, width, swing, turns, theme.Black)
	s.Say("red light", image.Pt(x+wave+up, at.Y), px, canvas.Sans, theme.Black, canvas.Start)
}

// laserNumbered draws a stage with a number at each part that it names and the names under it.
func (s *sheet) laserNumbered(of *mechanisms.Stage, r image.Rectangle) {
	const px, step, aside, down, reach, toName, apart = 34, 41, 40, 30, 20, 38, 30
	type part struct {
		name  string
		at    outlines.Point
		right bool // the side its number stands on, where it is smaller than that
	}
	var parts []part
	named := func(name string) bool {
		return slices.ContainsFunc(parts, func(p part) bool { return p.name == name })
	}
	for _, l := range of.Labels {
		parts = append(parts, part{l.Words, l.To, l.Right})
	}
	for _, v := range of.Surfaces {
		if !named(v.Name) {
			parts = append(parts, part{v.Name, outlines.Point(middle(mapped(v.Shapes[0].Outline, func(q outlines.Point) [2]float64 { return q }))), true})
		}
	}
	list := len(parts) * step
	at := s.stage(of, image.Rect(r.Min.X+aside, r.Min.Y+down, r.Max.X-aside, r.Max.Y-list-apart), 1)
	number := func(p image.Point, n int) {
		const numberPx, edge = 30, 3
		s.Disc(float64(p.X), float64(p.Y), reach, theme.Black)
		s.Disc(float64(p.X), float64(p.Y), reach-edge, theme.White)
		s.Say(string(rune('0'+n)), p.Add(image.Pt(0, screens.LabelDrop(numberPx))), numberPx, canvas.SansBold, theme.Black, canvas.Middle)
	}
	for i, p := range parts {
		on := at(p.at)
		if s.laserSmall(of, p.name, at, 2*reach) {
			if on[0] += reach; !p.right {
				on[0] -= 2 * reach
			}
		}
		number(image.Pt(int(on[0]), int(on[1])), i+1)
		row := image.Pt(r.Min.X+aside+reach, r.Max.Y-list+i*step+step/2)
		number(row, i+1)
		s.Label(p.name, image.Pt(row.X+toName, row.Y+screens.LabelDrop(px)), r.Max.X-row.X-toName-aside, px, canvas.Sans, canvas.Start)
	}
}

// laserSmall reports whether a part of a drawing is less wide than so many pixels; a line always is.
func (s *sheet) laserSmall(of *mechanisms.Stage, name string, at func(outlines.Point) [2]float64, than float64) bool {
	for _, v := range of.Surfaces {
		if v.Name != name {
			continue
		}
		least, most := math.Inf(1), math.Inf(-1)
		for _, q := range v.Shapes[0].Outline {
			x := at(q)[0]
			least, most = min(least, x), max(most, x)
		}
		return most-least < than
	}
	return true
}
