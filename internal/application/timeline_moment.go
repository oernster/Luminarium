package application

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"

	"luminarium/internal/domain/collection"
	"luminarium/internal/domain/moments"
)

// ToldBy is the words of one source. Date is the one that source gives, empty but where two differ
// (FR-050); Words are empty where only its date is taken. First is the first sentence of them, for a
// page with no room for more.
type ToldBy struct{ Date, Words, First, From string }

// MomentTold is what a page tells of a moment. Over stands over its words where its sources do not
// agree, empty where they do; Unsettled is what is not settled about it.
type MomentTold struct {
	Label, Date, Sort, Place string
	Over                     string
	Told                     []ToldBy
	Unsettled                string
}

// What stands over the words of sources that do not agree.
const (
	yearsDiffer = "The sources differ on the year"
	datesDiffer = "Two sources give two dates"
	twoFigures  = "Two sources give two figures"
	// OnlyTheDate follows the name of a source of which no words are taken.
	OnlyTheDate = "; only the date is taken from it"
	// NotSettled stands over what is not.
	NotSettled = "What is not settled"
)

// overOf is what stands over the words of the moments where more than the date is not the same.
var overOf = map[string]string{"edisons-carbon-thread-burns-for-hours": twoFigures}

var yearIn = regexp.MustCompile(`\d{4}`)

// sameYear reports whether a year of one date is in the other.
func sameYear(a, b string) bool {
	of := yearIn.FindAllString(b, -1)
	return slices.ContainsFunc(yearIn.FindAllString(a, -1), func(y string) bool { return slices.Contains(of, y) })
}

// plainYear is a date that is a year alone; 0 for any other.
func plainYear(date string) int {
	year, err := strconv.Atoi(date)
	if err != nil {
		return 0
	}
	return year
}

// sourceCalled names a source under its words.
func sourceCalled(s cited.Source) string {
	if title, ok := strings.CutPrefix(s.Name, cited.FromWiki); ok {
		return "Wikipedia, article " + title
	}
	return strings.TrimSuffix(s.Name, ".")
}

func toldBy(w cited.Words) ToldBy {
	told := ToldBy{Words: strings.Join(w.Sentences, " "), From: sourceCalled(w.From)}
	if len(w.Sentences) > 0 {
		told.First = w.Sentences[0]
	}
	return told
}

// momentTold is what is told of a moment: its words, those of a source that gives another date with
// that date, once (FR-050, FR-051).
func momentTold(m *moments.Moment) MomentTold {
	out := MomentTold{Label: m.Label, Date: or(m.Date, NotKnown), Sort: m.Sort, Place: or(m.Place, noPlaceKnown), Unsettled: m.Disputed}
	for _, w := range m.Words {
		out.Told = append(out.Told, toldBy(w))
	}
	for _, o := range m.Others {
		out.Over = or(out.Over, datesDiffer)
		if !sameYear(m.Date, o.Date) {
			out.Over = yearsDiffer
		}
		if a, b := plainYear(m.Date), plainYear(o.Date); a > 0 && b > 0 && a != b {
			out.Date += " or " + o.Date
		}
		if i := slices.IndexFunc(m.Words, func(w cited.Words) bool { return w.From == o.Words.From }); i >= 0 {
			out.Told[i].Date = o.Date
			continue
		}
		one := toldBy(o.Words)
		one.Date = o.Date
		out.Told = append(out.Told, one)
	}
	if len(m.Others) > 0 {
		for i := range m.Words {
			out.Told[i].Date = or(out.Told[i].Date, m.Date)
		}
	}
	out.Over = or(overOf[m.ID], out.Over)
	return out
}

// Likeness is a picture beside a moment: what it is of is always written with it. Notice is the
// word for an object that is no original (FR-042); Under is said of a portrait, empty for nothing
// (FR-054).
type Likeness struct{ Key, Name, Notice, Under, credit string }

// MomentPage is one moment (FR-049). Record is the paper or the patent it is about, empty for none.
type MomentPage struct {
	MomentTold
	ID      string
	Record  string
	Shown   *Likeness // nil where nothing that is held shows it
	Years   []int     // those of the other moments
	Mine    []int     // those its sources give it
	Also    []string  // what it leads to
	Article bool      // there is one to read
}

// TheMoment is that page.
func (d *Desk) TheMoment() MomentPage {
	m := d.moment()
	page := MomentPage{MomentTold: momentTold(m), ID: m.ID, Record: recordInWords(m.Record), Shown: d.momentLikeness(m), Also: d.waysOfMoment(m).Names(), Article: m.Article != ""}
	for _, o := range d.Moments.All() {
		if o.ID != m.ID {
			page.Years = append(page.Years, o.Year)
		}
	}
	page.Mine = []int{m.Year}
	if y := plainYear(m.Date); y > 0 {
		page.Mine[0] = y
	}
	for _, o := range m.Others {
		if y := plainYear(o.Date); y > 0 {
			page.Mine = append(page.Mine, y)
		}
	}
	slices.Sort(page.Mine)
	return page
}

// About are n years round the moment, the first of its own near their start.
func (p MomentPage) About(n int) (first, last int) {
	const part = 6 // the share of them that comes before
	first = p.Mine[0] - (n+1)/part
	return first, first + n - 1
}

func recordInWords(r *moments.Record) string {
	if r == nil {
		return ""
	}
	parts := []string{r.Number, strings.TrimSuffix(r.Title, "."), r.Date}
	return text.Capital(r.Kind) + ": " + strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), ", ") + "."
}

// momentLikeness is the portrait of the first person of a moment that one is held of, else the
// object that stands for the first of its kinds with one.
func (d *Desk) momentLikeness(m *moments.Moment) *Likeness {
	for _, id := range m.People {
		if p := d.People.One(id); p.Portrait != nil {
			return &Likeness{Key: p.Photograph(), Name: p.Name, Under: portraitNote(p), credit: portraitCredit(p)}
		}
	}
	for _, id := range m.Kinds {
		if o := d.Collection.Objects.One(d.Kinds.Kinds.One(id).Object); o != nil && o.Picture != nil {
			return &Likeness{Key: o.ID, Name: objectInShort(o, objectLetters), Notice: o.Notice, credit: "Photograph: credited on its object's page."}
		}
	}
	return nil
}

// momentCredit names whose the words, the record and the picture are.
func (d *Desk) momentCredit(m *moments.Moment) string {
	of := slices.Clone(m.Words)
	for _, o := range m.Others {
		if len(o.Words.Sentences) > 0 {
			of = append(of, o.Words)
		}
	}
	said := "Words: " + credits.Line(of) + "."
	if shown := d.momentLikeness(m); shown != nil {
		said += " " + shown.credit
	}
	return said
}

// waysOfMoment are the people a moment is about, the kinds, how they work, the objects of those kinds
// that its people made and the stories it is in (FR-049).
func (d *Desk) waysOfMoment(m *moments.Moment) (out atlas.Ways) {
	for _, id := range m.People {
		out = append(out, atlas.Way{Name: d.People.One(id).Name, See: func() { d.SeePerson(id) }})
	}
	out = d.waysOfKinds(out, m.Kinds)
	out = d.madeWays(out, d.Collection.Objects.Where(func(o *collection.Object) bool {
		return slices.Contains(m.Kinds, o.Kind) && slices.ContainsFunc(o.Makers, func(id string) bool { return slices.Contains(m.People, id) })
	}))
	for _, at := range d.storiesOf([]*moments.Moment{m}) {
		out = append(out, atlas.Way{Name: at.story.Name, See: at.see})
	}
	return out
}

// waysOfKinds are the ways to some kinds and to how they work, which has the name of its mechanism
// where there are more.
func (d *Desk) waysOfKinds(out atlas.Ways, ids []string) atlas.Ways {
	var works []string
	for _, id := range ids {
		k := d.Kinds.Kinds.One(id)
		out = append(out, atlas.Way{Name: k.Name, See: func() { d.SeeKind(id) }})
		for _, w := range k.Mechanisms {
			if !slices.Contains(works, w) {
				works = append(works, w)
			}
		}
	}
	for _, id := range works {
		name := "How it works"
		if len(works) > 1 {
			name += ": " + d.Mechanisms.One(id).Name
		}
		out = append(out, atlas.Way{Name: name, See: func() { d.SeeMechanism(id) }})
	}
	return out
}

// madeWays are the ways to some objects.
func (d *Desk) madeWays(out atlas.Ways, of []*collection.Object) atlas.Ways {
	for _, o := range of {
		name := "Object: " + objectInShort(o, objectLetters)
		out = out.To(name, name+", "+or(o.Date, o.Number), func() { d.SeeObject(o.ID) })
	}
	return out
}

// FollowMoment goes where way i of the moment showing leads.
func (d *Desk) FollowMoment(i int) { d.waysOfMoment(d.moment())[i].See() }
