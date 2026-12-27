package paint

import (
	"cmp"
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// part is the words of one source on a page of the timeline or of the people. bar stands over them,
// white on black, empty for none.
type part struct {
	bar string
	application.ToldBy
}

// partsOf are what is told of a moment, with what is not settled about it last.
func partsOf(of application.MomentTold) (out []part) {
	for i, t := range of.Told {
		p := part{ToldBy: t}
		if i == 0 {
			p.bar = of.Over
		}
		out = append(out, p)
	}
	if of.Unsettled != "" {
		out = append(out, part{application.NotSettled, application.ToldBy{Words: of.Unsettled}})
	}
	return out
}

// tells draws parts one under another in the largest letters from a size on that have room; it
// answers where they end. They run beside a picture, then under it, as a Flow does.
func (s *sheet) tells(of []part, f atlas.Flow, from int) int {
	px := s.tellingPx(of, f, from)
	end := s.telling(of, f, px, true)
	if last := of[len(of)-1]; end > f.Foot {
		s.Cut = append(s.Cut, cmp.Or(last.From, last.Words))
	}
	return end
}

func (s *sheet) tellingPx(of []part, f atlas.Flow, from int) (px int) {
	for px = from; px > layout.LeastPx && s.telling(of, f, px, false) > f.Foot; px-- {
	}
	return px
}

// telling is where parts end in a size of letters; it draws them where draws says so. The TitleY of
// the flow is the top of the first of them. Those with no room even in the smallest letters stand
// closer to one another.
func (s *sheet) telling(of []part, f atlas.Flow, px int, draws bool) int {
	const loose, close = 1, 2
	if px > layout.LeastPx {
		return s.toldIn(of, f, px, loose, draws)
	}
	if end := s.toldIn(of, f, px, loose, false); end > f.Foot {
		return s.toldIn(of, f, px, close, draws)
	}
	return s.toldIn(of, f, px, loose, draws)
}

// toldIn is telling with the air between the parts divided by closer.
func (s *sheet) toldIn(of []part, f atlas.Flow, px, closer int, draws bool) int {
	const (
		apart, overRule, underRule = 16, 12, 8
		underBar, turned           = 8, 18
		datePx, leastDate, dateY   = 46, 34, 46
		fromPx, beside, underDate  = 34, 24, 56
		sourceY, sourceDown        = 26, 36
	)
	y := f.Beside.TitleY
	column := func(needs int) atlas.Column { // where the next thing goes that is so high
		if f.Under.Room == 0 || y+needs <= f.Turn {
			return f.Beside
		}
		y = max(y, f.Turn+turned)
		return f.Under
	}
	for i, t := range of {
		switch {
		case t.bar != "":
			if i > 0 {
				y += apart / closer
			}
			c := column(atlas.HeadBar)
			if draws {
				s.Barred(image.Rect(c.X, y, c.X+c.Room, y+atlas.HeadBar), t.bar)
			}
			y += atlas.HeadBar + underBar/closer
		case i > 0:
			y += overRule / closer
			if c := column(underRule); draws {
				s.Ruled(c.X, c.X+c.Room, y)
			}
			y += underRule / closer
		}
		if t.Date != "" {
			c := column(underDate)
			size, from := s.Fitting(t.Date, c.Room, canvas.SansBold, datePx, leastDate), t.From
			if t.Words == "" {
				from += application.OnlyTheDate
			}
			if draws {
				s.Label(t.Date, image.Pt(c.X, y+dateY), c.Room, size, canvas.SansBold, canvas.Start)
			}
			wide := s.WidthOf(t.Date, size, canvas.SansBold) + beside
			lines := s.Broken(from, c.Room-wide, s.Fitting(from, c.Room-wide, canvas.Sans, fromPx, atlas.LeastPx), canvas.Sans)
			at := image.Pt(c.X+wide, y+dateY)
			if y += underDate; len(lines) > 1 { // it stands under the date
				lines = s.Broken(from, c.Room, fromPx-2, canvas.Sans)
				at = image.Pt(c.X, y+sourceY)
				y += len(lines) * sourceDown
			}
			for i, l := range lines {
				if draws {
					s.Shrunk(l, at.Add(image.Pt(0, i*sourceDown)), c.X+c.Room-at.X, canvas.Sans, canvas.Start, fromPx, atlas.LeastPx)
				}
			}
		}
		if t.Words != "" {
			c := column(px)
			in := atlas.Flow{Beside: atlas.Column{X: c.X, Room: c.Room, TitleY: y + px}, Foot: f.Foot}
			if c == f.Beside {
				in.Under, in.Turn = f.Under, f.Turn
			}
			said := []atlas.Said{{Words: t.Words}}
			if draws {
				y = s.Flowed(said, in, px, px)
			} else {
				y = s.FlowEnd(said, in, px)
			}
		}
		if t.Date == "" && t.From != "" {
			c := column(sourceDown)
			for _, l := range s.Broken(t.From, c.Room, atlas.LeastPx, canvas.SerifItalic) {
				if draws {
					s.Label(l, image.Pt(c.X, y+sourceY), c.Room, atlas.LeastPx, canvas.SerifItalic, canvas.Start)
				}
				y += sourceDown
			}
		}
	}
	return y
}

// labelled is the name of a moment in a list: on one line in bold as large as it may be, else on
// two smaller ones where there is height for them, else in plain letters.
func (s *sheet) labelled(label string, x, mid, room, from, down int) {
	const loose, close, least, two = 36, 29, 34, 2
	step := min(loose, down/two)
	px := s.Fitting(label, room, canvas.SansBold, from, atlas.LeastPx)
	st := canvas.SansBold
	if s.WidthOf(label, px, st) > room {
		for size := least; step >= close && size >= atlas.LeastPx; size-- {
			if lines := s.Broken(label, room, size, st); len(lines) == two {
				for i, l := range lines {
					s.Label(l, image.Pt(x, mid-step/2+i*step+screens.LabelDrop(size)), room, size, st, canvas.Start)
				}
				return
			}
		}
		st = canvas.Sans
	}
	s.Label(label, image.Pt(x, mid+screens.LabelDrop(px)), room, px, st, canvas.Start)
}

// dateIn is a date about the height at.Y: on one line, else on two smaller ones.
func (s *sheet) dateIn(date string, at image.Point, room, px int) {
	if px = s.Fitting(date, room, canvas.Sans, px, atlas.LeastPx); s.WidthOf(date, px, canvas.Sans) > room {
		s.InTwo(date, at, room, px, canvas.Sans, canvas.Start)
		return
	}
	s.Label(date, at.Add(image.Pt(0, screens.LabelDrop(px))), room, px, canvas.Sans, canvas.Start)
}

// likeness is a picture in a box over the words that say what it is of, white on black.
func (p *Painter) likeness(s *sheet, of application.Likeness, box image.Rectangle) {
	const inside, air, step, px, under, most, up = 14, 14, 38, 36, 32, 3, 11
	s.Card(box)
	lines, size := s.InLines(of.Name, box.Dx()-air-air, px, atlas.LeastPx, 1)
	if len(lines) > 1 {
		lines, size = s.InLines(of.Name, box.Dx()-air-air, atlas.LeastPx+1, atlas.LeastPx, most)
	}
	below := cmp.Or(of.Notice, of.Under)
	tall := len(lines)*step + up + up
	if below != "" {
		tall += step
	}
	name := image.Rect(box.Min.X, box.Max.Y-tall, box.Max.X, box.Max.Y)
	s.Fill(name, theme.Black)
	mid, y := box.Min.X+box.Dx()/2, name.Min.Y+step
	for _, l := range lines {
		s.Say(l, image.Pt(mid, y), size, canvas.SansBold, theme.White, canvas.Middle)
		y += step
	}
	if below != "" {
		s.Say(below, image.Pt(mid, y), s.Fitting(below, name.Dx(), canvas.Sans, under, atlas.LeastPx), canvas.Sans, theme.White, canvas.Middle)
	}
	box.Max.Y = name.Min.Y
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.Key, Held: true, Box: box.Inset(inside)})
}
