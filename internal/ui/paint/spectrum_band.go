package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/ui/theme"
)

// Band draws one band of the spectrum; says is what came of asking for its article (FR-032, FR-033).
func (p *Painter) Band(h worded.Head, of application.BandPage, says string) atlas.Drawn {
	s := p.head(h)
	at := p.g.Spectrum.Band
	also := of.Also
	for len(also) > of.Must && s.Over(also, at.Leads) < s.Over(also[:max(1, of.Must)], at.Leads) { // the arrows go to the bands beside it as well
		also = also[:len(also)-1]
	}
	foot := s.Over(also, at.Leads)
	c := bandColumn{sheet: s}
	fit := func() bool {
		for c.px = at.Px; c.px > atlas.AxisPx && s.bandColumns(of, c) > foot; {
			c.px--
		}
		return s.bandColumns(of, c) <= foot
	}
	if !fit() && of.Face != nil { // how it was found is told by who found it as well
		of.Found = ""
		if !fit() {
			const quarter = 4
			c.less = at.Portrait.Dy() / quarter
			fit()
		}
	}
	c.draws = true
	if s.bandColumns(of, c) > foot {
		s.Cut = append(s.Cut, of.Is)
	}
	if of.Face != nil {
		p.bandFace(s, of.Face, c.less)
	}
	s.LeadOn(also, at.Leads, FollowBand)
	s.Footed(nil, of.Article, says)
	return s.Finish(h)
}

// bandFace shows a portrait over whose it is, so much less tall than there is room for.
func (p *Painter) bandFace(s *sheet, of *application.Face, less int) {
	r := p.g.Spectrum.Band.Portrait
	r.Max.Y -= less
	lines, frame := s.bandFaced(of, less)
	s.Card(frame)
	s.Photographs(p.photographs, true, false, atlas.Shown{Key: of.Key, Held: true, Box: r})
	x, y := frame.Min.X+frame.Dx()/2, r.Max.Y+faceDown
	for i, l := range lines {
		s.Label(l, image.Pt(x, y+i*faceStep), frame.Dx()-faceInside, atlas.LeastPx, canvas.Sans, canvas.Middle)
	}
}

// The lines under a portrait: how far down the first is, from one to the next, what is under the
// last, what they leave at the sides and how many have room.
const faceDown, faceStep, faceUnder, faceInside, faceLines = 28, 35, 14, 10, 3

// bandFaced are the lines under a portrait with the frame round both: who it is, what they did (when,
// where that has no room) and whether it was imagined.
func (s *sheet) bandFaced(of *application.Face, less int) (lines []string, frame image.Rectangle) {
	at := s.g.Spectrum.Band
	room := at.Frame.Dx() - faceInside
	lines = s.Broken(of.Name, room, atlas.LeastPx, canvas.Sans)
	left := faceLines - len(lines)
	if of.Later != "" {
		left--
	}
	if of.What != "" {
		did := s.Broken(of.What+", "+of.When, room, atlas.LeastPx, canvas.Sans)
		if len(did) > left {
			did = []string{of.When}
		}
		lines = append(lines, did[:min(left, len(did))]...)
	}
	if of.Later != "" {
		lines = append(lines, of.Later)
	}
	frame = at.Frame
	frame.Max.Y = at.Portrait.Max.Y - less + faceDown + (len(lines)-1)*faceStep + faceUnder
	return lines, frame
}

// bandColumn writes what stands under each other in a size of its sentences. One that does not draw only
// tells how far down it would reach.
type bandColumn struct {
	*sheet
	px    int
	less  int // what the portrait gives up of its height
	draws bool
}

// bandLine is from one line of a size to the next.
func bandLine(px int) int { return px * 6 / 5 }

// words writes a passage; it answers the baseline after its last line.
func (c bandColumn) words(words string, at image.Point, room, px int) int {
	lines := c.Broken(words, room, px, canvas.Sans)
	if c.draws {
		for i, l := range lines {
			c.Label(l, image.Pt(at.X, at.Y+i*bandLine(px)), room, px, canvas.Sans, canvas.Start)
		}
	}
	return at.Y + len(lines)*bandLine(px)
}

// bar writes a heading from y on; it answers where it ends.
func (c bandColumn) bar(x, y, w int, title string) int {
	r := image.Rect(x, y, x+w, y+atlas.HeadBar)
	if c.draws {
		c.Barred(r, title)
	}
	return r.Max.Y
}

// small is the size of the sentences about what serves a band and what harm it does.
func (c bandColumn) small() int { return max(atlas.AxisPx, c.px-2) }

// bandColumns writes the sentences and the chart of a page; it answers how far down the lowest of its
// columns reaches.
func (s *sheet) bandColumns(of application.BandPage, c bandColumn) int {
	const under, afterTold, afterChart, afterServes, besideLeads = 12, 20, 10, 14, 44
	at := s.g.Spectrum.Band
	flow, said, least := atlas.Flow{Beside: at.Whole}, []atlas.Said{{Words: of.Is}}, 0
	if of.Face != nil {
		_, frame := s.bandFaced(of.Face, c.less)
		flow, least = at.Told, frame.Max.Y
		flow.Turn = least
	}
	if of.Found != "" && (!s.g.Wide() || of.Face == nil) {
		said = append(said, atlas.Said{Words: of.Found})
	}
	flow.Foot = s.g.Height
	end := s.FlowEnd(said, flow, c.px)
	if c.draws {
		s.Flowed(said, flow, c.px, c.px)
	}
	told := max(end, least) + afterTold
	if s.g.Wide() {
		left := c.harm(of, at.Harm, c.chart(of.Borders, at.Chart, at.Chart.Top)+afterChart)
		return max(left, c.serves(of, at.Serves, told-afterTold+under)-besideLeads) // only the left one stands over "See also"
	}
	y := c.chart(of.Borders, at.Chart, told)
	y = c.serves(of, at.Serves, y)
	return c.harm(of, at.Serves, y+afterServes)
}

// serves writes what gives a band, what detects it and what it is used for, a word to the left and a
// sentence to the right of each.
func (c bandColumn) serves(of application.BandPage, at atlas.Column, y int) int {
	const label, down, rule = 266, 14, 2
	rows := of.Serves
	px := c.small()
	ruled := func() {
		if c.draws {
			c.Fill(image.Rect(at.X, y, at.X+at.Room, y+rule), theme.Rule)
		}
	}
	for ruled(); len(rows) > 0; rows = rows[1:] {
		y += bandLine(px)
		if c.draws {
			c.Shrunk(rows[0].Label, image.Pt(at.X+rule+rule, y), label, canvas.SansBold, canvas.Start, px, atlas.LeastPx)
		}
		if rows[0].Label == application.DetectedBy {
			y = c.finders(of.FoundBy, image.Pt(at.X+label, y), at.Room-label)
			ruled()
			continue
		}
		y = c.words(rows[0].Value, image.Pt(at.X+label, y), at.Room-label, px) - bandLine(px) + down
		ruled()
	}
	return y
}

// finders draws the detectors that serve a band as ways to them, beside a label with its baseline at y;
// it answers where they end. More than have room give way to the list of all.
func (c bandColumn) finders(names []string, at image.Point, room int) int {
	const tall, apart, up, under, inTall, inWide = 56, 8, 42, 8, 2, 3
	rows := inTall
	if c.g.Wide() {
		rows = inWide
	}
	most := at.Y - up + rows*(tall+apart)
	shown := names
	places := c.linked(shown, at.X, at.Y-up, room, tall, apart)
	for places[len(places)-1].Max.Y > most {
		names = names[:len(names)-1]
		shown = append(names[:len(names):len(names)], "All detectors")
		places = c.linked(shown, at.X, at.Y-up, room, tall, apart)
	}
	if c.draws {
		for i, r := range places {
			if i == len(names) {
				c.Linked(r, shown[i], AllFinders, 0)
			} else {
				c.Linked(r, shown[i], FollowFinder, i)
			}
		}
	}
	return places[len(places)-1].Max.Y + under
}

// harm writes what harm a band may do.
func (c bandColumn) harm(of application.BandPage, at atlas.Column, y int) int {
	const heading, down, inside, under = "Harm", 46, 4, 12
	y = c.bar(at.X, y, at.Room, heading)
	px := c.small()
	return c.words(strings.TrimSpace(of.Limits+" "+of.Harm), image.Pt(at.X+inside, y+down), at.Room-inside-inside, px) - bandLine(px) + under
}
