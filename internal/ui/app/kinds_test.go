package app

import (
	"errors"
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/reader"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
	"luminarium/testkit"
)

func (p drawn) Kinds(h worded.Head, of application.KindsPage) atlas.Drawn {
	return p.Said(p.Painter.Kinds(h, of), "kinds: %s", h.Title)
}

func (p drawn) Family(h worded.Head, of application.FamilyPage) atlas.Drawn {
	return p.Said(p.Painter.Family(h, of), "family: %s", h.Title)
}

func (p drawn) Kind(h worded.Head, of application.KindPage, page int, says string) atlas.Drawn {
	return p.Said(p.Painter.Kind(h, of, page, says), "kind: %s, page %d. %s", h.Title, page+1, says)
}

func (p drawn) Mechanism(h worded.Head, of application.MechanismPage, page int, says string) atlas.Drawn {
	return p.Said(p.Painter.Mechanism(h, of, page, says), "mechanism: %s, stage %d, page %d. %s", h.Title, of.Stage+1, page+1, says)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestKindsOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Light)
	r.Sees("kinds: Light sources")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("kinds: Light sources")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Displays))
	r.Sees("kinds: Displays")
}

// toFamily taps the tile of a family on the page that its subject opens on.
func (r *rig) toFamily(id string) {
	r.T.Helper()
	all := testkit.Sources().Kinds.Families
	r.Does(paint.SeeFamily, all.Place(id))
	r.Sees("family: " + all.One(id).Name)
}

// toKind goes to a kind from there.
func (r *rig) toKind(id string) {
	r.T.Helper()
	all := testkit.Sources().Kinds.Kinds
	r.toFamily(all.One(id).Family)
	r.Does(paint.SeeKind, all.Place(id))
	r.Sees("kind: "+all.One(id).Name, "page 1")
}

// FR-012, FR-013, FR-020, FR-021: a family's tile opens it and a kind's tile the kind; the arrows go
// to the next; an article says why it cannot be had.
func TestFromAFamilyToAKind(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Light)
	r.Sees("kinds: Light sources")
	r.toFamily("flame-and-fuel")
	r.Does(atlas.Move, 1)
	r.Sees("family: Heated solids")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("kinds: Light sources")
	r.toKind("limelight")
	r.Web.Set(func(w *commonkit.Web) { w.Err = errors.New("no network") })
	r.Does(atlas.Read, 0)
	r.Sees("kind: Limelight", reader.SaysFetching)
	r.Sees("kind: Limelight", reader.SaysOffline)
}

// FR-021: what a kind has no room for is on its next page; an arrow to another kind shows its first.
func TestMoreOfAKind(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Light)
	r.Sees("kinds: Light sources")
	r.toKind("carbon-filament")
	r.Does(atlas.Turn, 1)
	r.Sees("kind: ", "page 2")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("kind: ", "page 2")
	r.Does(atlas.Move, 1)
	r.Sees("kind: ", "page 1")
}

// FR-021, FR-022: everything on these pages that answers a tap leads to what it shows.
func TestLeavingAKind(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct {
		family, kind string
		act          atlas.Act
		sees         string
	}{
		"the story":             {act: paint.SeeKindsStory, sees: "story: The displays 1"},
		"the layouts":           {act: paint.SeeLayouts, sees: "pixels: "},
		"the objects of all":    {family: "tubes", act: paint.SeeFamilyPieces, sees: "collection: "},
		"the objects of a kind": {kind: "nixie", act: paint.SeeKindPieces, sees: "collection: "},
		"the photograph":        {kind: "nixie", act: paint.SeeKindPhoto, sees: "object: "},
		"the drawing":           {kind: "tn-lcd", act: paint.SeeKindDrawing, sees: "mechanism: Twisted nematic"},
		"the first of its ways": {kind: "tn-lcd", act: paint.FollowKind, sees: "mechanism: Twisted nematic"},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			r := opened(t, application.Displays)
			r.Sees("kinds: Displays")
			if c.family != "" {
				r.toFamily(c.family)
			}
			if c.kind != "" {
				r.toKind(c.kind)
			}
			r.Does(c.act, 0)
			r.Sees(c.sees)
		})
	}
}

// FR-023: the arrows step through the stages and the last leads to the first; a tap on a stage's
// name shows it.
func TestTheStages(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Displays)
	r.Sees("kinds: Displays")
	r.toKind("tn-lcd")
	r.Does(paint.SeeKindDrawing, 0)
	r.Sees("mechanism: ", "stage 1")
	r.Does(atlas.Move, -1)
	r.Sees("mechanism: ", "stage 4")
	r.Does(atlas.Move, 1)
	r.Sees("mechanism: ", "stage 1")
	r.Does(paint.SeeStage, 2)
	r.Sees("mechanism: ", "stage 3")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("mechanism: ", "stage 3")
}
