package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

func (p drawn) Pixels(h worded.Head, of application.PixelsPage) atlas.Drawn {
	return p.Said(p.Painter.Pixels(h, of), "pixels: %s", of.Place)
}

// FR-006, FR-008, FR-028: a page of the layouts of pixels is shown from its bookmark and turns with the
// tablet; a tile shows its layout and the arrows go round.
func TestPixelsOpens(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.store.State.Bookmarks = []application.Page{{Subject: application.Displays, Displays: application.KindsAt{View: application.PixelLayouts}}}
	r.start()
	r.Sees("front")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 1")
	r.Does(atlas.Bookmark, 0)
	r.Sees("pixels: Layout 1 of 8")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("pixels: Layout 1 of 8")
	r.Does(paint.PixelsShow, 7)
	r.Sees("pixels: Layout 8 of 8")
	r.Does(atlas.Move, 1)
	r.Sees("pixels: Layout 1 of 8")
}
