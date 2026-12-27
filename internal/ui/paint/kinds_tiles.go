package paint

import (
	"image"

	"remarkablepro-common/application/atlas"
	shared "remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/theme"
)

// The words on a picture that is no photograph.
const (
	aDrawing = "Schematic drawing"
	itsPlace = "Its place"
)

// tileLine is a line of the words along the foot of a tile.
type tileLine struct {
	words string
	px    int
	st    canvas.Style
}

const tileStep = 42 // from one of them to the next

// noticeOf is the word under the picture of a tile that is no photograph. That a photograph is of no
// museum's piece is said on the kind's own page alone: most tiles would have it (FR-022).
func noticeOf(of application.KindPicture) string {
	switch {
	case of.Photo != nil && of.Photo.Notice == application.NotAPiece:
		return ""
	case of.Photo != nil:
		return of.Photo.Notice
	case of.Drawn != nil:
		return aDrawing
	case of.Lies != nil:
		return itsPlace
	}
	return ""
}

// tiled are the lines of a tile in so much room: its name, bold and with air at both ends, how it
// gives light and what is under that. Without brief the middle one is left out.
func (s *sheet) tiled(of application.KindTile, room int, brief bool) (out []tileLine) {
	const (
		air, close     = 14, 9 // to the edge of the tile
		namePx, least  = 42, 32
		smallPx, small = 33, shared.LeastPx
		most           = 2 // lines of a name before it is set smaller still
	)
	name, px := s.InLines(of.Name, room-air-air, namePx, least, 1)
	if len(name) > 1 {
		name, px = s.InLines(of.Name, room-air-air, namePx, least, most)
	}
	add := func(lines []string, px int, st canvas.Style) {
		for _, l := range lines {
			out = append(out, tileLine{l, px, st})
		}
	}
	add(name, px, canvas.SansBold)
	for i, words := range []string{of.Line, of.Under} {
		if i > 0 || !brief {
			fits := s.Fitting(words, room-close-close, canvas.Sans, smallPx, small)
			add(s.Broken(words, room-close-close, fits, canvas.Sans), fits, canvas.Sans)
		}
	}
	return out
}

// kindTiles draws tiles in their places, each of which opens its page.
func (p *Painter) kindTiles(s *sheet, at []image.Rectangle, of []application.KindTile, act shared.Act) {
	const (
		inside, foot, over = 12, 20, 48 // from the last line; from the picture to the first
		noticeTall, drop   = 44, 38     // of a word under the picture; its baseline from there
		least              = 110        // a picture less tall than so gives up a line of words
	)
	var shown []shared.Shown
	for i, tile := range of {
		r := at[i]
		s.Card(r)
		s.Spot(r, act, tile.At)
		pic, notice, key := r.Inset(inside), noticeOf(tile.Picture), ""
		lines := s.tiled(tile, r.Dx(), len(tile.Facts) > 0)
		top := func() int { return r.Max.Y - foot - (len(lines)-1)*tileStep }
		pic.Max.Y = top() - over
		if notice != "" {
			pic.Max.Y -= noticeTall
		}
		if pic.Dy() < least && len(tile.Facts) == 0 {
			before := len(lines)
			lines = s.tiled(tile, r.Dx(), true)
			pic.Max.Y += (before - len(lines)) * tileStep
		}
		for j, l := range lines {
			s.Label(l.words, image.Pt(r.Min.X+r.Dx()/2, top()+j*tileStep), r.Dx(), l.px, l.st, canvas.Middle)
		}
		if notice != "" {
			s.Notice(notice, image.Pt(r.Min.X+(r.Dx()-s.NoticeWide(notice))/2, pic.Max.Y+drop))
		}
		if tile.Picture.Photo != nil {
			key = tile.Picture.Photo.Key
		}
		shown = append(shown, shared.Shown{Key: key, Held: key != "", Box: pic, Otherwise: func(r image.Rectangle) { s.pictured(tile, r) }})
	}
	s.Photographs(p.photographs, true, false, shown...)
}

// pictured draws what stands in the place of a photograph.
func (s *sheet) pictured(of application.KindTile, r image.Rectangle) {
	switch {
	case of.Picture.Drawn != nil:
		s.stage(of.Picture.Drawn, r, tileGrain)
	case of.Picture.Lies != nil:
		s.lies(r, of.Picture.Lies)
	default:
		s.factsIn(r, of.Facts)
	}
}

// factsIn tells a few facts in the middle of the place of a picture.
func (s *sheet) factsIn(r image.Rectangle, of []atlas.Row) {
	const from, to, more, apart = shared.AxisPx, shared.LeastPx, 6, 10 // more than the size from line to line
	type line struct {
		words string
		st    canvas.Style
	}
	for px := from; ; px-- {
		var lines []line
		for _, f := range of {
			lines = append(lines, line{f.Label, canvas.SansBold})
			for _, l := range s.Broken(f.Value, r.Dx(), px, canvas.Sans) {
				lines = append(lines, line{l, canvas.Sans})
			}
		}
		tall := len(lines)*(px+more) + (len(of)-1)*apart
		if tall > r.Dy() && px > to {
			continue
		}
		if tall > r.Dy() && len(of) > 1 { // its own page tells the rest
			s.factsIn(r, of[:len(of)-1])
			return
		}
		y := r.Min.Y + (r.Dy()-tall)/2 + px
		for i, l := range lines {
			if i > 0 && l.st == canvas.SansBold {
				y += apart
			}
			s.Label(l.words, image.Pt(r.Min.X+r.Dx()/2, y), r.Dx(), px, l.st, canvas.Middle)
			y += px + more
		}
		return
	}
}

// lies shows where on the whole axis something stands: a mark from the first to the last of its
// waves under how its source prints them, over the bar with the part that eyes see in its hues.
func (s *sheet) lies(r image.Rectangle, of *application.KindLies) {
	const (
		px, most       = shared.AxisPx, 900
		tallest, least = 60, 24 // the bar
		below          = 10     // the last baseline
		narrow, edge   = 14, 4
		under, all     = 40, 200 // all is the height of what is drawn
	)
	mark, toWords := 34, 16
	if r.Dy() < all {
		mark, toWords = 22, 6
	}
	barTall := min(tallest, max(least, r.Dy()-px-toWords-mark-under-below))
	r = image.Rect(max(r.Min.X, r.Min.X+(r.Dx()-most)/2), r.Min.Y, min(r.Max.X, r.Max.X-(r.Dx()-most)/2), r.Max.Y)
	top := r.Min.Y + max(0, r.Dy()-all)/2
	bar := image.Rect(r.Min.X, top+px+toWords+mark, r.Max.X, top+px+toWords+mark+barTall)
	s.Panel(bar, 0, edge, theme.White, theme.Black)
	s.visible(bar, spectrum.Whole, of.Hues, 0)
	at := func(share float64) int {
		return bar.Min.X + int(min(max(share, 0), 1)*float64(bar.Dx()))
	}
	mid := 0
	for _, a := range of.At {
		x0, x1 := at(spectrum.Whole.Share(a.From)), at(spectrum.Whole.Share(a.To))
		mid = (x0 + x1) / 2
		half := max(narrow, (x1-x0)/2)
		s.Polygon(points{{float64(mid - half), float64(bar.Min.Y - mark)}, {float64(mid + half), float64(bar.Min.Y - mark)}, {float64(mid), float64(bar.Min.Y - edge)}}, theme.Black)
		s.Fill(image.Rect(x0, bar.Min.Y, max(x1, x0+edge), bar.Max.Y), theme.Black)
	}
	fits := s.Fitting(of.Shown, r.Dx(), canvas.SansBold, px, shared.LeastPx)
	half := s.WidthOf(of.Shown, fits, canvas.SansBold) / 2
	s.Label(of.Shown, image.Pt(min(max(mid, r.Min.X+half), r.Max.X-half), top+px), r.Dx(), fits, canvas.SansBold, canvas.Middle)
	s.Say("shorter waves", image.Pt(bar.Min.X, bar.Max.Y+under), shared.LeastPx, canvas.Sans, theme.Black, canvas.Start)
	s.Say("longer", image.Pt(bar.Max.X, bar.Max.Y+under), shared.LeastPx, canvas.Sans, theme.Black, canvas.End)
}
