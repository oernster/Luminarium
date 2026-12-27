package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "luminarium/internal/application"
	"luminarium/internal/domain/collection"
	"luminarium/testkit"
)

// choose takes the options with these names under a heading.
func choose(t *testing.T, d desk, by ChoiceBy, names ...string) {
	t.Helper()
	for _, name := range names {
		of := d.TheChoices().Of[by]
		i := slices.IndexFunc(of, func(o atlas.Option) bool { return o.Name == name })
		if i < 0 {
			t.Fatalf("no option %s", name)
		}
		d.Choose(by, of[i].At)
	}
}

// called is the name of a bookmark of the page showing.
func called(d desk) string {
	d.Keep()
	rows, _ := d.Bookmarks()
	return rows[0].Name
}

// FR-038: every object is listed by date with its museum; the undated stand last.
func TestTheObjectsByDate(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Collection)
	of := d.TheCollection()
	same(t, "how many", len(of.Of), 207)
	same(t, "of them all nothing is said", of.Said+of.None, "")
	all := d.Collection.Objects.All()
	undated := false
	for i, c := range of.Of {
		o := d.Collection.Objects.One(c.ID)
		same(t, "its place", c.At, i)
		same(t, c.ID+" has its date and its museum", c.Date != "" && c.Museum != "" && c.Name == o.Name, true)
		if undated && o.Dated {
			t.Errorf("%s is dated and stands after one that is not", c.ID)
		}
		undated = undated || !o.Dated
		if i > 0 && o.Dated && all[i-1].Year > o.Year {
			t.Errorf("%s stands before %s", all[i-1].ID, o.ID)
		}
	}
	same(t, "one that is dated to the day", slices.ContainsFunc(of.Of, func(c CollectionCard) bool { return c.Date == "6 April 1843" }), true)
	d.SeeObjectAt(41)
	d.Show(Collection)
	d.First()
	same(t, "the list opens at the one last looked at", d.TheCollection().First, 41)
}

// FR-042: an object that is no original has the word for it wherever it is listed; no other has one.
func TestWhatIsNoOriginal(t *testing.T) {
	t.Parallel()
	d := opened()
	marked := map[string]int{}
	for _, c := range d.TheCollection().Of {
		if c.Notice != "" {
			marked[c.Notice]++
		}
		d.SeeObject(c.ID)
		same(t, c.ID, d.TheObject().Notice, c.Notice)
	}
	same(t, "patent models", marked["Patent model"], 16)
	n := 0
	for _, many := range marked {
		n += many
	}
	same(t, "all of them", n, 63)
	for _, e := range d.Things() {
		if e.Page.Subject == Collection {
			if o := d.Collection.Objects.One(e.Page.Collection.Object); o.Notice != "" {
				same(t, "found with its word", strings.HasPrefix(e.Under, o.Notice), true)
			}
		}
	}
}

// FR-039: the choices of the drawing find its nine objects; under one heading any will do and an
// object has to fit every heading.
func TestChoosingObjects(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartChoosing()
	same(t, "its title", d.Head().Title, "Choose")
	same(t, "with nothing taken", d.TheChoices().Show, "Show the 207 objects")
	choose(t, d, ByFamily, "Flame and oil", "Candles")
	choose(t, d, ByRegion, "North America")
	choose(t, d, ByCentury, "18th", "19th")
	choose(t, d, ByMuseum, "The Metropolitan Museum of Art", "National Museum of American History")
	page := d.TheChoices()
	same(t, "what the button says", page.Show, "Show the 9 objects")
	same(t, "every museum", page.AllMuseums, "All 43 museums")
	d.ShowChosen()
	of := d.TheCollection()
	same(t, "how many are listed", len(of.Of), 9)
	same(t, "said", strings.HasPrefix(of.Said, "9 objects: Flame and oil or Candles; North America; 18th century or 19th century; "), true)
	same(t, "its bookmark", strings.HasPrefix(called(d), "Objects: Flame and oil or Candles"), true)
	d.Move(0)
	d.SeeObject(of.Of[8].ID)
	d.Move(1)
	same(t, "from the last of them to the first", d.Page().Collection.Object, of.Of[0].ID)
	d.First()
	same(t, "the choice stays", len(d.TheCollection().Of), 9)
	d.ClearChoices()
	same(t, "cleared", len(d.TheCollection().Of), 207)
}

// FR-039, FR-041: what a record does not tell stands under Not known, the last of its heading.
func TestWhatIsNotKnownIsAChoice(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartChoosing()
	choose(t, d, ByCentury, "BC")
	same(t, "before our era", strings.HasSuffix(d.TheCollection().Said, "objects: BC."), true)
	d.ClearChoices()
	for by, said := range map[ChoiceBy]string{ByRegion: "part of the world not known", ByCentury: "date not known", ByMuseum: "museum not known"} {
		of := d.TheChoices().Of[by]
		last := of[len(of)-1]
		same(t, "the last choice", last.Name, "Not known")
		d.Choose(by, last.At)
		same(t, "in words", d.TheCollection().Said, atlas.HowMany(last.Count, "object")+": "+said+".")
		d.ClearChoices()
	}
	for _, name := range []string{"Cooper Hewitt", "Leonardo da Vinci museum, Milan"} {
		choose(t, d, ByMuseum, name)
		same(t, "its whole name", strings.Contains(d.TheCollection().Said, name+":"), false)
		d.ClearChoices()
	}
}

// FR-040: where nothing fits, that is said with the choices, which stay; one that fits is said as
// one.
func TestNoObjectFits(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartChoosing()
	choose(t, d, ByFamily, "Masers and lasers")
	choose(t, d, ByCentury, "15th")
	page := d.TheChoices()
	same(t, "the button", page.Show, "No object fits")
	same(t, "how many", page.Found, 0)
	d.ShowChosen()
	of := d.TheCollection()
	same(t, "said", of.None, "No object fits: Masers and lasers; 15th century. The choices are kept: change them or clear them all.")
	same(t, "nothing else is", of.Said, "")
	choose(t, d, ByFamily, "Masers and lasers", "Flame and oil")
	same(t, "one choice is taken back", d.TheCollection().None, "")
	d.SeeObjectsOf(Choice{Kind: "ammonia-maser"})
	d.StartChoosing()
	same(t, "one alone", d.TheChoices().Show, "Show the one object")
	same(t, "the kind is said", strings.HasPrefix(d.TheChoices().Told, "Only objects of this kind are listed: Ammonia maser."), true)
	d.SeeObjectsOf(Choice{Kind: "not recorded"})
	same(t, "of no kind", strings.HasPrefix(d.TheCollection().Said, "48 objects: kind not known"), true)
}

// FR-007, FR-009: a choice that is of nothing here is put back; every page has its own name.
func TestACollectionPageKept(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Collection, Collection: CollectionAt{View: Choosing, Choice: Choice{Family: "none", Museum: "Museum of Nothing"}}})
	d.Return(0)
	same(t, "the choice", d.Page().Collection.Choice, Choice{})
	same(t, "its name", called(d), "Choosing objects")
	d.Show(Collection)
	d.StartChoosing()
	d.First()
	same(t, "back at the list", d.Page().Collection.View, AllObjects)
}

// FR-004, FR-018: About these figures names every museum, by its own name too where that is not
// English.
func TestAboutTheObjects(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Collection)
	var said []string
	for _, p := range d.Figures().Body {
		said = append(said, p.Text)
	}
	all := strings.Join(said, "\n")
	for _, o := range d.Collection.Objects.All() {
		for _, name := range []string{o.Museum, o.Own, o.Record} {
			if !strings.Contains(all, name) {
				t.Errorf("%s: %s is not named", o.ID, name)
			}
		}
	}
	same(t, "the day", strings.Contains(all, "26 December 2026"), true)
}

// FR-005: an object of which a record tells nothing is listed all the same; so is a collection of
// nothing.
func TestAnObjectOfWhichNothingIsTold(t *testing.T) {
	t.Parallel()
	d := over(testkit.NewOwn(), collection.Object{ID: "bare", Name: "Lamp", Page: "https://example.org/"})
	d.SeeObject("bare")
	page := d.TheObject()
	same(t, "its rows", len(page.Rows), 7)
	for _, r := range page.Rows {
		same(t, r.Label, r.Value, NotKnown)
	}
	same(t, "a photograph", page.Held, false)
	same(t, "its title", d.Head().Title, NotKnown)
	same(t, "its credit", strings.Contains(d.Head().Credit, "museum not known"), true)
	d.SeeObjectsOf(Choice{Family: "not recorded", Kind: "not recorded"})
	same(t, "said", d.TheCollection().Said, "1 object: family not known; kind not known.")
	same(t, "a family that is not known", d.TheChoices().Of[ByFamily][0].Name, "Not known")
	empty := over(testkit.NewOwn())
	same(t, "none is held", empty.TheCollection().None, "No object of this kind is held.")
}
