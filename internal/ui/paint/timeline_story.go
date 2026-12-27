package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// StoryStep draws a story at one of its steps: all of them in a list, what is told of the one showing
// and who it names (FR-046, FR-047). says is what came of asking for its article.
func (p *Painter) StoryStep(h worded.Head, of application.StoryPage, says string) atlas.Drawn {
	const apart = 18
	s, at := p.head(h), p.g.Timeline.Story
	n := len(of.Steps)
	names := 0
	if len(of.Names) > 0 {
		names = atlas.HeadBar + at.Names*((len(of.Names)+at.Across-1)/at.Across)
	}
	if !at.InRows {
		s.storySteps(of, at.Steps, min(at.StepMost, (at.Steps.Dy()-atlas.HeadBar)/n))
		foot := at.Told.Max.Y
		if names > 0 {
			p.storyNames(s, of, image.Rect(at.Told.Min.X, foot-names, at.Told.Max.X, foot))
			foot -= names + apart
		}
		s.storyTold(of, image.Rect(at.Told.Min.X, at.Told.Min.Y, at.Told.Max.X, foot))
	} else {
		told, step := at.Told, at.StepMost
		room := func() int {
			foot := at.Told.Max.Y - atlas.HeadBar - step*n - apart
			if names > 0 {
				foot -= names + apart
			}
			return foot
		}
		for told.Max.Y = room(); step > at.StepLeast && !s.storyHolds(of, told); told.Max.Y = room() {
			step-- // the list gives way to the words
		}
		s.storyTold(of, told)
		list := at.Steps
		list.Min.Y = list.Max.Y - atlas.HeadBar - step*n
		s.storySteps(of, list, step)
		if names > 0 {
			p.storyNames(s, of, image.Rect(told.Min.X, told.Max.Y+apart, told.Max.X, told.Max.Y+apart+names))
		}
	}
	s.Footed([]atlas.Button{{Label: "This moment", Act: OpenThisMoment}}, of.Article, says)
	return s.Finish(h)
}

// storySteps draws the list of the steps from the top of a box, each so high. The one showing is
// framed on yellow.
func (s *sheet) storySteps(of application.StoryPage, r image.Rectangle, step int) {
	const (
		frame, numberX, wordsX, toEnd = 4, 36, 76, 14
		labelPx, datePx, sortPx       = 38, 34, 32
		dateRoom, labelX, sortRoom    = 290, 382, 262
		apart, below                  = 24, 20 // from the date to the sort; the date under the middle
	)
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), fmt.Sprintf("The story in %d steps", len(of.Steps)))
	y, rows := r.Min.Y+atlas.HeadBar, s.g.Timeline.Story.InRows
	for i, m := range of.Steps {
		box := image.Rect(r.Min.X, y, r.Max.X, y+step)
		mid := y + step/2
		if i == of.Step {
			s.Fill(box, theme.Listed)
			s.Outline(box, frame, theme.Black)
		} else if i != of.Step-1 {
			s.Ruled(r.Min.X, r.Max.X, box.Max.Y)
		}
		s.Numbered(image.Pt(r.Min.X+numberX, mid), i+1)
		if rows {
			drop := screens.LabelDrop(datePx)
			s.dateIn(m.Date, image.Pt(r.Min.X+wordsX, mid), dateRoom, datePx)
			s.labelled(m.Label, r.Min.X+labelX, mid, r.Dx()-labelX-sortRoom, labelPx, step)
			s.Shrunk(m.Sort, image.Pt(r.Max.X-toEnd, mid+drop), sortRoom, canvas.SerifItalic, canvas.End, sortPx, atlas.LeastPx)
		} else {
			s.labelled(m.Label, r.Min.X+wordsX, mid-below, r.Dx()-wordsX-toEnd, labelPx, step-datePx-below/2)
			drop := below + screens.LabelDrop(datePx)
			if s.WidthOf(m.Label, atlas.LeastPx, canvas.SansBold) > r.Dx()-wordsX-toEnd && step-datePx-below/2 >= atlas.LongStep+below {
				drop += below / 2
			}
			end := s.Label(m.Date, image.Pt(r.Min.X+wordsX, mid+drop), r.Dx(), datePx, canvas.Sans, canvas.Start)
			s.Label(m.Sort, image.Pt(end+apart, mid+drop), r.Max.X-end-apart, sortPx, canvas.SerifItalic, canvas.Start)
		}
		s.Spot(box, ToStep, i)
		y += step
	}
}

// onItsPage stands for what a story has no room to tell of a moment.
const onItsPage = "More is told on this moment's page."

// storyHead writes which step it is, its name, its date with the sort of event and its place; it
// answers where the words start. It draws where draws says so.
func (s *sheet) storyHead(of application.StoryPage, r image.Rectangle) int {
	const (
		small, namePx, leastName = 38, 54, 36
		datePx, sortPx, beside   = 46, 40, 26
		tallName, tallDate       = 50, 42
	)
	m, which := of.Now, fmt.Sprintf("Step %d of %d", of.Step+1, len(of.Steps))
	x, y, room := r.Min.X, r.Min.Y, r.Dx()
	at := func(x, down int) image.Point { return image.Pt(x, y+down) }
	if !s.g.Timeline.Story.InRows {
		const stepY, nameY, dateY, placeY, words, two = 34, 94, 156, 208, 228, 48
		s.Label(which, at(x, stepY), room, small, canvas.Sans, canvas.Start)
		lines, px := s.InLines(m.Label, room, namePx, leastName, 1)
		if len(lines) > 1 {
			lines, px = s.InLines(m.Label, room, two-beside/4, leastName, 2)
		}
		for i, l := range lines {
			s.Label(l, at(x, nameY+i*two), room, px, canvas.SansBold, canvas.Start)
		}
		y += (len(lines) - 1) * two
		end := s.Label(m.Date, at(x, dateY), room, datePx, canvas.SerifBold, canvas.Start)
		s.Label(m.Sort, at(end+beside, dateY), r.Max.X-end-beside, sortPx, canvas.SerifItalic, canvas.Start)
		s.Shrunk(m.Place, at(x, placeY), room, canvas.Sans, canvas.Start, small, atlas.LeastPx)
		return y + words
	}
	const nameY, dateY, words, stepRoom, placePx = 44, 102, 122, 260, 36
	s.Shrunk(m.Label, at(x, nameY), room-stepRoom, canvas.SansBold, canvas.Start, tallName, atlas.LeastPx)
	s.Label(which, at(r.Max.X, nameY), stepRoom, small, canvas.Sans, canvas.End)
	end := s.Label(m.Date, at(x, dateY), room, tallDate, canvas.SerifBold, canvas.Start) + beside
	end = s.Label(m.Sort, at(end, dateY), r.Max.X-end, small, canvas.SerifItalic, canvas.Start) + beside
	s.Shrunk(m.Place, at(r.Max.X, dateY), r.Max.X-end, canvas.Sans, canvas.End, placePx, atlas.LeastPx)
	return y + words
}

// storyFlow is where the words of a step go in a box under its head, whose height it needs.
func storyFlow(r image.Rectangle, top int) atlas.Flow {
	return atlas.Flow{Beside: atlas.Column{X: r.Min.X, Room: r.Dx(), TitleY: top}, Foot: r.Max.Y}
}

// tallHead is how high the head of a step is in portrait, where it is always the same.
const tallHead = 122

func (s *sheet) storyHolds(of application.StoryPage, r image.Rectangle) bool {
	f := storyFlow(r, r.Min.Y+tallHead)
	return s.telling(partsOf(of.Now), f, layout.LeastPx, false) <= f.Foot
}

// storyTold writes what is told of the step showing. What has no room is left out from the end and
// that is said.
func (s *sheet) storyTold(of application.StoryPage, r image.Rectangle) {
	f := storyFlow(r, s.storyHead(of, r))
	told := partsOf(of.Now)
	for n := len(told); n > 1 && s.telling(told, f, layout.LeastPx, false) > f.Foot; n-- {
		told = append(told[:n-1:n-1], part{ToldBy: application.ToldBy{Words: onItsPage}})
	}
	if s.telling(told, f, layout.LeastPx, false) > f.Foot {
		told[0].Words = told[0].First
	}
	s.tells(told, f, atlas.KeyPx)
}

// storyNames draws who a story or its step names, each with a portrait or with words that say none
// is held.
func (p *Painter) storyNames(s *sheet, of application.StoryPage, r image.Rectangle) {
	const (
		edge, inside, aside, air = 3, 8, 14, 14
		near                     = 6 // of the lines under a name to the edge
		px, linePx, pitch        = 38, 32, 40
	)
	at := s.g.Timeline.Story
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), of.NamesOver)
	r.Min.Y += atlas.HeadBar
	across := min(at.Across, max(2, len(of.Names)))
	var photos []atlas.Shown
	for i, c := range atlas.Grid(r, across, (len(of.Names)+across-1)/across, 0)[:len(of.Names)] {
		n := of.Names[i]
		s.Outline(c, edge, theme.Black)
		photo := image.Rect(c.Min.X+inside, c.Min.Y+inside, c.Min.X+inside+at.Portrait, c.Max.Y-inside)
		photos = append(photos, atlas.Shown{Key: n.Photograph(), Held: n.Held, Box: photo, Otherwise: s.noPortrait})
		x := photo.Max.X + aside
		room := c.Max.X - air - x
		name, size := s.InLines(n.Name, room, px, atlas.LeastPx, 1)
		if len(name) > 1 {
			name, size = s.InLines(n.Name, room, px-2, atlas.LeastPx, 2)
		}
		under := c.Max.X - near - x
		when := s.Broken(n.When, under, linePx, canvas.Sans)
		what := s.Broken(n.What, under, atlas.LeastPx, canvas.SerifItalic)
		if n.Under != "" {
			what = append(what, n.Under)
		}
		lines := len(name) + len(when) + len(what)
		each := min(pitch, c.Dy()/lines)
		y := c.Min.Y + (c.Dy()-each*lines)/2 + each - pitch/4
		for _, some := range []struct {
			of []string
			px int
			st canvas.Style
		}{{name, size, canvas.SansBold}, {when, linePx, canvas.Sans}, {what, atlas.LeastPx, canvas.SerifItalic}} {
			for _, l := range some.of {
				s.Label(l, image.Pt(x, y), under, some.px, some.st, canvas.Start)
				y += each
			}
		}
		s.Spot(c, OpenStoryName, i)
	}
	s.Photographs(p.photographs, true, false, photos...)
}

// noPortrait is the place of a portrait that none is held for.
func (s *sheet) noPortrait(r image.Rectangle) {
	const step = 34
	s.Outline(r, 3, theme.Grey)
	mid := image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2)
	for i, w := range []string{"no", "portrait"} {
		s.Label(w, mid.Add(image.Pt(0, i*step-step/6)), r.Dx(), atlas.LeastPx, canvas.Sans, canvas.Middle)
	}
}
