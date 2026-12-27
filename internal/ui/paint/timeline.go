package paint

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// What the pages of this subject ask for; the comment says what a Spot's At is.
const (
	LayOut         = TimelineActs + iota // ByPlace or ByEvent
	ChooseLine                           // the place of the line of time
	OpenMoment                           // the place of the moment among all
	FollowMoment                         // the place of the way on from a moment
	OpenStory                            // the place of the story
	ToStep                               // of the story showing
	OpenStoryName                        // the place of the name beside it
	OpenThisMoment                       // of the step showing
)

// What a line of time stands for: a part of the world or a sort of event.
const (
	ByPlace = iota
	ByEvent
)

// Timeline draws the lines of time over a page of the moments; a page less than nought is the one
// that has the moment last looked at (FR-045, FR-048). By place it has the years of those listed
// magnified and the ways to the stories; twelve lines by event leave no room for those.
func (p *Painter) Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn {
	s := p.head(h)
	at := s.g.Timeline.ByPlace
	if of.ByEvent {
		at = s.g.Timeline.ByEvent
	}
	place := s.Times(at, of.Times, page, ChooseLine, OpenMoment)
	s.yearsNamed(at, of)
	if !of.ByEvent {
		s.standsTwice(at, of, place)
		s.larger(of.Rows[place.From:place.To])
		for i := range of.Rows[place.From:place.To] {
			c := at.Cells[i]
			s.numbered(image.Pt(c.Min.X-layout.NumbersWide+numberReach+2, c.Min.Y+c.Dy()/2), i+1, theme.White)
		}
		s.stories(of.Stories)
	}
	s.Turning(place, atlas.Button{Label: "By place", Act: LayOut, At: ByPlace}, atlas.Button{Label: "By event", Act: LayOut, At: ByEvent})
	return s.Finish(h)
}

// yearsNamed writes the round years of the last pace, which has most of the line.
func (s *sheet) yearsNamed(at atlas.Times, of application.TimelinePage) {
	const every, air, up = 50, 150, 14 // air is what the last year needs at the end
	last, box := of.Pace[len(of.Pace)-1], at.Line.Box
	x := func(year int) int { return box.Min.X + int(of.Pace.At(year)*float64(box.Dx())) }
	for v := last.From + every; v < last.To && x(v)+air < box.Max.X; v += every {
		s.Label(strconv.Itoa(v), image.Pt(x(v), box.Min.Y-up), every+every, atlas.LeastPx, canvas.SansBold, canvas.Middle)
	}
}

// standsTwice marks a moment of two parts of the world on the second line too.
func (s *sheet) standsTwice(at atlas.Times, of application.TimelinePage, place atlas.Place) {
	const round = 13 // as on the first
	for i := place.From; i < place.To; i++ {
		if on := of.Second[i]; on >= 0 {
			r := at.Rows[on]
			s.Disced(at.Line, of.Pace, of.Rows[i].Year, r.Min.Y+r.Dy()/2, round)
		}
	}
}

// numberReach is how far a small numbered disc reaches from its middle.
const numberReach = 21

// numbered draws a number in a small disc.
func (s *sheet) numbered(at image.Point, n int, ground color.Color) {
	const edge = 4
	x, y := float64(at.X), float64(at.Y)
	s.Disc(x, y, numberReach, ground)
	s.Ring(x, y, numberReach, edge, theme.Black)
	s.Say(strconv.Itoa(n), at.Add(image.Pt(0, screens.LabelDrop(atlas.LeastPx))), atlas.LeastPx, canvas.SansBold, theme.Black, canvas.Middle)
}

// larger draws the years of the moments listed, magnified; each number leads to its year (FR-045).
func (s *sheet) larger(of []worded.Happened) {
	const (
		titlePx, line, thin, bold = 34, 4, 3, 5
		short, long, below        = 16, 22, 8 // a year's mark over the line; one that is named; both under it
		nameDown, apart, lead     = 48, 48, 4
		yearRoom                  = 110
	)
	at, years := s.g.Timeline.Larger, application.LargerYears(of)
	s.Label("Listed, larger", image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, titlePx, canvas.SansBold, canvas.Start)
	step := "One step is 1 year"
	if years.Step > 1 {
		step = fmt.Sprintf("One step is %d years", years.Step)
	}
	s.Label(step, image.Pt(at.Step.X, at.Step.TitleY), at.Step.Room, atlas.LeastPx, canvas.Sans, canvas.Start)
	box := at.Line
	x := func(year int) float64 {
		return float64(box.Min.X) + float64(year-years.From)/float64(years.To-years.From)*float64(box.Dx())
	}
	y, top := float64(box.Max.Y), float64(box.Min.Y+numberReach+1)
	s.Line(float64(box.Min.X), y, float64(box.Max.X), y, line, theme.Black)
	for v := years.From; v <= years.To; v += years.Step {
		up, wide := float64(short), float64(thin)
		if v%years.Named == 0 {
			up, wide = long, bold
			to, a := x(v), canvas.Middle
			if to+yearRoom/2 > float64(box.Max.X) {
				to, a = float64(box.Max.X), canvas.End
			}
			s.Label(strconv.Itoa(v), image.Pt(int(to), box.Max.Y+nameDown), yearRoom, atlas.LeastPx, canvas.SansBold, a)
		}
		s.Line(x(v), y-up, x(v), y+up-below, wide, theme.Black)
	}
	where := spread(of, func(m worded.Happened) float64 { return x(m.Year) }, float64(box.Min.X+numberReach), float64(box.Max.X-numberReach), apart)
	for i, m := range of {
		s.Line(where[i], top, x(m.Year), y, lead, theme.Dated)
	}
	for i := range of {
		s.numbered(image.Pt(int(math.Round(where[i])), int(top)), i+1, theme.Listed)
	}
}

// spread moves places that stand in order so far from one another that none covers the next, between
// two ends.
func spread[T any](of []T, wanted func(T) float64, low, high, apart float64) []float64 {
	out := make([]float64, len(of))
	for i, one := range of {
		if out[i] = max(wanted(one), low); i > 0 {
			out[i] = max(out[i], out[i-1]+apart)
		}
	}
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = min(out[i], high)
		high = out[i] - apart
	}
	return out
}

// asWideAs shares a row of places by how wide the names in them are.
func (s *sheet) asWideAs(names []string, row []image.Rectangle) []image.Rectangle {
	const beside = 90 // of a name in its place, the arrow included
	last := len(row) - 1
	apart, asked := row[1].Min.X-row[0].Max.X, 0
	for _, n := range names {
		asked += s.WidthOf(n, atlas.KeyPx, canvas.Sans) + beside
	}
	out, x, free := slices.Clone(row), row[0].Min.X, row[last].Max.X-row[0].Min.X-last*apart
	for i, n := range names {
		out[i].Min.X = x
		out[i].Max.X = x + (s.WidthOf(n, atlas.KeyPx, canvas.Sans)+beside)*free/asked
		x = out[i].Max.X + apart
	}
	out[last].Max.X = row[last].Max.X
	return out
}

// stories draws the ways to them (FR-046).
func (s *sheet) stories(names []string) {
	const px = 38
	at := s.g.Timeline.Stories
	if at.Bar.Empty() {
		s.Label("The four stories", image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, px, canvas.SansBold, canvas.Start)
	} else {
		s.Barred(at.Bar, "The four stories, step by step")
	}
	if at.Bar.Empty() {
		at.Ways = s.asWideAs(names, at.Ways)
	}
	for i, box := range at.Ways {
		s.Linked(box, names[i], OpenStory, i)
	}
}
