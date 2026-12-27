package app

import (
	"fmt"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

func (p drawn) People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn {
	return p.Said(p.Painter.People(h, of, page), "people: page %d", page)
}

func (p drawn) Person(h worded.Head, of application.PersonPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Person(h, of, says), "person: %s", of.ID)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestPeopleOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.People)
	r.Sees("people: page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("people: page 0")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-053: somebody's page leads to a moment and on to what that was about; the list comes back at
// whoever was showing. The institutions are in the list after the people.
func TestAPersonLeadsOn(t *testing.T) {
	t.Parallel()
	const houses, lives = 3, 45 // the page with the first institution; how many people stand before it
	r := opened(t, application.People)
	r.Sees("people: page 0")
	for page := range houses {
		r.Does(atlas.Turn, page+1)
		r.Sees(fmt.Sprintf("people: page %d", page+1))
	}
	r.Does(paint.OpenPerson, lives)
	r.Sees("person: royal-institution")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("people: page -1")
	r.Does(paint.OpenPerson, lives)
	r.Sees("person: royal-institution")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	person := func(id string) func(application.Page) bool {
		return func(p application.Page) bool { return p.Subject == application.People && p.People.Person == id }
	}
	r.inFind("townes", person("townes"))
	r.Sees("person: townes")
	r.Does(paint.OpenTheirMoment, r.desk().Moments.Place("first-ammonia-maser"))
	r.Sees("moment: first-ammonia-maser")
	r.Does(paint.FollowMoment, 0)
	r.Sees("person: townes")
	r.Does(paint.FollowPerson, 2)
	r.Sees("story: The maser before the laser 3")
}
