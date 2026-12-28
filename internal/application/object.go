package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"

	"luminarium/internal/domain/collection"
	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/moments"
)

// ofAnObject reports whether a page of the collection is one object's or shows objects side by
// side.
func (v CollectionView) ofAnObject() bool {
	return v == OneObject || v == SideBySide || v == PickObject
}

// OnAnObject reports whether such a page is showing.
func (d *Desk) OnAnObject() bool {
	return d.page.Subject == Collection && d.page.Collection.View.ofAnObject()
}

// objectTopic is the desk as those pages use it. What is of the whole subject is
// collectionTopic's.
type objectTopic struct{ collectionTopic }

// Heading is what an object is, over its own name.
func (t objectTopic) Heading() string {
	switch t.at().View {
	case SideBySide:
		return "Side by side"
	case PickObject:
		return "Pick an object"
	}
	return t.objectSort(t.object())
}

func (t objectTopic) Credits() string {
	switch t.at().View {
	case SideBySide:
		return t.besideCredit()
	case PickObject:
		return "Names and dates: each museum's record." + creditedOnItsPage
	}
	return objectCredit(t.object())
}

// Lead goes from picking an object back to where that was asked for, from any other of these
// pages to the list of the objects.
func (t objectTopic) Lead() {
	if t.at().View == PickObject {
		t.ObjectsBeside().Back()
		return
	}
	t.at().View = AllObjects
}

// Step goes round the objects chosen, by date; round all of them from one that is not among those.
func (t objectTopic) Step(n int) {
	at := t.at()
	if at.View != OneObject {
		return
	}
	all := t.objectsChosen(at.Choice)
	if i := slices.Index(all, t.object()); i >= 0 {
		at.Object = all[(i+n+len(all))%len(all)].ID
		return
	}
	at.Object = t.Desk.Collection.Objects.Beside(at.Object, n)
}

func (t objectTopic) Called() string {
	switch t.at().View {
	case SideBySide:
		return "Side by side: " + t.namesBeside()
	case PickObject:
		return t.Heading()
	}
	return objectInShort(t.object(), objectLetters)
}

// Matter is the object; those side by side are about no one of them (FR-016).
func (t objectTopic) Matter() (atlas.Thing, bool) {
	if t.at().View != OneObject {
		return atlas.Thing{}, false
	}
	o := t.object()
	return atlas.Thing{Key: "object/" + o.ID, Name: objectInShort(o, objectLetters), Sort: "Object"}, true
}

// object is the one last looked at; nil for none.
func (d *Desk) object() *collection.Object {
	return d.Collection.Objects.One(d.page.Collection.Object)
}

// kindOf is an object's kind; nil where its record does not tell.
func (d *Desk) kindOf(o *collection.Object) *kinds.Kind { return d.Kinds.Kinds.One(o.Kind) }

// objectSort is what an object is: its kind, else its family.
func (d *Desk) objectSort(o *collection.Object) string {
	if k := d.kindOf(o); k != nil {
		return k.Name
	}
	return d.objectFamily(o)
}

func (d *Desk) objectFamily(o *collection.Object) string {
	if f := d.Collection.Families.One(o.Family); f != nil {
		return f.Name
	}
	return NotKnown
}

// How many letters of an object's name or of the line under it have room in a list, of that line
// on a card and of each of a few names in one line.
const (
	objectLetters = 48
	underLetters  = 56
	cardLetters   = 50
	notedLetters  = 34 // of that line beside the word for what is no original
	fewLetters    = 24
)

// objectInShort is an object's name in a list: as far as its colon where the whole is too long.
func objectInShort(o *collection.Object, most int) string {
	name := o.Name
	if atlas.Shortened(name, most) != name {
		name = atlas.InShort(name)
	}
	return atlas.Shortened(name, most)
}

// What an object's lines say where its record has no date or no museum.
const (
	noDateKnown   = "date " + NotKnown
	noMuseumKnown = "museum " + NotKnown
)

// madeAndHeld is an object's date with its museum.
func madeAndHeld(o *collection.Object) string {
	return or(o.Date, noDateKnown) + ", " + or(o.Museum, noMuseumKnown)
}

// objectEntries are the objects as Find has them: by the words of their names, by whoever made
// them and by their museums' own numbers (FR-014). What is no original says so first (FR-042).
func (d *Desk) objectEntries() (all []atlas.Findable[Page]) {
	of := d.Collection.Objects.All()
	for i := range of {
		o := &of[i]
		also := []string{o.Name, o.Maker, o.Number}
		for _, id := range o.Makers {
			also = append(also, d.People.One(id).Name)
		}
		under := madeAndHeld(o)
		if o.Notice != "" {
			under = o.Notice + ". " + under
		}
		all = append(all, atlas.Findable[Page]{
			Name: objectInShort(o, objectLetters), Under: atlas.Shortened(under, underLetters),
			Also: slices.DeleteFunc(also, func(s string) bool { return s == "" }),
			Page: Page{Subject: Collection, Collection: CollectionAt{View: OneObject, Object: o.ID}},
		})
	}
	return all
}

// ObjectPage is one object (FR-041).
type ObjectPage struct {
	ID, Name string
	Held     bool   // that there is a photograph of it
	Notice   string // the word for what is no original (FR-042); empty for one that is
	Rows     []atlas.Row
	Words    []string // none where no source has any
	Also     []string // the names of the pages it leads to
}

// TheObject is the one showing.
func (d *Desk) TheObject() ObjectPage {
	o := d.object()
	page := ObjectPage{ID: o.ID, Name: o.Name, Held: o.Picture != nil, Notice: o.Notice, Also: d.objectWays(o).Names()}
	for _, r := range [][2]string{
		{"Maker", o.Maker}, {"Date", o.Date}, {"Made in", o.Place}, {"Materials", o.Materials}, {"Size", o.Size}, {"Museum", o.Museum}, {"Its number", o.Number},
	} {
		page.Rows = append(page.Rows, atlas.Plain(r[0], or(r[1], NotKnown)))
	}
	if o.Words != nil {
		page.Words = o.Words.Sentences
	}
	return page
}

// objectWays are the pages an object leads to: its kind, how that works, the people its record names
// as its makers and the stories that tell of its kind.
func (d *Desk) objectWays(o *collection.Object) (out atlas.Ways) {
	to := func(what, name string, see func()) { out = append(out, atlas.Way{Name: what + ": " + name, See: see}) }
	k := d.kindOf(o)
	if k != nil {
		to("Kind", k.Name, func() { d.SeeKind(k.ID) })
		for _, id := range k.Mechanisms {
			to("How it works", d.Mechanisms.One(id).Name, func() { d.SeeMechanism(id) })
		}
	}
	for _, id := range o.Makers {
		to("Person", d.People.One(id).Name, func() { d.SeePerson(id) })
	}
	if k != nil {
		for _, at := range d.storiesOf(d.Moments.Of(k.ID)) {
			to("Story", at.story.Name, at.see)
		}
	}
	return out
}

// toldAt is a story with the way to the first moment of it that some page is about.
type toldAt struct {
	story *moments.Story
	see   func()
}

// storiesOf are the stories that tell of some moments, each once and at the first of them.
func (d *Desk) storiesOf(some []*moments.Moment) (out []toldAt) {
	stories := d.Moments.Stories.All()
	for i := range stories {
		s := &stories[i]
		step := slices.IndexFunc(s.Moments, func(id string) bool {
			return slices.ContainsFunc(some, func(m *moments.Moment) bool { return m.ID == id })
		})
		if step >= 0 {
			out = append(out, toldAt{s, func() { d.SeeStory(s.ID, step) }})
		}
	}
	return out
}

// FollowObject opens the page in place i of those the object showing leads to.
func (d *Desk) FollowObject(i int) { d.objectWays(d.object())[i].See() }

// Where a photograph stands that somebody shared with everyone, not a museum: how its page's
// address starts and how a source of words from there does.
const (
	commons      = "Wikimedia Commons"
	onCommons    = "https://commons.wikimedia.org/"
	fromUploader = commons + ": "
)

// objectCredit names whoever gives an object's words, its record and its photograph with their
// licences, each once (FR-003). Words from Commons are their uploader's.
func objectCredit(o *collection.Object) string {
	var of []credits.Share
	if o.Words != nil {
		who := o.Words.From.Name
		if name, ok := strings.CutPrefix(who, fromUploader); ok {
			who = credits.Maker(name) + ", " + commons
		}
		of = append(of, credits.Share{What: "words", From: who, Licence: o.Words.From.Licence})
	}
	shared := strings.HasPrefix(o.Page, onCommons)
	record := credits.Share{What: "record", From: or(o.Museum, noMuseumKnown), Licence: o.Record}
	if shared {
		record.From = commons
	}
	of = append(of, record)
	if p := o.Picture; p != nil {
		who := credits.Maker(p.Maker)
		if shared {
			who += ", " + commons
		}
		of = append(of, credits.Share{What: "photograph", From: who, Licence: p.Licence})
	}
	return credits.Shared(of...)
}
