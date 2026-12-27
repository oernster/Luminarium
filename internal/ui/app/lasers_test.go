package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

func (p drawn) Lasers(h worded.Head, of application.LasersPage, says string) atlas.Drawn {
	name := "all"
	if of.One != nil {
		name = of.One.ID
	}
	return p.Said(p.Painter.Lasers(h, of, says), "lasers: %s", name)
}

// FR-001, FR-008, FR-035, FR-036: the subject opens from its tile and turns with the tablet; a tile opens
// a family, whose arrows lead to the next and whose way back is the page of them all.
func TestLasersOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Lasers)
	r.Sees("lasers: all")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("lasers: all")
	r.Does(paint.LasersSee, 3)
	r.Sees("lasers: ruby")
	r.Does(atlas.Move, 1)
	r.Sees("lasers: helium-neon")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-035, FR-036: every button of these pages leads away from them.
func TestLasersLeadsOn(t *testing.T) {
	t.Parallel()
	for name, act := range map[string]atlas.Spot{
		"the story": {Act: paint.LasersStory}, "the principle": {Act: paint.LasersPrinciple}, "the ruby laser": {Act: paint.LasersRuby},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			desk := lasersDesk()
			desk.Show(application.Lasers)
			(&pages{desk: desk}).lasersTap(nil, act, act.Box.Min)
			if desk.Page().Subject == application.Lasers {
				t.Error("it leads nowhere")
			}
		})
	}
	for _, act := range []atlas.Spot{{Act: paint.LasersFollow, At: 1}, {Act: paint.LasersWorks}} {
		desk := lasersDesk()
		desk.SeeLaser("ruby")
		(&pages{desk: desk}).lasersTap(nil, act, act.Box.Min)
		if desk.Page().Subject == application.Lasers {
			t.Errorf("%d leads nowhere", act.Act)
		}
	}
}
