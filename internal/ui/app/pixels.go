package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// pixelsPainter draws the page of the layouts of pixels.
type pixelsPainter interface {
	Pixels(h worded.Head, of application.PixelsPage) atlas.Drawn
}

func (a *pages) pixels(p Painter, _ string) atlas.Drawn {
	return p.Pixels(a.desk.Head(), a.desk.ThePixels())
}

// pixelsTap answers a tap on it.
func (a *pages) pixelsTap(_ Painter, s atlas.Spot, _ image.Point) {
	if s.Act == paint.PixelsShow {
		a.desk.ShowLayout(s.At)
	}
}
