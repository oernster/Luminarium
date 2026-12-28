package application

import (
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/keyed"

	"luminarium/internal/domain/collection"
)

// CollectionView is a page of this subject. What is kept has its number, so a new one goes at the end.
type CollectionView int

const (
	AllObjects CollectionView = iota // by date, those of the choice
	Choosing                         // what they are chosen by
	OneObject
	SideBySide
	PickObject // asks which object stands beside the others
	collectionViews
)

// Choice is what the objects are chosen by: the values taken under each heading, none of a
// heading for all of them (FR-039).
type Choice struct{ Family, Region, Century, Museum, Kind keyed.Names }

// CollectionAt is where the reader is in the collection. Object is the ID of the one last looked
// at; Beside those side by side, empty for none; Place is the one that another is being picked
// for.
type CollectionAt struct {
	View   CollectionView
	Object string
	Beside [MostBeside]string
	Place  int
	Choice Choice
}

// with is at gone to the page from is on: what that page does not show stays as the reader left
// it (FR-009).
func (at CollectionAt) with(from CollectionAt) CollectionAt {
	at.View = from.View
	switch from.View {
	case OneObject:
		at.Object = from.Object
	case SideBySide, PickObject:
		at.Beside, at.Place = from.Beside, from.Place
	case AllObjects, Choosing:
		at.Choice = from.Choice
	}
	return at
}

// collectionTopic is the desk as this subject uses it.
type collectionTopic struct{ ofSubject }

func (t collectionTopic) at() *CollectionAt { return &t.page.Collection }

func (t collectionTopic) Heading() string {
	if t.at().View == Choosing {
		return "Choose"
	}
	return "Objects by date"
}

func (t collectionTopic) Basis() string { return sourced }

// creditedOnItsPage ends the credit of a page with small photographs.
const creditedOnItsPage = " Each photograph is credited on its object's page."

func (t collectionTopic) Credits() string {
	if t.at().View == Choosing {
		return "Dates and museums: each museum's record. Families and parts of the world: set for this app."
	}
	return "Names and dates: each museum's record." + creditedOnItsPage
}

func (t collectionTopic) Mend(p *Page) {
	at := &p.Collection
	if at.View < 0 || at.View >= collectionViews || at.View == OneObject && t.Desk.Collection.Objects.One(at.Object) == nil {
		at.View = AllObjects
	}
	at.Choice = t.mendedChoice(at.Choice)
	to := together
	if at.View == PickObject {
		to = picking
	}
	t.sidesOfObjects(at).mend(to, at.View == SideBySide || at.View == PickObject)
}

func (t collectionTopic) Enter() { t.at().View = AllObjects }
func (t collectionTopic) Lead()  { t.at().View = AllObjects }

func (t collectionTopic) Called() string {
	if t.at().View == Choosing {
		return "Choosing objects"
	}
	if said := t.choiceInWords(t.at().Choice); said != "" {
		return "Objects: " + said
	}
	return Collection.String()
}

func (t collectionTopic) Entries() []atlas.Findable[Page] { return t.objectEntries() }

// CollectionCard is an object as a list has it: At is its place among all of them and Held says
// that there is a photograph of it.
type CollectionCard struct {
	At   int
	ID   string
	Held bool
	atlas.Exhibit
}

// CollectionPage is the objects by date (FR-038). First is the place in the list of the one last
// looked at. Said tells which they are and how many, empty where all are listed; None is said
// where none fits (FR-040).
type CollectionPage struct {
	Of         []CollectionCard
	First      int
	Said, None string
}

// TheCollection is that page.
func (d *Desk) TheCollection() (page CollectionPage) {
	at := d.page.Collection
	of := d.objectsChosen(at.Choice)
	for _, o := range of {
		page.Of = append(page.Of, d.collectionCard(o))
	}
	page.First = max(0, slices.Index(of, d.object()))
	words := d.choiceInWords(at.Choice)
	switch {
	case len(of) == 0 && words == "": // one that a page of another subject made
		page.None = "No object of this kind is held."
	case len(of) == 0:
		page.None = "No object fits: " + words + ". The choices are kept: change them or clear them all."
	case words != "":
		page.Said = atlas.HowMany(len(of), "object") + ": " + words + "."
	}
	return page
}

func (d *Desk) collectionCard(o *collection.Object) CollectionCard {
	return CollectionCard{At: d.Collection.Objects.Place(o.ID), ID: o.ID, Held: o.Picture != nil, Exhibit: atlas.Exhibit{
		Name: o.Name, Short: atlas.InShort(o.Name), Notice: o.Notice, Date: or(o.Date, noDateKnown), Museum: or(o.Museum, noMuseumKnown),
	}}
}

// SeeObjectAt shows the object in place i of them all.
func (d *Desk) SeeObjectAt(i int) { d.SeeObject(d.Collection.Objects.All()[i].ID) }
