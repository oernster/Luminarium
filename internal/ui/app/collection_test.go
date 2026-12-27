package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

func (p drawn) Collection(h worded.Head, of application.CollectionPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Collection(h, of, page), "collection: page %d of %d; %s", page, len(of.Of), of.None)
}

func (p drawn) Choose(h worded.Head, of application.ChoosePage, page int) atlas.Drawn {
	return p.Said(p.Painter.Choose(h, of, page), "choose: page %d; %s", page, of.Show)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestCollectionOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	r.Sees("collection: page 0 of 207")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("collection: page 0 of 207")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-039, FR-040: a choice is taken where it is drawn and the page stays; the button lists what
// fits; where nothing does it can be changed or cleared.
func TestChoosingInTheCollection(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	r.Sees("collection: page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("collection: page 1")
	r.Does(paint.ToChoose, 0)
	r.Sees("choose: page 0; Show the 207 objects")
	r.Does(atlas.Turn, 1)
	r.Sees("choose: page 1")
	r.Does(paint.ChooseMuseum, 0)
	r.Sees("choose: page 1; Show the 35 objects")
	r.Does(paint.ShowChosen, 0)
	r.Sees("collection: page 0 of 35")
	r.Does(paint.ToChoose, 0)
	r.Sees("choose: page 0")
	r.Does(paint.ChooseFamily, 6)
	r.Sees("choose: page 0; No object fits")
	r.Does(paint.ShowChosen, 0)
	r.Sees("No object fits: LED and OLED")
	r.Does(paint.ToChoose, 0)
	r.Sees("choose: page 0; No object fits")
	r.Does(paint.ShowChosen, 0)
	r.Sees("No object fits")
	r.Does(paint.ClearChoices, 0)
	r.Sees("collection: page 0 of 207")
	r.Does(paint.CollectionObject, 2)
	r.Sees("object: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("collection: page -1")
}
