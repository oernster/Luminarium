package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
)

// FR-060: every page of the list holds its names with a drawing over each.
func TestScienceFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Science)
		of := r.TheScience()
		r.EachPage("science", func(page int) atlas.Drawn { return r.p.Science(r.Head(), of, page) })
		r.Fits("the page chosen", r.p.Science(r.Head(), of, -1))
	})
}

// FR-061, FR-062: every principle holds its formula, its words and where it leads.
func TestThePrinciplesFit(t *testing.T) {
	const parts = 2
	parted(t, parts, func(r rig, part int) {
		for i, p := range r.Desk.Science.All() {
			if i%parts != part {
				continue
			}
			r.SeePrinciple(p.ID)
			of := r.ThePrinciple()
			r.Letters(p.Title, p.Title+strings.Join(of.Also, ""))
			if of.Formula != nil {
				r.Letters(p.Title, p.Formula.Text)
				for _, l := range of.Formula.Letters {
					r.Letters(p.Title, l.Means+l.Unit)
				}
			}
			r.Fits(p.Title, r.p.Principle(r.Head(), of, atlaskit.Coming[i%len(atlaskit.Coming)]))
		}
	})
}
