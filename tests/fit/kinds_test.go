package fit

import (
	"fmt"
	"image"
	"strings"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"

	"luminarium/internal/application"
	"luminarium/internal/infrastructure/packed"
	"luminarium/internal/ui/paint"
	"luminarium/internal/ui/theme"
	"luminarium/testkit"
)

// sources and displays, each with all that opens a page of one thing of it.
var branches = []application.Subject{application.Light, application.Displays}

// clear holds the strip over the buttons at the foot of a page to being blank, so that nothing drawn
// over it reaches into them.
func (r rig) clear(what string, d atlas.Drawn) {
	const strip = 12 // over the buttons
	g := r.p.Geometry()
	x, w := g.Across()
	for y := g.Pager.Earlier.Min.Y - strip; y < g.Pager.Earlier.Min.Y-2; y++ {
		for px := x; px < x+w; px++ {
			if d.Frame.RGBAAt(px, y) != theme.White {
				r.Errorf("%s reaches the buttons at %v", what, image.Pt(px, y))
				return
			}
		}
	}
}

// FR-020, NFR-LEGIBLE: the pages that these subjects open on and those of every family hold their
// words, whose letters the font has.
func TestFamiliesFit(t *testing.T) {
	over(t, func(r rig) {
		for _, s := range branches {
			r.Show(s)
			page := r.TheKinds()
			d := r.p.Kinds(r.Head(), page)
			r.Fits(s.String(), d)
			r.clear(s.String(), d)
			for _, g := range page.Groups {
				for _, f := range g.Tiles {
					r.Letters(f.Name, g.Name+f.Name+f.Line)
					r.OpenFamily(f.At)
					of := r.TheFamily()
					d := r.p.Family(r.Head(), of)
					r.Fits(f.Name, d)
					r.clear(f.Name, d)
					r.Letters(f.Name, of.Gives+strings.Join(of.Said, ""))
				}
			}
		}
	})
}

// FR-020, FR-022: every photograph that these pages name can be read, so none is an empty box.
func TestThePhotographsOfTheKindsAreHeld(t *testing.T) {
	t.Parallel()
	d := application.Open(testkit.Sources(), testkit.NewOwn().Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, &commonkit.Log{})
	read := func(name string, of application.KindPicture) {
		if of.Photo == nil {
			return
		}
		if _, err := packed.Picture(of.Photo.Key, true); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, s := range branches {
		d.Show(s)
		for _, g := range d.TheKinds().Groups {
			for _, f := range g.Tiles {
				read(f.Name, f.Picture)
				d.OpenFamily(f.At)
				for _, k := range d.TheFamily().Tiles {
					read(k.Name, k.Picture)
					d.OpenKind(k.At)
					read(k.Name, d.TheKind().Picture)
				}
			}
		}
	}
}

// everyKind shows each kind in turn, those of one part of so many.
func (r rig) everyKind(part, parts int, test func(name string)) {
	n := 0
	for _, s := range branches {
		r.Show(s)
		for _, g := range r.TheKinds().Groups {
			for _, f := range g.Tiles {
				r.OpenFamily(f.At)
				for _, k := range r.TheFamily().Tiles {
					if n++; n%parts == part {
						r.OpenKind(k.At)
						test(k.Name)
					}
				}
			}
		}
	}
}

const kindParts = 6 // the kinds are cut into, done at once

// FR-021, FR-025: every page of every kind holds its words; all of its figures and each way it leads
// to stand on one of them.
func TestEveryKindFits(t *testing.T) {
	parted(t, kindParts, func(r rig, part int) {
		r.everyKind(part, kindParts, func(name string) {
			of := r.TheKind()
			r.Letters(name, fmt.Sprint(of.Facts, of.Said, of.Figures, of.Ways))
			ways := map[int]bool{}
			for page, on := 0, true; on; page++ {
				d := r.p.Kind(r.Head(), of, page, atlaskit.Coming[page%len(atlaskit.Coming)])
				what := fmt.Sprintf("%s, page %d", name, page+1)
				r.Fits(what, d)
				r.clear(what, d)
				on = follows(d, page, ways)
			}
			if len(ways) != len(of.Ways) {
				r.Errorf("%s: %d of %d ways can be followed", name, len(ways), len(of.Ways))
			}
		})
	})
}

// everyMechanism shows each way of working in turn.
func (r rig) everyMechanism(test func(name string)) {
	for _, s := range branches {
		r.Show(s)
		for _, m := range r.Mechanisms.Of(s == application.Displays) {
			r.SeeMechanism(m.ID)
			test(m.Name)
		}
	}
}

// FR-023, FR-024: every page of every stage of every mechanism holds its words; so do the pages of
// all that is told of it.
func TestEveryMechanismFits(t *testing.T) {
	over(t, func(r rig) {
		r.everyMechanism(func(name string) {
			for stage := range max(1, len(r.TheMechanism().Stages)) {
				r.SeeStage(stage)
				of := r.TheMechanism()
				r.Letters(name, fmt.Sprint(of.Said, of.Stages, of.Notes, of.Ways, of.Words))
				ways := map[int]bool{}
				for page, on := 0, true; on; page++ {
					d := r.p.Mechanism(r.Head(), of, page, atlaskit.Coming[page%len(atlaskit.Coming)])
					what := fmt.Sprintf("%s, stage %d, page %d", name, stage+1, page+1)
					r.Fits(what, d)
					r.clear(what, d)
					on = follows(d, page, ways)
				}
				if len(ways) != len(of.Ways) {
					r.Errorf("%s: %d of %d ways can be followed", name, len(ways), len(of.Ways))
				}
			}
		})
	})
}

// follows notes which ways to other pages a page has; on is whether it leads to a later one of its
// own.
func follows(d atlas.Drawn, page int, ways map[int]bool) (on bool) {
	for _, s := range d.Spots {
		switch s.Act {
		case paint.FollowKind:
			ways[s.At] = true
		case atlas.Turn:
			on = on || s.At > page
		}
	}
	return on
}
