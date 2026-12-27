package application

import (
	"cmp"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/keyed"

	"luminarium/internal/domain/collection"
)

// ChoiceBy is one of the headings the objects are chosen under.
type ChoiceBy int

const (
	ByFamily ChoiceBy = iota
	ByRegion
	ByCentury
	ByMuseum
	ChoicesBy                  // how many there are to choose under
	byKind         = ChoicesBy // chosen by the pages that lead here alone
	choiceHeadings = byKind + 1
)

// notRecorded stands for a value that an object's record does not give.
const notRecorded = "not recorded"

// taken is the choice as the shared headings have it, in the order of ChoiceBy.
func (c Choice) taken() []keyed.Names {
	return []keyed.Names{ByFamily: c.Family, ByRegion: c.Region, ByCentury: c.Century, ByMuseum: c.Museum, byKind: c.Kind}
}

func choiceOf(taken []keyed.Names) Choice {
	return Choice{Family: taken[ByFamily], Region: taken[ByRegion], Century: taken[ByCentury], Museum: taken[ByMuseum], Kind: taken[byKind]}
}

// museumsInShort are the museums whose names have no room on a button. An object's page gives them
// whole.
var museumsInShort = map[string]string{
	"Cooper Hewitt, Smithsonian Design Museum":                           "Cooper Hewitt",
	"Leonardo da Vinci National Museum of Science and Technology, Milan": "Leonardo da Vinci museum, Milan",
}

// choiceHeads are what the objects are chosen by. What a record does not tell stands under Not
// known, the last of its heading (FR-039).
func (d *Desk) choiceHeads() atlas.Headings[collection.Object] {
	families := d.Collection.Families
	family := func(value string) string {
		if f := families.One(value); f != nil {
			return f.Name
		}
		return recorded(value)
	}
	kind := func(value string) string {
		if k := d.Kinds.Kinds.One(value); k != nil {
			return k.Name
		}
		return recorded(value)
	}
	unknownLast := func(then func(a, b atlas.Valued) int) func(a, b atlas.Valued) int {
		last := func(v atlas.Valued) int {
			if v.Value == notRecorded {
				return 1
			}
			return 0
		}
		return func(a, b atlas.Valued) int { return cmp.Or(cmp.Compare(last(a), last(b)), then(a, b)) }
	}
	inOrder := func(a, b atlas.Valued) int { return cmp.Compare(families.Place(a.Value), families.Place(b.Value)) }
	return atlas.Headings[collection.Object]{
		ByFamily:  {Value: func(o *collection.Object) string { return or(o.Family, notRecorded) }, Called: family, Within: saidOf("family", family), Order: unknownLast(inOrder), Many: "families"},
		ByRegion:  {Value: func(o *collection.Object) string { return or(o.Region, notRecorded) }, Called: recorded, Within: saidOf("part of the world", recorded), Order: unknownLast(atlas.MostFirst), Many: "parts of the world"},
		ByCentury: {Value: (*collection.Object).Century, Called: centuryCalled, Within: centurySaid, Many: "centuries"}, // the objects stand by date, so these come in their order
		ByMuseum: {
			Value: func(o *collection.Object) string { return or(o.Museum, notRecorded) }, Order: unknownLast(atlas.MostFirst), Many: "museums",
			Called: func(value string) string { return or(museumsInShort[value], recorded(value)) }, Within: saidOf("museum", recorded),
		},
		byKind: {Value: func(o *collection.Object) string { return or(o.Kind, notRecorded) }, Called: kind, Within: saidOf("kind", kind), Many: "kinds"},
	}
}

// recorded is a value on its button.
func recorded(value string) string {
	if value == notRecorded {
		return "Not known"
	}
	return value
}

// saidOf is how a sentence has the values of a heading: by what they are called; one that no record
// gives by what it is.
func saidOf(what string, called func(string) string) func(string) string {
	return func(value string) string {
		if value == notRecorded {
			return what + " " + NotKnown
		}
		return called(value)
	}
}

func centuryCalled(value string) string {
	if value == collection.Undated {
		return recorded(notRecorded)
	}
	return value
}

func centurySaid(value string) string {
	switch value {
	case collection.Undated:
		return noDateKnown
	case dates.BeforeOurEra:
		return value
	}
	return value + " century"
}

// mendedChoice is c without what no object has.
func (d *Desk) mendedChoice(c Choice) Choice {
	return choiceOf(d.choiceHeads().Mended(d.Collection.Objects.All(), c.taken()))
}

// objectsChosen are the objects of a choice, by date.
func (d *Desk) objectsChosen(c Choice) []*collection.Object {
	by, taken := d.choiceHeads(), c.taken()
	return d.Collection.Objects.Where(func(o *collection.Object) bool { return by.Fits(o, taken) })
}

// choiceInWords says what is chosen; empty for no choice.
func (d *Desk) choiceInWords(c Choice) string {
	return d.choiceHeads().InWords(d.Collection.Objects.All(), c.taken())
}

// howChoicesWork is said beside the choices.
const howChoicesWork = "Under one heading any of the choices will do; an object has to fit every heading. Where a record does not tell, the object stands under Not known."

// ChoosePage is what the objects are chosen by: Of are the choices under each heading, by its
// ChoiceBy. AllMuseums is the way to every one of them. Told says how the choices work. Found is
// how many objects fit; Show says so on the button to them (FR-039, FR-040).
type ChoosePage struct {
	Of         [][]atlas.Option
	AllMuseums string
	Told       string
	Found      int
	Show       string
}

// TheChoices is that page.
func (d *Desk) TheChoices() ChoosePage {
	c := d.page.Collection.Choice
	by, all := d.choiceHeads(), d.Collection.Objects.All()
	page := ChoosePage{Of: by.Options(all, c.taken())[:ChoicesBy], Told: howChoicesWork, Found: len(d.objectsChosen(c))}
	if c.Kind != "" {
		page.Told = "Only objects of this kind are listed: " + by.InWords(all, Choice{Kind: c.Kind}.taken()) + ". Clear all lists the others too."
	}
	museums := 0
	for _, m := range by[ByMuseum].Choices(all) {
		if m.Value != notRecorded {
			museums++
		}
	}
	page.AllMuseums = "All " + atlas.HowMany(museums, "museum")
	switch page.Show = "Show the " + atlas.HowMany(page.Found, "object"); page.Found {
	case 0:
		page.Show = "No object fits"
	case 1:
		page.Show = "Show the one object"
	}
	return page
}

// StartChoosing goes to that page; ShowChosen from it to the objects that fit.
func (d *Desk) StartChoosing() { d.page.Subject, d.page.Collection.View = Collection, Choosing }
func (d *Desk) ShowChosen()    { d.page.Subject, d.page.Collection.View = Collection, AllObjects }

// Choose takes the choice in place i under a heading; one that was taken it leaves out.
func (d *Desk) Choose(by ChoiceBy, i int) {
	at := &d.page.Collection
	taken := at.Choice.taken()
	of := d.choiceHeads()[by].Choices(d.Collection.Objects.All())
	taken[by] = taken[by].Turned(of[i].Value)
	at.Choice = choiceOf(taken)
}

// ClearChoices lists every object again (FR-040).
func (d *Desk) ClearChoices() { d.page.Collection.Choice = Choice{} }
