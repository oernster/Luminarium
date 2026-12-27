package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
)

// plateRest is what the box of a picture has beside a drawing with its names: the edge over it, its
// caption and the sentence on the panel.
const plateRest = plateInside + plateFoot + captioned

const plateInside, plateFoot, captioned = 14, 50, 56

// plateFor is where the picture of a kind and its facts stand; on a tall page the box takes what the
// names of a drawing need more.
func (s *sheet) plateFor(of application.KindPage) layout.KindPlate {
	k := s.g.Kinds.Kind
	photographed := of.Picture.Photo != nil
	if of.Picture.Drawn == nil {
		return k.One
	}
	plate := k.One
	if photographed {
		plate = k.Both
	}
	if !s.g.Wide() {
		_, over := s.fitted(of.Picture.Drawn, s.kindNaming(photographed), plate.Box.Dy()-plateRest)
		plate.Box.Max.Y += max(0, over)
		plate.Facts.TitleY += max(0, over)
	}
	return plate
}

// kindPlate draws what shows a kind in its box: its drawing with the names of the parts, its place on
// the axis or a photograph; a photograph beside a drawing.
func (p *Painter) kindPlate(s *sheet, r image.Rectangle, of application.KindPage) {
	const (
		inside, foot           = plateInside, plateFoot
		panelUp                = 16
		captionPx, captionStep = 34, 38
	)
	s.Card(r)
	mid := r.Min.X + r.Dx()/2
	s.Label(of.Panel, image.Pt(mid, r.Max.Y-panelUp), r.Dx()-inside, atlas.LeastPx, canvas.Sans, canvas.Middle)
	in := image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, r.Max.Y-foot)
	pic := of.Picture
	if pic.Photo != nil {
		box := in
		if pic.Drawn != nil {
			box.Min.X = in.Max.X - s.g.Kinds.Kind.Beside
			in.Max.X = box.Min.X - inside
		}
		p.captioned(s, box, pic.Photo)
	}
	if pic.Drawn == nil && pic.Lies == nil {
		return
	}
	caption := "Schematic: "
	draw := func(r image.Rectangle) { s.named(pic.Drawn, r, s.kindNaming(pic.Photo != nil)) }
	if pic.Drawn != nil {
		caption += pic.Drawn.Name
		s.Spot(in, SeeKindDrawing, 0)
	} else {
		caption = "Its place among all waves"
		draw = func(r image.Rectangle) { s.lies(r, pic.Lies) }
	}
	lines, px := s.InLines(caption, in.Dx(), captionPx, atlas.LeastPx, 1)
	in.Max.Y -= (len(lines) - 1) * captionStep
	draw(image.Rect(in.Min.X, in.Min.Y, in.Max.X, in.Max.Y-captioned))
	for i, l := range lines {
		s.Label(l, image.Pt(in.Min.X+in.Dx()/2, in.Max.Y-panelUp+i*captionStep), in.Dx(), px, canvas.SansBold, canvas.Middle)
	}
}

// kindNaming is how the parts are named on this page, closer beside a photograph.
func (s *sheet) kindNaming(photographed bool) naming {
	const px, step = atlas.AppNamePx, 36
	switch {
	case s.g.Wide() && photographed:
		return naming{left: 310, right: 180, mostLeft: 235, mostRight: 160, px: px, step: step}
	case s.g.Wide():
		return naming{left: 320, right: 190, mostLeft: 240, mostRight: 160, px: px, step: step}
	case photographed:
		return naming{left: 330, right: 210, mostLeft: 270, mostRight: 180, px: px, step: step}
	}
	return naming{left: 410, right: 370, mostLeft: 330, mostRight: 200, px: px, step: step}
}

// captioned draws a photograph over the word for what is no original, what is on it and either its
// date and its museum or its credit. One of the family says so first.
func (p *Painter) captioned(s *sheet, r image.Rectangle, of *application.KindPhoto) {
	const (
		px, step       = atlas.LeastPx, 36
		over, noticeUp = 40, 44
	)
	type line struct {
		words string
		st    canvas.Style
	}
	var lines []line
	add := func(words string, st canvas.Style) {
		for _, l := range s.Broken(words, r.Dx(), px, st) {
			lines = append(lines, line{l, st})
		}
	}
	if of.Of != "" {
		add("Of the family, not of this kind. "+of.Of+":", canvas.SansBold)
	}
	add(of.Name, canvas.SansBold)
	add(of.Under, canvas.Sans)
	mid, y := r.Min.X+r.Dx()/2, r.Max.Y-step/4-(len(lines)-1)*step
	photo := image.Rect(r.Min.X, r.Min.Y, r.Max.X, y-over)
	for i, l := range lines {
		s.Label(l.words, image.Pt(mid, y+i*step), r.Dx(), px, l.st, canvas.Middle)
	}
	if of.Notice != "" {
		photo.Max.Y -= noticeUp
		s.Notice(of.Notice, image.Pt(mid-s.NoticeWide(of.Notice)/2, y-over))
	}
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.Key, Held: true, Box: photo})
	if of.Object != "" {
		s.Spot(r, SeeKindPhoto, 0)
	}
}
