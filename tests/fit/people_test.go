package fit

import (
	"testing"

	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
)

// FR-052, FR-054: every page of the list holds its words.
func TestPeopleFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.People)
		r.EachPage("the people", func(page int) atlas.Drawn { return r.p.People(r.Head(), r.ThePeople(), page) })
	})
}

// FR-053 to FR-055: everybody's page holds its words, whose letters the font has.
func TestEverybodyFits(t *testing.T) {
	parted(t, parts, func(r rig, part int) {
		for _, p := range share(r.People.All(), part) {
			r.SeePerson(p.ID)
			of := r.ThePerson()
			r.Letters(p.ID, of.Name+of.Life+of.Role+of.Told+of.Note+r.Head().Credit)
			for _, c := range of.Credit {
				r.Letters(p.ID, c.Words+c.From)
			}
			r.Fits(p.ID, r.p.Person(r.Head(), of, ""))
		}
	})
}
