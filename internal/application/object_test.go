package application_test

import (
	"strings"
	"testing"

	. "luminarium/internal/application"
	"luminarium/internal/domain/collection"
)

const (
	edisonsLamp = "national-museum-of-american-em-252624"
	chandelier  = "cleveland-museum-of-art-1951-539"
	latern      = "the-metropolitan-museum-of-2002-391-1a-e"
	thirdLamp   = "national-museum-of-african-2017-111-5"
)

// FR-041: every object says its maker, date, place, materials, size, museum and number; else that
// they are not known. Its title is what it is.
func TestAnObjectsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, o := range d.Collection.Objects.All() {
		d.SeeObject(o.ID)
		page := d.TheObject()
		var got []string
		for _, r := range page.Rows {
			got = append(got, r.Label)
			if r.Value == "" {
				t.Errorf("%s: no %s", o.ID, r.Label)
			}
		}
		same(t, "the rows", strings.Join(got, ", "), "Maker, Date, Made in, Materials, Size, Museum, Its number")
		same(t, o.ID+": the photograph", page.Held, o.Picture != nil)
		head := d.Head()
		if head.Title == "" || head.Title == NotKnown || strings.Contains(head.Credit, "on display") {
			t.Errorf("%s: %q, %q", o.ID, head.Title, head.Credit)
		}
		if o.Region == "" {
			same(t, o.ID+": a guessed place", page.Rows[2].Value, NotKnown)
		}
		for i := range page.Also {
			d.SeeObject(o.ID)
			d.FollowObject(i)
			same(t, page.Also[i]+" leads on", d.Page().Subject != Collection, true)
		}
	}
	d.SeeObject(edisonsLamp)
	same(t, "its title", d.Head().Title, "Carbon filament lamp")
	same(t, "its bookmark", called(d), `Edison "Stopper" lamp`)
	same(t, "its credit", d.Head().Credit, "Words, record and photograph: National Museum of American History, CC0.")
	same(t, "it leads to", strings.Join(d.TheObject().Also, "; "), "Kind: Carbon filament lamp; Person: Thomas Edison; Story: The electric lamp")
	same(t, "no article", d.Article(), "")
}

// FR-003: words and photographs from Commons are laid to whoever put them there.
func TestTheCreditOfWhatIsFromCommons(t *testing.T) {
	t.Parallel()
	d := opened()
	told := 0
	for _, o := range d.Collection.Objects.All() {
		if o.Words == nil || !strings.HasPrefix(o.Words.From.Name, "Wikimedia Commons: ") {
			continue
		}
		told++
		d.SeeObject(o.ID)
		who := strings.TrimPrefix(o.Words.From.Name, "Wikimedia Commons: ")
		said := d.Head().Credit
		same(t, o.ID+": "+said, strings.Contains(said, strings.TrimSpace(who)) && strings.Contains(said, "Wikimedia Commons"), true)
	}
	same(t, "there are some", told > 0, true)
}

// FR-009, FR-016: the arrows go round; a notebook is of one object and none is of a list or of
// objects side by side.
func TestAroundTheObjects(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Collection.Objects.All()
	d.SeeObject(all[0].ID)
	d.Move(-1)
	same(t, "before the first", d.Page().Collection.Object, all[len(all)-1].ID)
	same(t, "it has a notebook", d.Head().Notes, "Notes")
	d.SeeObjectsOf(Choice{Family: "candles"})
	d.SeeObject(edisonsLamp)
	place := d.Collection.Objects.Place(edisonsLamp)
	d.Move(1)
	same(t, "from one that is not among those chosen", d.Page().Collection.Object, all[place+1].ID)
	d.First()
	same(t, "back at the list", d.Page().Collection.View, AllObjects)
	same(t, "the list has none", d.Head().Notes, "")
}

// FR-014: an object is found by a word of its name, by its maker and by its museum's number.
func TestFindingAnObject(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, typed := range []string{"stopper", "edison", "252624"} {
		found := false
		for _, r := range d.Find(typed).Rows {
			d.Look(r.At)
			found = found || d.Page().Of() == Collection && d.Page().Collection.Object == edisonsLamp
		}
		same(t, typed, found, true)
	}
}

// FR-044: two or three objects stand side by side with the same rows for all of them.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeObject(chandelier)
	d.StartCompare()
	same(t, "alone it asks for another", d.Head().Title, "Pick an object")
	same(t, "its name", called(d), "Pick an object")
	pick := d.ThePick()
	same(t, "the question", strings.HasPrefix(pick.Asks, "Which object stands beside "), true)
	seen, i := 0, 0
	for _, g := range pick.Groups {
		for _, o := range g.Of {
			same(t, "its ID by its place", pick.ID(i), o.ID)
			same(t, "it does not stand there yet", o.ID != chandelier, true)
			seen, i = seen+1, i+1
		}
	}
	same(t, "all the others", seen, 206)
	same(t, "past the last", pick.ID(i), "")
	d.ObjectsBeside().Picked(latern)
	same(t, "two", d.Head().Title, "Side by side")
	page := d.TheCompare(NothingAsked)
	same(t, "one more has room, none can go", page.More && !page.Fewer && page.Asks == "", true)
	d.ObjectsBeside().PickFor(2)
	d.ObjectsBeside().Picked(thirdLamp)
	page = d.TheCompare(WhichChanges)
	same(t, "three", len(page.Of), 3)
	same(t, "no more", page.More, false)
	same(t, "asked", page.Asks, "Which one gives way? Tap it.")
	same(t, "asked", d.TheCompare(WhichGoes).Asks, "Which one goes? Tap it.")
	var names []string
	for _, r := range page.Rows[0] {
		names = append(names, r.Name)
		same(t, r.Name, len(r.Cells), 3)
	}
	same(t, "the rows", strings.Join(names, ", "), "Date, Made in, Maker, Family, Materials, Size, Museum")
	same(t, "their licence", d.Head().Credit, "Figures: each museum's record, CC0. Each photograph is credited on its object's page.")
	same(t, "a notebook of one of them", d.Head().Notes, "")
	before := d.Page()
	d.Move(1)
	same(t, "the arrows change nothing", d.Page(), before)

	d.ObjectsBeside().PickFor(0)
	same(t, "the place is named", strings.HasPrefix(d.ThePick().Asks, "Which object takes the place of "), true)
	same(t, "its credit", strings.HasPrefix(d.Head().Credit, "Names and dates"), true)
	d.First()
	same(t, "back", d.Page().Collection.View, SideBySide)
	same(t, "its name", strings.HasPrefix(called(d), "Side by side: "), true)
	d.ObjectsBeside().TakeOut(1)
	same(t, "two are left", d.Page().Collection.Beside, [MostBeside]string{chandelier, thirdLamp})
	d.SeeObject(edisonsLamp)
	d.StartCompare()
	same(t, "it stands beside them", d.Page().Collection.Beside, [MostBeside]string{chandelier, thirdLamp, edisonsLamp})
	d.ObjectsBeside().TakeOut(0)
	d.ObjectsBeside().TakeOut(0)
	same(t, "one alone is on its own page", d.Page().Collection.View, OneObject)
	same(t, "which one", d.Page().Collection.Object, edisonsLamp)
}

// FR-007, FR-044: a kept page of objects side by side has those that are still here.
func TestObjectsSideBySideKept(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		beside [MostBeside]string
		view   CollectionView
		want   CollectionView
	}{
		{[MostBeside]string{chandelier, chandelier, latern}, SideBySide, SideBySide},
		{[MostBeside]string{chandelier, "none"}, SideBySide, OneObject},
		{[MostBeside]string{chandelier}, PickObject, PickObject},
		{[MostBeside]string{"none"}, PickObject, AllObjects},
	} {
		d := opened(Page{Subject: Collection, Collection: CollectionAt{View: c.view, Beside: c.beside}})
		d.Return(0)
		same(t, "the page", d.Page().Collection.View, c.want)
	}
}

// FR-044: a family with nothing left to pick is not listed.
func TestNothingLeftToPick(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.Collection.Objects.Where(func(o *collection.Object) bool { return o.Family == "daylight" })
	same(t, "a family of two", len(of), 2)
	d.SeeObject(of[0].ID)
	d.StartCompare()
	all := len(d.ThePick().Groups)
	d.ObjectsBeside().Picked(of[1].ID)
	d.ObjectsBeside().PickFor(2)
	page := d.ThePick()
	same(t, "one family fewer", len(page.Groups), all-1)
	same(t, "it opens at the first", page.Near, 0)
}
