package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/people"
)

// PeopleView is a page of this subject. What is kept has its number, so a new one goes at the end.
type PeopleView int

const (
	Everybody PeopleView = iota
	OnePerson
	peopleViews
)

// PeopleAt is where the reader is among the people and the institutions. Person is the ID of the
// one last looked at.
type PeopleAt struct {
	View   PeopleView
	Person string
}

// peopleTopic is the desk as this subject uses it.
type peopleTopic struct{ ofSubject }

func (t peopleTopic) at() *PeopleAt { return &t.page.People }
func (t peopleTopic) one() bool     { return t.at().View == OnePerson }

func (t peopleTopic) Heading() string {
	if t.one() {
		return t.person().Name
	}
	return People.String()
}

func (t peopleTopic) Basis() string { return sourced }

func (t peopleTopic) Credits() string {
	if !t.one() {
		return "Names and dates: " + credits.Wikipedia + ". Each portrait is credited on its person's page."
	}
	p := t.person()
	said := "Words: " + credits.Line(p.Words) + "."
	if p.Portrait != nil {
		said += " " + portraitCredit(p)
	}
	return said
}

func (t peopleTopic) Reading() string {
	if t.one() {
		return t.person().Article
	}
	return ""
}

func (t peopleTopic) Mend(p *Page) {
	at := &p.People
	if at.View < 0 || at.View >= peopleViews || at.View == OnePerson && t.Desk.People.One(at.Person) == nil {
		at.View = Everybody
	}
}

func (t peopleTopic) Enter() { t.at().View = Everybody }
func (t peopleTopic) Lead()  { t.at().View = Everybody }

// Step goes round the people by their births with the institutions after them.
func (t peopleTopic) Step(n int) {
	if at := t.at(); t.one() {
		at.Person = t.Desk.People.Beside(at.Person, n)
	}
}

func (t peopleTopic) Called() string { return t.Heading() }

func (t peopleTopic) Matter() (atlas.Thing, bool) {
	if !t.one() {
		return atlas.Thing{}, false
	}
	p := t.person()
	sort := "Person"
	if p.House {
		sort = "Institution"
	}
	return atlas.Thing{Key: "person/" + p.ID, Name: p.Name, Sort: sort}, true
}

func (t peopleTopic) Entries() (all []atlas.Findable[Page]) {
	of := t.Desk.People.All()
	for i := range of {
		p := &of[i]
		all = append(all, atlas.Findable[Page]{
			Name: p.Name, Under: People.String() + ": " + atlas.Shortened(or(p.Role, lifeOf(p)), underLetters),
			Page: Page{Subject: People, People: PeopleAt{View: OnePerson, Person: p.ID}},
		})
	}
	return all
}

func (t peopleTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	var without []string
	for _, p := range t.Desk.People.All() {
		of = append(append(of, p.Words...), p.Credit...)
		if p.Portrait == nil && !p.House {
			without = append(without, p.Name)
		}
	}
	return People.String(), append([]string{
		"The people stand by birth, the institutions by founding. One whose founding no source gives stands last. Their dates and words are those of the articles they come from; the few words under a name were written for this app from them.",
		fmt.Sprintf("Portraits are held of %d of the %d people. Of these no free one without doubt was found: %s.", len(t.Desk.People.Houses(false))-len(without), len(t.Desk.People.Houses(false)), strings.Join(without, "; ")),
		"The objects a person's page leads to are those whose museum's record names that person as the maker. No other object is laid to anybody.",
		collectedOn,
	}, credits.Sources(of)...)
}

// person is the one last looked at.
func (d *Desk) person() *people.Person { return d.People.One(d.page.People.Person) }

// Under is said of two sorts of portrait: one made after the sitter's life (FR-054) and one that
// shows more people.
const (
	imaginedLater = "imagined later"
	showsSeveral  = "The photograph shows several people. Its source does not mark which one is %s."
)

// amongOthers are the people whose portraits show others too. No record says so: it was seen in the
// pictures.
var amongOthers = []string{"basov"}

// portraitNote is what stands under a portrait; empty for nothing.
func portraitNote(p *people.Person) string {
	switch {
	case p.Portrait == nil:
		return ""
	case p.Portrait.Later:
		return imaginedLater
	case slices.Contains(amongOthers, p.ID):
		return "several people"
	}
	return ""
}

// portraitCredit names whoever made a portrait, with its licence. It may be a painting, so it is
// called what it is of all of them.
func portraitCredit(p *people.Person) string {
	return "Portrait: " + credits.Maker(p.Portrait.Picture.Maker) + ", " + p.Portrait.Picture.Licence + "."
}

// lifeOf is a person's dates or those of a house's founding.
func lifeOf(p *people.Person) string {
	if p.House {
		return or(p.Life, "founding date "+NotKnown)
	}
	return or(p.Life, "dates "+NotKnown)
}

// PersonCard is somebody in the list (FR-052): Role is where a house is. Held says that there is
// a portrait, Under what is said of it.
type PersonCard struct {
	ID, Name, Life, Role string
	Held                 bool
	Photograph, Under    string
}

// PeoplePage is the people by birth and the institutions by founding (FR-052). Chosen is the place
// of the one last looked at, the houses counted after the people.
type PeoplePage struct {
	People, Houses []PersonCard
	Chosen         int
}

// ThePeople is that page.
func (d *Desk) ThePeople() (page PeoplePage) {
	of := d.People.All()
	for i := range of {
		p := &of[i]
		card := PersonCard{ID: p.ID, Name: p.Name, Life: lifeOf(p), Role: p.Role, Held: p.Portrait != nil, Photograph: p.Photograph(), Under: portraitNote(p)}
		if p.House {
			card.Role = or(p.Place, noPlaceKnown)
			page.Houses = append(page.Houses, card)
			continue
		}
		page.People = append(page.People, card)
	}
	page.Chosen = max(0, slices.IndexFunc(append(slices.Clone(page.People), page.Houses...), func(c PersonCard) bool { return c.ID == d.page.People.Person }))
	return page
}

// SeePersonAt opens the page of the one in place i of that list.
func (d *Desk) SeePersonAt(i int) {
	page := d.ThePeople()
	d.SeePerson(append(page.People, page.Houses...)[i].ID)
}

// PersonPage is somebody or a house (FR-053). Disputed stands over the words of Credit about what
// the sources do not agree on (FR-055), empty for nothing. Note is said under the portrait's page
// where it shows others too.
type PersonPage struct {
	PersonCard
	Told     string
	Note     string
	Disputed string
	Credit   []ToldBy
	Moments  []atlas.Happened
	Also     []string
	Article  bool
}

// laserDisputed stands over what two sources say of who invented the laser.
const laserDisputed = "Who invented the laser is disputed"

// ThePerson is that page.
func (d *Desk) ThePerson() PersonPage {
	p, list := d.person(), d.ThePeople()
	page := PersonPage{PersonCard: append(list.People, list.Houses...)[list.Chosen], Also: d.personWays(p).Names(), Article: p.Article != ""}
	var told []string
	for _, w := range p.Words {
		told = append(told, w.Sentences...)
	}
	page.Told = strings.Join(told, " ")
	if slices.Contains(amongOthers, p.ID) && p.Portrait != nil {
		page.Note = fmt.Sprintf(showsSeveral, p.Name)
	}
	for _, w := range p.Credit {
		page.Credit = append(page.Credit, toldBy(w))
	}
	switch {
	case len(page.Credit) > 0:
		page.Disputed = laserDisputed
	case p.Disputed != "":
		page.Disputed, page.Credit = NotSettled, []ToldBy{{Words: p.Disputed}}
	}
	for _, m := range d.Moments.With(p.ID) {
		page.Moments = append(page.Moments, d.happenedAt(m))
	}
	return page
}

// personWays are the kinds that a person's moments tell of, how those work, the objects whose
// records name that person as the maker and the stories (FR-053).
func (d *Desk) personWays(p *people.Person) (out atlas.Ways) {
	with := d.Moments.With(p.ID)
	var ids []string
	for _, m := range with {
		for _, id := range m.Kinds {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	out = d.madeWays(d.waysOfKinds(nil, ids), d.Collection.By(p.ID))
	for _, at := range d.storiesOf(with) {
		out = append(out, atlas.Way{Name: at.story.Name, See: at.see})
	}
	return out
}

// FollowPerson goes where way i of the one showing leads.
func (d *Desk) FollowPerson(i int) { d.personWays(d.person())[i].See() }
