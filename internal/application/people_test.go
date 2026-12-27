package application_test

import (
	"slices"
	"strings"
	"testing"

	. "luminarium/internal/application"
	"luminarium/internal/domain/people"
	"luminarium/testkit"
)

// FR-052: the people stand by birth and the institutions after them; each says when and what.
func TestThePeopleAndTheInstitutions(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(People)
	page := d.ThePeople()
	same(t, "the people", len(page.People), 45)
	same(t, "the institutions", len(page.Houses), 10)
	for i, c := range slices.Concat(page.People, page.Houses) {
		same(t, c.ID+" says when and what", c.Life != "" && c.Role != "", true)
		d.SeePersonAt(i)
		same(t, "it opens its page", d.Page().People.Person, c.ID)
	}
	d.First()
	same(t, "the list opens at the one last looked at", d.ThePeople().Chosen, 54)
	same(t, "a founding no source gives", page.Houses[8].Life, "founding date not known")
	d.SeePersonAt(0)
	d.Move(-1)
	same(t, "round again", d.Page().People.Person, page.Houses[9].ID)
	d.First()
	at := d.Page()
	d.Move(1)
	same(t, "the list has no arrows", d.Page(), at)
}

// FR-053: a page has the dates, the words, the moments and what they lead to; an object only where
// its museum's record names the maker.
func TestAPersonsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, p := range d.People.All() {
		d.SeePerson(p.ID)
		page := d.ThePerson()
		same(t, "its title", d.Head().Title, p.Name)
		same(t, p.ID+" is told of", page.Told != "" && page.Life != "", true)
		same(t, "its article", d.Article(), p.Article)
		same(t, "its moments", len(page.Moments), len(d.Moments.With(p.ID)))
		same(t, "whose portrait", strings.Contains(d.Head().Credit, "Portrait: "), page.Held)
		same(t, "a notebook", d.Head().Notes, "Notes")
		same(t, p.ID+": its objects", strings.Count(seeAlso(page.Also), "Object: "), len(d.Collection.By(p.ID)))
		for i, name := range page.Also {
			d.SeePerson(p.ID)
			d.FollowPerson(i)
			same(t, name+" leads on", d.Page().Subject != People, true)
			if strings.HasPrefix(name, "Object: ") {
				same(t, "its record names "+p.ID, slices.Contains(d.Collection.Objects.One(d.Page().Collection.Object).Makers, p.ID), true)
			}
		}
	}
	d.SeePerson("townes")
	same(t, "Townes leads to", seeAlso(d.ThePerson().Also), "Ammonia maser; How it works; The maser before the laser")
	same(t, "his credit", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Portrait: Woodruff T. Sullivan III, CC BY 4.0.")
}

// FR-054: a portrait made after the sitter's life says so; one that shows more people says that
// its source does not mark which is meant.
func TestWhatIsSaidOfAPortrait(t *testing.T) {
	t.Parallel()
	d := opened()
	var later, several []string
	for _, c := range d.ThePeople().People {
		switch d.SeePerson(c.ID); {
		case c.Under == "imagined later":
			later = append(later, c.ID)
		case d.ThePerson().Note != "":
			several = append(several, c.ID+": "+d.ThePerson().Note)
		}
	}
	same(t, "imagined later", seeAlso(later), "ibn-al-haytham")
	same(t, "with others", seeAlso(several), "basov: The photograph shows several people. Its source does not mark which one is Nikolay Basov.")
}

// FR-055: who invented the laser is said to be disputed, with the words of two sources; so is what
// else is not settled.
func TestWhatIsDisputed(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]struct {
		over  string
		words int
	}{
		"townes": {"Who invented the laser is disputed", 2}, "gould": {"Who invented the laser is disputed", 2}, "maiman": {"Who invented the laser is disputed", 2},
		"losev": {"What is not settled", 1}, "newton": {"", 0},
	} {
		d.SeePerson(id)
		page := d.ThePerson()
		same(t, id, page.Disputed, want.over)
		same(t, id, len(page.Credit), want.words)
		for _, w := range page.Credit {
			same(t, id+" has words", w.Words != "" && (w.From != "") == (want.words > 1), true)
		}
	}
}

// FR-005, FR-014: somebody of whom no date is known is listed so; a name finds its page.
func TestFindingAPerson(t *testing.T) {
	t.Parallel()
	d := opened()
	rows := d.Find("swan").Rows
	d.Look(rows[0].At)
	found := map[Subject]bool{}
	for _, r := range rows {
		d.Look(r.At)
		found[d.Page().Of()] = true
	}
	same(t, "Swan and what he did", found[People] && found[Timeline], true)
	none := overPeople(testkit.NewOwn(), people.Person{ID: "nobody", Name: "Nobody"}, people.Person{ID: "house", Name: "House", House: true})
	page := none.ThePeople()
	same(t, "no dates", page.People[0].Life, "dates not known")
	same(t, "no place", page.Houses[0].Role, "place not known")
}
