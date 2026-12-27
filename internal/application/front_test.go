package application_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	commonkit "remarkablepro-common/testkit"

	. "luminarium/internal/application"
	"luminarium/internal/domain/collection"
	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/lasers"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/moments"
	"luminarium/internal/domain/optics"
	"luminarium/internal/domain/people"
	"luminarium/internal/domain/pixels"
	"luminarium/internal/domain/science"
	"luminarium/internal/domain/spectrum"
	"luminarium/testkit"
)

// over is a desk with these objects and nothing else that the front page shows.
func over(own *testkit.Own, all ...collection.Object) *Desk {
	return holding(own, nil, all)
}

// overPeople is one with these people and nothing else.
func overPeople(own *testkit.Own, all ...people.Person) *Desk { return holding(own, all, nil) }

func holding(own *testkit.Own, lives []people.Person, objects []collection.Object) *Desk {
	return Open(Sources{
		Kinds: kinds.New(nil, nil), Collection: collection.New(nil, objects), Mechanisms: mechanisms.New(nil, nil), Pixels: pixels.New(nil), Spectrum: spectrum.New(nil, nil, nil),
		Lasers: lasers.New(nil, nil), Moments: moments.New(nil, nil), People: people.New(lives), Science: science.New(nil, nil), Optics: optics.New(nil), Detectors: optics.NewDetectors(nil, nil),
	}, own.Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
}

// told is an object of which enough is told for it to have its day.
func told(id string) collection.Object {
	return collection.Object{ID: id, Name: "Lamp " + id, Strong: true, Picture: &cited.Picture{}, Words: &cited.Words{Sentences: []string{strings.Repeat("a", 40), "More of it."}}}
}

// FR-019: every object with a strong photograph and words that fit comes once before any comes
// twice, whatever the clock says; a date gives the same one on every start.
func TestTheObjectOfTheDay(t *testing.T) {
	t.Parallel()
	const least = 4 * 7 // days in weeks
	for _, start := range []dates.Date{testkit.Today, {Year: 1969, Month: time.November, Day: 3}, {Year: 1, Month: time.January, Day: 1}, {}} {
		d := opened()
		seen, turn := map[string]bool{}, 0
		for n := range len(d.Collection.Objects.All()) {
			d.own.Day = start.AddDays(n)
			of := d.TheFront().Day
			if again := d.TheFront().Day; again != of {
				t.Fatalf("%v has %s and %s", d.own.Day, of.ID, again.ID)
			}
			if seen[of.ID] && turn == 0 {
				turn = n
			}
			seen[of.ID] = true
			o := d.Collection.Objects.One(of.ID)
			same(t, of.ID+" is an original with a strong photograph", o.Strong && o.Notice == "" && o.Picture != nil, true)
			same(t, "what is said of it", of.Name != "" && of.Date != "" && of.Museum != "" && of.Told != "", true)
		}
		same(t, "none came twice before the last", turn, len(seen))
		same(t, "enough of them for four weeks", len(seen) >= least, true)
	}
}

// FR-005, FR-019: what is told of it; where no object has all it takes there is none.
func TestWhatIsToldOfTheDay(t *testing.T) {
	t.Parallel()
	o := told("a")
	o.Museum = "The Met"
	same(t, "the day", over(testkit.NewOwn(), o).TheFront().Day, DayTile{ID: "a", Name: "Lamp a", Date: NotKnown, Museum: "The Met", Told: strings.Repeat("a", 40) + " More of it."})
	o.Name, o.Words = "Lamp Stand with Dragons with Tails", &cited.Words{Sentences: []string{strings.Repeat("a", 100), strings.Repeat("b", 80), "c."}}
	of := over(testkit.NewOwn(), o).TheFront().Day
	same(t, "its name in two", of.Name+"/"+of.With, "Lamp Stand/with Dragons with Tails")
	same(t, "no sentence after one that is too long", of.Told, strings.Repeat("a", 100))
	for what, less := range map[string]func(*collection.Object){
		"with a weak photograph": func(o *collection.Object) { o.Strong = false },
		"a model":                func(o *collection.Object) { o.Notice = "Patent model" },
		"with none":              func(o *collection.Object) { o.Picture = nil },
		"with no words":          func(o *collection.Object) { o.Words = nil },
		"with little told":       func(o *collection.Object) { o.Words = &cited.Words{Sentences: []string{"It is old."}} },
		"with a long start":      func(o *collection.Object) { o.Words = &cited.Words{Sentences: []string{strings.Repeat("a", 181)}} },
	} {
		bad := told("a")
		less(&bad)
		same(t, what, over(testkit.NewOwn(), bad).TheFront().Day, DayTile{})
	}
}

// FR-001, FR-034: the drawings of the tiles are made of what is built in and has a photograph; the
// page says what no panel can show.
func TestWhatTheTilesShow(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheFront()
	for _, id := range append(of.Lamps, of.Objects...) {
		o := d.Collection.Objects.One(id)
		same(t, id, o != nil && o.Picture != nil, true)
	}
	same(t, "three faces", len(of.Faces), 3)
	for _, p := range d.People.All() {
		if slices.Contains(of.Faces, p.Photograph()) {
			same(t, p.ID, p.Portrait != nil && !p.Portrait.Later, true)
		}
	}
	same(t, "a layout, the hues and a laser", of.Pixels != nil && len(of.Hues) == 7 && of.Laser != nil, true)
	same(t, "a mark for each moment", len(of.Years), len(d.Moments.All()))
	same(t, "the panel", of.Panel, "This panel shows neither the true colour nor the brightness of light.")
	same(t, "no laser where none is built in", over(testkit.NewOwn()).TheFront().Laser == nil, true)
}
