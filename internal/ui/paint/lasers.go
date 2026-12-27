package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/theme"
)

// What the pages of the masers and lasers ask for: a family by its place, the story, the principle and
// how the first laser works; on a family's page one of its links and how it works.
const (
	LasersSee = LasersActs + iota
	LasersStory
	LasersPrinciple
	LasersRuby
	LasersFollow
	LasersWorks
)

// Lasers draws the pages of the masers and lasers. says is what came of asking for an article.
func (p *Painter) Lasers(h worded.Head, of application.LasersPage, says string) atlas.Drawn {
	s := p.head(h)
	if of.One != nil {
		p.laserPage(s, *of.One, of.Hues)
		var own []atlas.Button
		if of.One.Works {
			own = append(own, atlas.Button{Label: "How it works", Act: LasersWorks})
		}
		s.Footed(own, of.One.Reads, says)
		return s.Finish(h)
	}
	g := p.g.Lasers.All
	s.Barred(g.Words, "What the words stand for")
	s.laserLetters(of.Words)
	s.Para(strings.Join(of.Told, " "), image.Pt(g.Told.X, g.Told.TitleY), g.Told.Room, g.ToldLines, g.ToldPx, g.ToldStep)
	s.laserStory(of)
	s.Barred(g.Families, "The families")
	for i, t := range of.Tiles {
		s.laserTile(t, g.Tiles[i], of)
		s.Spot(g.Tiles[i], LasersSee, i)
	}
	const notePx, step = 34, 41
	s.Para(of.Note, image.Pt(g.Note.X, g.Note.TitleY), g.Note.Room, g.NoteLines, notePx, step)
	s.Pressed(p.g.Along(2), atlas.Button{Label: "Stimulated emission", Act: LasersPrinciple}, atlas.Button{Label: "How a ruby laser works", Act: LasersRuby})
	return s.Finish(h)
}

// laserLetters draws the letters of both names with the word that each stands for. The first two share
// the first place.
func (s *sheet) laserLetters(of []application.LaserLetter) {
	const letterPx, wordPx, edge, air, inside, toWord, share = 68, 38, 4, 14, 24, 108, 54
	g := s.g.Lasers.All
	fills := []string{"00ffff", "ffff00"}
	for i, l := range of[:len(fills)] {
		r := g.Letters[0]
		half := r.Dy() / len(fills)
		r.Min.Y, r.Max.Y = r.Min.Y+i*half, r.Min.Y+(i+1)*half
		s.Panel(r, 0, edge, theme.Named(fills[i]), theme.Black)
		mid := r.Min.Y + r.Dy()/2
		s.Say(l.Letter, image.Pt(r.Min.X+inside, mid+screens.LabelDrop(letterPx)), letterPx, canvas.SerifBold, theme.Black, canvas.Start)
		s.Shrunk(l.Word, image.Pt(r.Min.X+toWord, mid+screens.LabelDrop(wordPx)), r.Dx()-toWord-air, canvas.SansBold, canvas.Start, wordPx, atlas.LeastPx)
	}
	for i, l := range of[len(fills):] {
		r := g.Letters[i+1]
		s.Panel(r, 0, edge, theme.White, theme.Black)
		at := image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()*share/hundred)
		s.Say(l.Letter, at, letterPx, canvas.SerifBold, theme.Black, canvas.Middle)
		s.Shrunk(l.Word, image.Pt(at.X, r.Max.Y-inside), r.Dx()-2*air, canvas.SansBold, canvas.Middle, wordPx, atlas.LeastPx)
	}
}

// laserStory is the way to the story of all of them: its name with how many moments it has beside it.
// On a tall page they stand under it.
func (s *sheet) laserStory(of application.LasersPage) {
	const namePx, stepsPx, inside, apart, sign, reach, thick, up = 42, 36, 24, 36, 34, 18, 6, 22
	r := s.g.Lasers.All.Story
	s.Card(r)
	mid, x, room := r.Min.Y+r.Dy()/2, r.Min.X+inside, r.Dx()-inside-sign-reach-inside
	if s.g.Wide() {
		end := s.Say(of.Story, image.Pt(x, mid+screens.LabelDrop(namePx)), namePx, canvas.SansBold, theme.Black, canvas.Start)
		s.Label(of.Steps, image.Pt(end+apart, mid+screens.LabelDrop(stepsPx)), x+room-end-apart, stepsPx, canvas.Sans, canvas.Start)
	} else {
		s.Label(of.Story, image.Pt(x, mid-up+screens.LabelDrop(namePx)), room, namePx, canvas.SansBold, canvas.Start)
		s.Label(of.Steps, image.Pt(x, mid+up+screens.LabelDrop(namePx)), room, stepsPx, canvas.Sans, canvas.Start)
	}
	tip := [2]float64{float64(r.Max.X - sign/2), float64(mid)}
	screens.Strokes(s.Canvas, theme.Black, thick, points{{tip[0] - reach, tip[1] - reach}, tip, {tip[0] - reach, tip[1] + reach}})
	s.Spot(r, LasersStory, 0)
}

// laserTile is a family: its name on one line or on two, its wavelength and where that lies.
func (s *sheet) laserTile(of application.LaserTile, r image.Rectangle, page application.LasersPage) {
	const edge, inside, least, step, shownPx = 3, 14, 31, 36, 34
	g := s.g.Lasers.All
	s.Panel(r, 0, edge, theme.White, theme.Black)
	room, at := r.Dx()-2*inside, image.Pt(r.Min.X+inside, r.Min.Y+g.NameDown)
	px := s.Fitting(of.Name, room, canvas.SansBold, g.NamePx, least)
	lines := []string{of.Name}
	if s.WidthOf(of.Name, px, canvas.SansBold) > room {
		px = g.NamePx - 2
		lines = s.Broken(of.Name, room, px, canvas.SansBold)
	}
	for _, l := range lines {
		s.Label(l, at, room, px, canvas.SansBold, canvas.Start)
		at.Y += step
	}
	if !s.g.Wide() {
		const more = 6
		at.Y += more
	}
	const close = 5 // a figure may stand nearer to the edge than a name
	s.Shrunk(of.Shown, at, r.Max.X-at.X-close, canvas.Sans, canvas.Start, shownPx, atlas.LeastPx)
	const up, high = 17, 18
	line := image.Rect(r.Min.X+inside, r.Max.Y-up-high/2, r.Max.X-inside, r.Max.Y-up+high/2)
	s.laserLine(line, page.Axis, page.Hues, of.Lies)
}

// laserLine is a small axis: a line with the light that eyes see on it in its colours; a mark over it for
// each single wavelength and a bracket over each stretch.
func (s *sheet) laserLine(r image.Rectangle, axis spectrum.Axis, hues []spectrum.Hue, lies []spectrum.Axis) {
	const wide, edge, reach, tall, air, bracket, narrow = 4, 3, 9, 16, 4, 5, 8
	mid := float64(r.Min.Y+r.Max.Y) / 2
	s.Line(float64(r.Min.X), mid, float64(r.Max.X), mid, wide, theme.Black)
	x := func(m laboratory.Metres) float64 { return float64(r.Min.X) + axis.Share(m)*float64(r.Dx()) }
	s.visible(r, axis, hues, 0)
	framed(s.Canvas, image.Rect(int(x(spectrum.Seen.From)), r.Min.Y, int(x(spectrum.Seen.To)), r.Max.Y), edge)
	foot := float64(r.Min.Y - air)
	for _, a := range lies {
		from, to := x(a.From), x(a.To)
		if a.From == a.To {
			s.Polygon(points{{from, foot}, {from - reach, foot - tall}, {from + reach, foot - tall}}, theme.Black)
			continue
		}
		if to-from < narrow {
			mid := int(from+to) / 2
			s.Fill(image.Rect(mid-bracket/2, int(foot-tall), mid-bracket/2+bracket, int(foot)), theme.Black)
			continue
		}
		screens.Strokes(s.Canvas, theme.Black, bracket, points{{from, foot}, {from, foot - tall + bracket}, {to, foot - tall + bracket}, {to, foot}})
	}
}
