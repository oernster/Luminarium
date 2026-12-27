package paint

import (
	"image"
	"image/color"
	"maps"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/ui/theme"
)

// What a tap on these pages asks for. The comment says what a Spot's At is.
const (
	SeeDetector    = DetectorsActs + iota // the detector's place among all of them
	SeeGiven                              // nothing
	FollowDetector                        // the way's place on the page
	SeeDetectors                          // nothing
)

// Detectors draws the list of the detectors with the bands that each one serves (FR-091).
func (p *Painter) Detectors(h worded.Head, of application.DetectorsPage) atlas.Drawn {
	const step, most, after, apart, heads = 48, 3, 4, 40, 46
	s := p.head(h)
	at := p.g.Detectors
	x, w := p.g.Across()
	y := s.Para(of.Lead, image.Pt(x, at.Lead.TitleY), w, most, atlas.KeyPx, step) + after
	y = s.bandKeys(of.Keys, y) + apart
	each := (len(of.Rows) + at.Halves - 1) / at.Halves
	wide := (w - apart*(at.Halves-1)) / at.Halves
	for half := range at.Halves {
		left := x + (wide+apart)*half
		s.detectorHeads(left, wide, y)
		cells := atlas.Grid(image.Rect(left, y+heads, left+wide, p.g.End()), 1, each, 0)
		for i := half * each; i < min((half+1)*each, len(of.Rows)); i++ {
			r := cells[i-half*each]
			s.detectorRow(of.Rows[i], of.Keys, r)
			s.Spot(r, SeeDetector, i)
		}
	}
	s.Pressed(p.g.Along(1), atlas.Button{Label: "What a detector gives", Act: SeeGiven})
	return s.Finish(h)
}

// bandKeys writes what the letters of the bands are; it answers the line after the last.
func (s *sheet) bandKeys(of []application.BandKey, y int) int {
	const side, up, toName, apart, step = 44, 34, 54, 34, 56
	x, w := s.g.Across()
	at := x
	for _, k := range of {
		if at+toName+s.WidthOf(k.Name, atlas.AxisPx, canvas.Sans) > x+w {
			at, y = x, y+step
		}
		s.served(image.Rect(at, y-up, at+side, y-up+side), k.Letter)
		at = s.Label(k.Name, image.Pt(at+toName, y), x+w-at-toName, atlas.AxisPx, canvas.Sans, canvas.Start) + apart
	}
	return y
}

// served is the letter of a band, white on black.
func (s *sheet) served(r image.Rectangle, letter string) {
	const down = 12
	s.Fill(r, theme.Black)
	s.Say(letter, image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2+down), atlas.AxisPx, canvas.SansBold, theme.White, canvas.Middle)
}

// The places in a row of the list, from its left and from what a detector gives.
const listInside, listGives = 14, 6

// detectorHeads names the columns of the list.
func (s *sheet) detectorHeads(x, wide, y int) {
	const down, more = 32, 40
	at := s.g.Detectors
	gives := x + wide - bandCount*at.Cell - at.Gives
	s.Label("Detector", image.Pt(x+listInside, y+down), gives-x-listInside, atlas.AxisPx, canvas.SansBold, canvas.Start)
	s.Shrunk("Used for a", image.Pt(gives+listGives, y+down), at.Gives+more, canvas.SansBold, canvas.Start, atlas.AxisPx, atlas.LeastPx)
}

// bandCount is how many bands there are.
const bandCount = 8

// detectorRow draws one line of the list.
func (s *sheet) detectorRow(of application.DetectorRow, keys []application.BandKey, r image.Rectangle) {
	const edge, thin, down, givesDown, apart = 2, 2, 14, 12, 12
	at := s.g.Detectors
	gives, middle := r.Max.X-len(keys)*at.Cell-at.Gives, (r.Min.Y+r.Max.Y)/2
	s.Shrunk(of.Name, image.Pt(r.Min.X+listInside, middle+down), gives-r.Min.X-listInside-apart, canvas.Sans, canvas.Start, atlas.KeyPx, atlas.AxisPx)
	s.Label(of.Gives, image.Pt(gives+listGives, middle+givesDown), at.Gives-listGives, atlas.AxisPx, canvas.Sans, canvas.Start)
	for i, k := range keys {
		cell := image.Rect(r.Max.X-(len(keys)-i)*at.Cell, r.Min.Y, r.Max.X-(len(keys)-i-1)*at.Cell, r.Max.Y)
		s.Panel(cell, 0, thin, theme.White, theme.Grey)
		if of.Serves[i] {
			s.served(cell.Inset(thin), k.Letter)
		}
	}
	framed(s.Canvas, r, edge)
}

// detectorSketches are the drawings by the ID of their detector.
var detectorSketches = func() map[string]detectorSketch {
	all := maps.Clone(tubeSketches)
	maps.Copy(all, chipSketches)
	return all
}()

// Detector draws one detector: how it works step by step, what its article says, its facts, the bands
// it serves, its figures and where it leads (FR-091). Says is what came of asking for the article.
func (p *Painter) Detector(h worded.Head, of application.DetectorPage, says string) atlas.Drawn {
	const over, line, cell = 18, 60, 72 // over a heading; a figure; a band
	s := p.head(h)
	x, w := p.g.Across()
	links, top := s.linksUp(of.Also, p.g.End())
	if len(of.Figures) > 0 {
		top -= over + line*len(of.Figures) + atlas.HeadBar
		s.figured(of.Figures, image.Rect(x, top, x+w, top+atlas.HeadBar), line)
	}
	top -= over + cell + atlas.HeadBar
	s.bandsServed(of.Bands, image.Rect(x, top, x+w, top+atlas.HeadBar), cell)
	s.detectorTold(of, top-over)
	s.link(links, of.Also, FollowDetector)
	s.Footed(nil, of.Article, says)
	return s.Finish(h)
}

// detectorTold draws what stands over the bands: the drawing with its steps beside it, then the
// sentences and the facts, beside it as well or under it.
func (s *sheet) detectorTold(of application.DetectorPage, foot int) {
	const under, ring, toRing, stepAir, toFacts = 52, 28, 12, 20, 66
	at := s.g.Detectors
	// The facts stand at the foot, the sentences over them.
	c := at.Steps
	if !s.g.Wide() {
		c.X, c.Room = s.g.Across()
	}
	facts := s.RecordEnd(of.Facts, atlas.Column{X: c.X, Room: c.Room}, at.Names, at.Set)
	factsAt := foot - facts + at.Set.Step
	r := at.Drawing
	if s.g.Wide() {
		r.Max.Y = min(foot, r.Min.Y+at.Most)
	} else {
		said := s.FlowEnd([]atlas.Said{{Words: joined(of.Told)}}, atlas.Flow{Beside: atlas.Column{X: c.X, Room: c.Room}, Foot: foot}, atlas.KeyPx)
		r.Max.Y = min(factsAt-toFacts-said-under, r.Min.Y+at.Most)
	}
	s.Card(r)
	const inside = 20
	draw := detectorSketches[of.ID]
	if draw == nil {
		s.Cut = append(s.Cut, "the drawing of "+of.ID)
		return
	}
	box := image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, s.keyed(of.Key, r))
	k := min(float64(box.Dx())/detectorWide, float64(box.Dy())/detectorTall)
	draw(s.Within(k, box.Min.Add(box.Size().Div(2))))

	const px, step, beside = atlas.KeyPx, 47, 74
	y := at.Steps.TitleY
	for i, words := range of.Steps {
		s.tagged([2]float64{float64(at.Steps.X + ring), float64(y - toRing)}, strconv.Itoa(i+1))
		y = s.Para(words, image.Pt(at.Steps.X+beside, y), at.Steps.Room-beside, 5, px, step) + stepAir
	}
	flow := atlas.Flow{Beside: atlas.Column{X: c.X, Room: c.Room, TitleY: r.Max.Y + under}, Foot: factsAt - toFacts}
	if s.g.Wide() {
		flow.Beside.TitleY = y + stepAir
	}
	end := s.Flowed([]atlas.Said{{Words: joined(of.Told)}}, flow, atlas.KeyPx, atlas.LeastPx)
	// They follow the sentences where there is room to spare.
	s.Record(of.Facts, atlas.Column{X: c.X, Room: c.Room, TitleY: min(factsAt, end+toFacts)}, at.Names, at.Set)
}

// joined are sentences one after another.
func joined(of []string) (all string) {
	for i, t := range of {
		if i > 0 {
			all += " "
		}
		all += t
	}
	return all
}

// bandsServed names every band under a heading, those that a detector serves white on black.
func (s *sheet) bandsServed(of []application.BandServed, head image.Rectangle, tall int) {
	const px, least, edge, gap, down, inside = 32, atlas.LeastPx, 3, 4, 12, 8
	s.Barred(head, "Bands it serves")
	face := func(on bool) canvas.Style {
		if on {
			return canvas.SansBold
		}
		return canvas.Sans
	}
	spare, size := 0, px
	for {
		spare = head.Dx()
		for _, b := range of {
			spare -= s.WidthOf(b.Name, size, face(b.On))
		}
		if spare >= len(of)*(inside+inside) || size == least {
			break
		}
		size--
	}
	x := head.Min.X
	for i, b := range of {
		wide := s.WidthOf(b.Name, size, face(b.On)) + spare/len(of)
		if i == len(of)-1 {
			wide = head.Max.X - x
		}
		r := image.Rect(x, head.Max.Y, x+wide, head.Max.Y+tall)
		ground, ink := color.Color(theme.White), theme.Black
		if b.On {
			ground, ink = theme.Black, theme.White
		}
		s.Panel(r, 0, edge, ground, theme.Black)
		if b.On && i > 0 && of[i-1].On {
			s.Fill(image.Rect(x-gap/2, r.Min.Y+edge, x+gap/2, r.Max.Y-edge), theme.White)
		}
		s.Say(b.Name, image.Pt(x+wide/2, r.Min.Y+tall/2+down), size, face(b.On), ink, canvas.Middle)
		x += wide
	}
}

// figured writes figures under a heading, each with what it holds for.
func (s *sheet) figured(of []worded.Row, head image.Rectangle, line int) {
	const down, thin, inside, apart = 44, 2, 4, 40
	// Each part starts where the widest of the one before it ends.
	at := [...]int{inside, inside, inside}
	for _, f := range of {
		at[1] = max(at[1], at[0]+s.WidthOf(f.Label, atlas.KeyPx, canvas.Sans)+apart)
	}
	at[2] = at[1]
	for _, f := range of {
		at[2] = max(at[2], at[1]+s.WidthOf(f.Value, atlas.KeyPx, canvas.SansBold)+apart)
	}
	s.Barred(head, "Figures, each with its conditions")
	for i, f := range of {
		y := head.Max.Y + line*i
		for k, part := range []struct {
			words string
			st    canvas.Style
		}{{f.Label, canvas.Sans}, {f.Value, canvas.SansBold}, {f.Note, canvas.Sans}} {
			end := head.Dx()
			if k+1 < len(at) {
				end = at[k+1]
			}
			s.Shrunk(part.words, image.Pt(head.Min.X+at[k], y+down), end-at[k], part.st, canvas.Start, atlas.KeyPx, 32)
		}
		s.Fill(image.Rect(head.Min.X, y+line-thin, head.Max.X, y+line), theme.Rule)
	}
}

// Given draws one set of numbers three ways: as they are, as shades and in false colour (FR-091).
func (p *Painter) Given(h worded.Head, of application.GivenPage) atlas.Drawn {
	const step, most = 48, 3
	s := p.head(h)
	at := p.g.Detectors
	s.Para(of.Lead, image.Pt(at.Lead.X, at.Lead.TitleY), at.Lead.Room, most, atlas.KeyPx, step)
	for i, w := range of.Ways {
		s.Label(w.Title, at.Given.Titles[i], at.Given.Words[i].Room, 42, canvas.SansBold, canvas.Start)
		s.shownAs(of, i, at.Given.Grids[i])
		c := at.Given.Words[i]
		const px, line, lines = 37, 47, 7
		y := s.Para(w.Words, image.Pt(c.X, c.TitleY), c.Room, lines, px, line)
		if i == falseColour {
			s.rangeKeys(of.Ranges, c, y)
		}
	}
	s.Pressed(p.g.Along(1), atlas.Button{Label: "All detectors", Act: SeeDetectors})
	return s.Finish(h)
}

// The three ways in their order.
const (
	asNumbers = iota
	asShades
	falseColour
)

// shownAs draws the numbers one way.
func (s *sheet) shownAs(of application.GivenPage, way int, r image.Rectangle) {
	const edge, thin, numberPx, rangePx, down = 4, 2, atlas.AppNamePx, atlas.AxisPx, 13
	cells := atlas.Grid(r, len(of.Numbers[0]), len(of.Numbers), 0)
	for i, cell := range cells {
		v := of.Numbers[i/len(of.Numbers[0])][i%len(of.Numbers[0])]
		at := image.Pt((cell.Min.X+cell.Max.X)/2, (cell.Min.Y+cell.Max.Y)/2+down)
		switch way {
		case asNumbers:
			s.Panel(cell, 0, thin, theme.White, theme.Black)
			s.Say(strconv.Itoa(v), at, numberPx, canvas.Sans, theme.Black, canvas.Middle)
		case asShades:
			s.Fill(cell, theme.Shade(float64(v)/float64(of.Most)))
		case falseColour:
			for k, part := range of.Ranges {
				if v >= part.Least && v <= part.Most {
					s.Panel(cell, 0, thin, theme.FalseColours[k], theme.Black)
					s.Say(strconv.Itoa(k+1), at, rangePx, canvas.SansBold, theme.On(theme.FalseColours[k]), canvas.Middle)
				}
			}
		}
	}
	framed(s.Canvas, r, edge)
}

// rangeKeys are the false colours with the numbers each stands for.
func (s *sheet) rangeKeys(of []application.Range, c atlas.Column, y int) {
	const across, step, wide, tall, up, down, toWords, edge = 3, 54, 48, 44, 28, 6, 62, 3
	for i, part := range of {
		x, line := c.X+i%across*c.Room/across, y+down+step*(i/across)
		r := image.Rect(x, line-up, x+wide, line-up+tall)
		s.Panel(r, 0, edge, theme.FalseColours[i], theme.Black)
		s.Say(strconv.Itoa(i+1), image.Pt(x+wide/2, line+down), atlas.AxisPx, canvas.SansBold, theme.On(theme.FalseColours[i]), canvas.Middle)
		s.Label(part.Says, image.Pt(x+toWords, line+down), c.Room/across-toWords, atlas.AxisPx, canvas.Sans, canvas.Start)
		if r.Max.Y > s.g.End() {
			s.Cut = append(s.Cut, part.Says)
		}
	}
}
