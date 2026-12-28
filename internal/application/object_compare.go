package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"luminarium/internal/domain/collection"
)

// BesideObject is one of the objects side by side or one to pick. Notice is the word for what is
// no original (FR-042).
type BesideObject struct {
	ID, Name, Notice, Under string
	Held                    bool // that there is a photograph of it
}

// ObjectsCompared are the objects side by side; ObjectsToPick those to pick from, by date.
type (
	ObjectsCompared = ComparePage[BesideObject]
	ObjectsToPick   = PickPage[BesideObject]
)

// headLetters is how many letters of a name have room over a column.
const headLetters = 60

// ObjectsBeside are the objects side by side (FR-044).
func (d *Desk) ObjectsBeside() Sides { return d.sidesOfObjects(&d.page.Collection) }

func (d *Desk) sidesOfObjects(at *CollectionAt) Sides {
	return Sides{
		of: &at.Beside, place: &at.Place,
		there: func(id string) bool { return d.Collection.Objects.One(id) != nil },
		show: func(to standing, id string) {
			switch at.View = SideBySide; to {
			case picking:
				at.View = PickObject
			case alone:
				at.View, at.Object = OneObject, id
			case gone:
				at.View = AllObjects
			}
		},
	}
}

// StartCompare puts the object showing beside those chosen before.
func (d *Desk) StartCompare() { d.ObjectsBeside().Start(d.page.Collection.Object) }

// TheCompare is the page of the objects side by side while a is asked.
func (d *Desk) TheCompare(a Asking) ObjectsCompared {
	shown := func(o *collection.Object) BesideObject {
		return BesideObject{ID: o.ID, Name: objectInShort(o, headLetters), Notice: o.Notice, Held: o.Picture != nil}
	}
	return sideBySide(d.beside(), a, shown, []besideRow[*collection.Object]{
		{"Date", func(o *collection.Object) string { return o.Date }},
		{"Made in", func(o *collection.Object) string { return o.Place }},
		{"Maker", func(o *collection.Object) string { return o.Maker }},
		{"Family", d.objectFamily},
		{"Materials", func(o *collection.Object) string { return o.Materials }},
		{"Size", func(o *collection.Object) string { return o.Size }},
		{"Museum", func(o *collection.Object) string { return o.Museum }},
	})
}

// besideCredit names the licence of the records where they share one.
func (d *Desk) besideCredit() string {
	of := d.beside()
	figures := "Figures: each museum's record"
	if len(of) > 0 && !slices.ContainsFunc(of, func(o *collection.Object) bool { return o.Record != of[0].Record }) {
		figures += ", " + of[0].Record
	}
	return figures + "." + creditedOnItsPage
}

// beside are the objects side by side.
func (d *Desk) beside() (of []*collection.Object) {
	for _, id := range d.ObjectsBeside().ids() {
		of = append(of, d.Collection.Objects.One(id))
	}
	return of
}

// namesBeside are their names in one line.
func (d *Desk) namesBeside() string {
	var names []string
	for _, o := range d.beside() {
		names = append(names, objectInShort(o, fewLetters))
	}
	return atlas.InARow(names)
}

// ThePick is the page that asks which object stands beside the others, family by family.
func (d *Desk) ThePick() ObjectsToPick {
	of, place := d.beside(), d.page.Collection.Place
	page, near := ObjectsToPick{Asks: "Which object stands beside " + d.namesBeside() + "?"}, of[0]
	if place < len(of) {
		near = of[place]
		page.Asks = "Which object takes the place of " + objectInShort(near, objectLetters) + "?"
	}
	for _, f := range d.Collection.Families.All() {
		var some []BesideObject
		for _, o := range d.Collection.Objects.Where(func(o *collection.Object) bool { return o.Family == f.ID && !slices.Contains(of, o) }) {
			most := cardLetters
			if o.Notice != "" {
				most = notedLetters
			}
			some = append(some, BesideObject{ID: o.ID, Name: objectInShort(o, objectLetters), Notice: o.Notice, Under: atlas.Shortened(madeAndHeld(o), most), Held: o.Picture != nil})
		}
		page.add(f.Name, some, func(o BesideObject) string { return o.ID }, f.ID == near.Family)
	}
	return page
}
