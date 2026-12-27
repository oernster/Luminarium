package fit

import (
	"testing"

	"remarkablepro-common/testkit/atlaskit"

	"luminarium/internal/application"
)

// FR-035, FR-036, FR-037: the page of all the masers and lasers and that of every family hold their
// words, whatever the page of an article may have said; each has a picture or its words.
func TestLasersFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Lasers)
		of := r.TheLasers()
		r.Fits("lasers", r.p.Lasers(r.Head(), of, ""))
		for i, tile := range of.Tiles {
			r.Letters("a tile", tile.Name+tile.Shown)
			r.Show(application.Lasers)
			r.SeeLaserTile(i)
			one := r.TheLasers().One
			for _, words := range append(one.Told, one.Harm, one.Passages[0].Words, one.Passages[1].Words) {
				r.Letters(one.ID, words)
			}
			if one.Stage == nil && one.Photo == nil && len(one.Told) == 0 {
				t.Errorf("%s has nothing in the place of its picture", one.ID)
			}
			for _, says := range atlaskit.Coming {
				r.Fits(one.ID+" "+says, r.p.Lasers(r.Head(), r.TheLasers(), says))
			}
		}
	})
}
