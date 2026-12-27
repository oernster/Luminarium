package paint

import (
	"image"
	"image/color"
	"math"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// Sizes on the chart of the borders.
const (
	chartNames  = 58 // from its heading to its first row
	chartRight  = 60 // what is left free beside the axis
	chartUnder  = 54 // from its last row to what is under it
	sourcePx    = 35
	chartLine   = 34 // from one line of a source to the next
	chartInside = 4
)

// chart writes a heading and under it how each source sets the borders of a band, from y on; it
// answers where that ends (FR-033).
func (c bandColumn) chart(of *application.BordersPage, at layout.Chart, y int) int {
	y = c.bar(at.X, y, at.Room, of.Heading)
	r := image.Rect(at.X+at.Names, y+chartNames, at.X+at.Room-chartRight, y+chartNames)
	rows := make([]borderRow, len(of.Of))
	for i, b := range of.Of {
		rows[i] = c.chartRow(b, at)
		r.Max.Y += rows[i].tall
	}
	if c.draws {
		c.charted(of, r, y)
		top := r.Min.Y
		for _, row := range rows {
			c.sourced(row, at, of.Axis, image.Rect(r.Min.X, top, r.Max.X, top+row.tall))
			top += row.tall
		}
	}
	return c.minded(of, at, r.Max.Y+chartUnder)
}

// borderRow is a source with what it gives, each in one line or two.
type borderRow struct {
	of           application.BorderOnChart
	names, given []string
	nameSize     int
	tall         int
}

func (c bandColumn) chartRow(of application.BorderOnChart, at layout.Chart) (row borderRow) {
	const most, usual = 2, 2
	row.of = of
	row.names, row.nameSize = c.InLines(of.Source, at.Names-chartInside-chartInside, sourcePx, atlas.LeastPx, most)
	row.given = c.Broken(of.Given, at.Names-chartInside-chartInside, atlas.LeastPx, canvas.Sans)
	row.tall = at.Step + (len(row.names)+len(row.given)-usual)*chartLine
	return row
}

// charted draws what the rows stand on: the names of the bands, the stretches in which the sources
// differ and a line for each power of ten.
func (c bandColumn) charted(of *application.BordersPage, r image.Rectangle, y int) {
	const (
		down, air             = 38, 24
		past, wide, namesDown = 10, 2, 42
	)
	left, right, named, px, beside := r.Min.X, r.Max.X+chartRight, of.Named, atlas.KeyPx, atlas.AxisPx
	tight := func() bool {
		taken := c.WidthOf(of.Shorter, beside, canvas.SerifItalic) + air + c.WidthOf(of.Longer, beside, canvas.SerifItalic) + air
		return taken+c.WidthOf(named, px, canvas.SansBold) > right-left
	}
	for ; px > atlas.LeastPx && tight(); px-- {
		beside = min(beside, px)
	}
	if tight() { // short for "terahertz waves" between two long names
		named = strings.TrimSuffix(named, " waves")
	}
	if of.Shorter != "" {
		c.Say(of.Shorter, image.Pt(left, y+down), beside, canvas.SerifItalic, theme.Black, canvas.Start)
		left += c.WidthOf(of.Shorter, beside, canvas.SerifItalic) + air
	}
	if of.Longer != "" {
		c.Say(of.Longer, image.Pt(right, y+down), beside, canvas.SerifItalic, theme.Black, canvas.End)
		right -= c.WidthOf(of.Longer, beside, canvas.SerifItalic) + air
	}
	from, to := 0., 1.
	if of.Begins.To > 0 {
		from = of.Axis.Share(of.Begins.To)
	}
	if of.Ends.From > 0 {
		to = of.Axis.Share(of.Ends.From)
	}
	wideName := c.WidthOf(named, px, canvas.SansBold)
	mid := min(max(int(alongAxis(r, (from+to)/2)), left+wideName/2), right-wideName/2)
	c.Label(named, image.Pt(mid, y+down), right-left, px, canvas.SansBold, canvas.Middle)

	for _, z := range []spectrum.Axis{of.Begins, of.Ends} {
		if z.From < z.To {
			c.bandHatched(image.Rect(int(alongAxis(r, of.Axis.Share(z.From))), r.Min.Y, int(alongAxis(r, of.Axis.Share(z.To))), r.Max.Y))
		}
	}
	each := c.markedEach(of, r)
	for i, m := range of.Marks {
		x := int(alongAxis(r, of.Axis.Share(m.At)))
		c.Fill(image.Rect(x, r.Min.Y, x+wide, r.Max.Y+past), theme.Rule)
		if i%each == 0 {
			c.Say(m.Label, image.Pt(x, r.Max.Y+namesDown), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
}

// markedEach is which of the powers of ten have the room for their names: every one, every second
// and so on.
func (c bandColumn) markedEach(of *application.BordersPage, r image.Rectangle) (each int) {
	const air = 10
	for each = 1; each < len(of.Marks); each++ {
		last, free := math.MinInt, true
		for i := 0; i < len(of.Marks); i += each {
			x, half := int(alongAxis(r, of.Axis.Share(of.Marks[i].At))), c.WidthOf(of.Marks[i].Label, atlas.LeastPx, canvas.Sans)/2
			free, last = free && x-half >= last, x+half+air
		}
		if free {
			break
		}
	}
	return each
}

// bandHatched draws the stretch in which sources differ.
func (s *sheet) bandHatched(r image.Rectangle) {
	s.Paint(r, func(x, y float64) (color.RGBA, bool) {
		return theme.Rule, up(math.Mod(x, square), math.Mod(y, square))
	})
}

// sourced draws one row: the source, what it gives and how far that reaches.
func (c bandColumn) sourced(row borderRow, at layout.Chart, axis spectrum.Axis, r image.Rectangle) {
	const drop, half, rule = 26, 18, 2
	y := r.Min.Y + (r.Dy()-(len(row.names)+len(row.given))*chartLine)/2 + drop
	for _, l := range row.names {
		c.Label(l, image.Pt(at.X+chartInside, y), at.Names, row.nameSize, canvas.SansBold, canvas.Start)
		y += chartLine
	}
	for _, l := range row.given {
		c.Label(l, image.Pt(at.X+chartInside, y), at.Names, atlas.LeastPx, canvas.Sans, canvas.Start)
		y += chartLine
	}
	mid := r.Min.Y + r.Dy()/2
	c.bandReach(image.Rect(r.Min.X, mid-half, r.Max.X, mid+half), axis, row.of.Axis)
	c.Fill(image.Rect(at.X, r.Max.Y, at.X+at.Room, r.Max.Y+rule), theme.Rule)
}

// bandReach draws a bar from where a source begins a band to where it ends it. One left open comes to a
// point at the end of the axis.
func (s *sheet) bandReach(r image.Rectangle, axis, of spectrum.Axis) {
	const edge, point = 4, 26
	top, foot, mid := float64(r.Min.Y), float64(r.Max.Y), float64(r.Min.Y+r.Max.Y)/2
	end := func(at laboratory.Metres, open float64, in float64) points {
		if at == 0 {
			return points{{open + in*point, top}, {open, mid}, {open + in*point, foot}}
		}
		x := alongAxis(r, axis.Share(at))
		return points{{x, top}, {x, foot}}
	}
	left, right := end(of.From, float64(r.Min.X), 1), end(of.To, float64(r.Max.X), -1)
	shape := left
	for i := range right {
		shape = append(shape, right[len(right)-1-i])
	}
	edged(s.Canvas, shape, theme.Extent, edge)
}

// minded writes what to mind of the borders. The two keys stand in one line where that has room.
func (c bandColumn) minded(of *application.BordersPage, at layout.Chart, y int) int {
	const side, up, words, down, step, before, apart = 40, 2, 52, 30, 48, 36, 24
	x, room := at.X, at.Room
	both := func(px int) bool {
		return words+c.WidthOf(of.Differ, px, canvas.Sans)+apart+words+c.WidthOf(of.Open, px, canvas.Sans) <= room
	}
	key := func(says string, sign func(r image.Rectangle)) {
		if says == "" {
			return
		}
		px, end := atlas.AsidePx, at.X+at.Room
		if wide := words + c.WidthOf(says, atlas.LeastPx, canvas.Sans); x > at.X && x+wide > end {
			x, y = at.X, y+step
		}
		for px > atlas.LeastPx && (x+words+c.WidthOf(says, px, canvas.Sans) > end || both(atlas.LeastPx) && !both(px)) {
			px--
		}
		if c.draws {
			sign(screens.Rect(x+up, y-up, side, side))
			c.Label(says, image.Pt(x+words, y+down), end-x-words, px, canvas.Sans, canvas.Start)
		}
		x += words + c.WidthOf(says, px, canvas.Sans) + apart
	}
	key(of.Differ, func(r image.Rectangle) {
		c.bandHatched(r)
		framed(c.Canvas, r, up+1)
	})
	key(of.Open, func(r image.Rectangle) {
		c.bandReach(r.Inset(up+up), spectrum.Seen, spectrum.Axis{From: spectrum.Seen.From})
	})
	if x > at.X {
		y += step
	}
	if of.ByWhat != "" {
		y = c.words(of.ByWhat, image.Pt(at.X, y+before), at.Room, c.px) - bandLine(c.px) + side/2
	}
	return y
}
