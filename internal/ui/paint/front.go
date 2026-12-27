package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/ui/theme"
)

// Front draws the front page: the object of the day (FR-019), a tile for each subject with a
// drawing of its own (FR-001) and what the panel cannot show (FR-034).
func (p *Painter) Front(of application.FrontPage) atlas.Drawn {
	const edge, namePx, leastName, underPx, leastUnder, nameAside, underAside, panelAside = 4, 48, 35, 36, 31, 20, 14, 80
	s := p.over(p.HeadedOver(p.Name(), application.Subtitle))
	p.day(s, of.Day)
	for i, subject := range application.Subjects {
		t := s.g.Front.Tiles[i]
		s.Panel(t.Box, 0, edge, theme.White, theme.Black)
		p.tile(s, subject, t.Art, of)
		mid := t.Box.Min.X + t.Box.Dx()/2
		name, room := subject.String(), t.Box.Dx()-nameAside
		s.Label(name, image.Pt(mid, t.NameY), room, s.Fitting(name, room, canvas.SansBold, namePx, leastName), canvas.SansBold, canvas.Middle)
		s.Shrunk(of.Under[i], image.Pt(mid, t.UnderY), t.Box.Dx()-underAside, canvas.Sans, canvas.Middle, underPx, leastUnder)
		s.Spot(t.Box, atlas.Open, i)
	}
	s.Label(of.Panel, s.g.Front.Panel, s.g.Width-panelAside, atlas.LeastPx, canvas.Sans, canvas.Middle)
	return s.Along(atlas.Contents, atlas.Find, atlas.Bookmarks)
}
