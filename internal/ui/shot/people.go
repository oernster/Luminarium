package shot

import (
	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// peopleShots are the pages of the people that the approved drawings show.
func peopleShots(add adds, p *paint.Painter, d *application.Desk) {
	const last = -1 // the page that has the person last looked at
	d.SeePerson("tang")
	d.Show(application.People)
	add("people", p.People(d.Head(), d.ThePeople(), last))
	d.SeePerson("townes")
	add("person", p.Person(d.Head(), d.ThePerson(), ""))
}
