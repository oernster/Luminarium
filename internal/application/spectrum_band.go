package application

import (
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/people"
	"luminarium/internal/domain/spectrum"
)

// bandShown is a band with the sentences its page has.
type bandShown struct{ *spectrum.Band }

// The fewest letters that a sentence beside a label says enough in.
const leastBeside = 60

// standsAlone reports whether a sentence stands well on a page of short ones: a dash with a space beside it
// parts one into pieces.
func standsAlone(s string) bool {
	return !strings.Contains(s, " \u2013") && !strings.Contains(s, "\u2013 ") && !strings.Contains(s, " \u2014")
}

// sentenceThat is the first of some words that will do; the first of them all where none does.
func sentenceThat(of []cited.Words, will func(string) bool) (one cited.Words) {
	for _, w := range of {
		for _, s := range w.Sentences {
			if will(s) {
				return cited.Words{Sentences: []string{s}, From: w.From}
			}
			if one.Sentences == nil {
				one = cited.Words{Sentences: []string{s}, From: w.From}
			}
		}
	}
	return one
}

// shortestWords is the shortest of some words that says enough and stands alone, else the first of them.
func shortestWords(of []cited.Words) cited.Words {
	least := math.MaxInt
	for _, w := range of {
		for _, s := range w.Sentences {
			if n := utf8.RuneCountInString(s); n >= leastBeside && standsAlone(s) {
				least = min(least, n)
			}
		}
	}
	return sentenceThat(of, func(s string) bool { return standsAlone(s) && utf8.RuneCountInString(s) == least })
}

// ofHealth says that a sentence tells of what light does to people.
func ofHealth(s string) bool { return strings.Contains(s, "health") }

func (b bandShown) is() cited.Words   { return sentenceThat(b.Is, standsAlone) }
func (b bandShown) harm() cited.Words { return sentenceThat(b.Harm, ofHealth) }

// made and used are the sentences of its page on what gives it and what it serves (FR-032).
func (b bandShown) made() cited.Words { return shortestWords(b.Made) }
func (b bandShown) used() cited.Words { return shortestWords(b.Used) }

// words are all that its page has.
func (b bandShown) words() []cited.Words {
	all := []cited.Words{b.is(), b.harm(), b.made(), b.used()}
	return slices.DeleteFunc(all, func(w cited.Words) bool { return w.Sentences == nil })
}

// sentencesOf is what some words say.
func sentencesOf(w cited.Words) string { return strings.Join(w.Sentences, " ") }

// Face is a portrait with whose it is.
type Face struct {
	Key, Name  string
	What, When string // what they did for the band; empty where the data has none
	Later      string // said of a portrait imagined after their life (FR-054)
}

// BorderOnChart is what one source calls a band. An end left open is 0.
type BorderOnChart struct {
	Source, Given string
	Axis          spectrum.Axis
}

// BordersPage is how the sources set the borders of a band (FR-033). Begins and Ends are the
// stretches in which they differ; one of no length says that they do not.
type BordersPage struct {
	Heading, Named string // Named is the band
	Axis           spectrum.Axis
	Marks          []AxisMark
	Of             []BorderOnChart
	Shorter        string // the band of the shorter waves; empty for none
	Longer         string
	Begins, Ends   spectrum.Axis
	Differ, ByWhat string // what to mind of a border; ByWhat is empty for a border that waves set
	Open           string // what an end is that a source leaves open; empty where none does
}

// BandPage is one band (FR-032).
type BandPage struct {
	Name, Is string
	Found    string // how it was found
	Face     *Face
	Borders  *BordersPage
	Serves   []atlas.Row // that of DetectedBy has no words: FoundBy stands there
	Harm     string
	Limits   string
	FoundBy  []string // the detectors that serve it (FR-091)
	Also     []string
	Must     int // how many of those are the people and moments joined to it; the others are the bands beside it
	Article  bool
}

// DetectedBy is the line of a band's page that has the detectors.
const DetectedBy = "Detected by"

const (
	endsOpen      = "A point: that source leaves the end open."
	bordersDiffer = "Here the sources differ: a border is a convention."
	limitsExist   = "Limits exist; none is given here."
)

// byOrigin is the band whose rays are told from those of its neighbour by where they come from
// rather than by their length.
const byOrigin = "gamma-rays"

// TheBand is that page.
func (d *Desk) TheBand() BandPage {
	b := d.band()
	page := BandPage{Name: b.Name, Is: sentencesOf(b.is()), Borders: d.bordersOf(b.Band), Harm: sentencesOf(b.harm()), Limits: limitsExist, Also: d.waysFromBand(b.Band).Names(), Article: b.Article != ""}
	if b.Axis.From < spectrum.Seen.From || b.Axis.To > spectrum.Seen.To {
		page.Limits = unseen(b.Name, ofHealth(page.Harm)) + " " + limitsExist
	}
	for _, f := range d.Detectors.Serving(b.ID) {
		page.FoundBy = append(page.FoundBy, f.Name)
	}
	page.Serves = []atlas.Row{atlas.Plain("Made by", sentencesOf(b.made())), atlas.Plain(DetectedBy, ""), atlas.Plain("Used for", sentencesOf(b.used()))}
	event := b.first(nil)
	if p := d.faceOf(b.Band); p != nil {
		page.Face = &Face{Key: p.Photograph(), Name: p.Name}
		if p.Portrait.Later {
			page.Face.Later = imaginedLater
		}
		if event = b.first(p); event != nil {
			page.Face.What, page.Face.When = event.What, event.Year
		}
	}
	page.Must = len(page.Also)
	for _, n := range []int{1, -1} {
		if d.bandBeside(b.Band, n) != nil {
			page.Must--
		}
	}
	if event != nil {
		page.Found = sentencesOf(event.Words)
	}
	return page
}

// namesMany reports whether a band has the name of more than one thing, as X-rays.
func namesMany(name string) bool { return strings.HasSuffix(name, "s") }

// inASentence is a band's name as it stands within one: X-rays keep their letter.
func inASentence(name string) string {
	if strings.HasPrefix(name, "X-") {
		return name
	}
	return strings.ToLower(name)
}

// unseen says that nobody sees a band; it may harm where its source tells of health.
func unseen(name string, harms bool) string {
	it := "it"
	if namesMany(name) {
		it = "they"
	}
	name = inASentence(name)
	if harms {
		return "Nobody sees " + name + ", yet " + it + " can harm."
	}
	return "Nobody sees " + name + "."
}

// first is the first of its events, else the first that somebody did; nil for none. The sources do
// not always give all of a name, so the last part of it says who it was.
func (b bandShown) first(p *people.Person) *spectrum.Event {
	last := func(name string) string { return name[strings.LastIndex(name, " ")+1:] }
	for i, e := range b.Firsts {
		if p == nil || last(e.Who) == last(p.Name) {
			return &b.Firsts[i]
		}
	}
	return nil
}

// faceOf is the first of a band's people with a portrait; nil for none.
func (d *Desk) faceOf(b *spectrum.Band) *people.Person {
	for _, id := range b.People {
		if p := d.People.One(id); p != nil && p.Portrait != nil {
			return p
		}
	}
	return nil
}

// bandBeside is the band n places from one towards the shorter waves; nil past either end.
func (d *Desk) bandBeside(b *spectrum.Band, n int) *spectrum.Band {
	all := d.Spectrum.All()
	if i := d.Spectrum.Place(b.ID) + n; i >= 0 && i < len(all) {
		return &all[i]
	}
	return nil
}

// bandInTables is the band beside one in the tables of the sources, which leave out what shares the
// places of others.
func (d *Desk) bandInTables(b *spectrum.Band, n int) *spectrum.Band {
	o := d.bandBeside(b, n)
	for o != nil && len(d.Spectrum.Of(o.ID)) == 0 {
		o = d.bandBeside(o, n)
	}
	return o
}

// bordersOf is how the sources set the borders of a band. One that no table has shows those that the
// source of its words gives.
func (d *Desk) bordersOf(b *spectrum.Band) *BordersPage {
	of := d.Spectrum.Of(b.ID)
	if len(of) == 0 {
		name, _, _ := strings.Cut(b.Is[0].From.Name, ":")
		of = []spectrum.Called{{By: &spectrum.Borders{Name: name}, Border: spectrum.Border{Given: b.Range, Axis: b.Axis}}}
	}
	page := &BordersPage{Heading: "Where it begins and ends", Named: b.Name, Axis: spectrum.Around(of)}
	if namesMany(b.Name) {
		page.Heading = "Where they begin and end"
	}
	page.Marks = marksOf(page.Axis, spectrum.Wavelength)
	page.Begins, page.Ends = spectrum.Differ(of)
	for _, c := range of {
		page.Of = append(page.Of, BorderOnChart{Source: c.By.Name, Given: givenIn(c), Axis: c.Axis})
		if c.Axis.From == 0 || c.Axis.To == 0 {
			page.Open = endsOpen
		}
	}
	shorter, longer := d.bandInTables(b, 1), d.bandInTables(b, -1)
	if shorter != nil {
		page.Shorter = inASentence(shorter.Name)
	}
	if longer != nil {
		page.Longer = inASentence(longer.Name)
	}
	if page.Begins.From != page.Begins.To || page.Ends.From != page.Ends.To {
		page.Differ = bordersDiffer
	}
	for _, o := range []*spectrum.Band{b, shorter} {
		if o != nil && o.ID == byOrigin {
			page.ByWhat = sentencesOf(sentenceThat(o.Is, func(s string) bool { return strings.Contains(s, "origins") }))
		}
	}
	return page
}

// givenIn is what a source gives for a band. Powers of ten and long figures are told with a prefix,
// which says the same in the room there is.
func givenIn(c spectrum.Called) string {
	if !strings.ContainsAny(c.Given, "×") && !strings.Contains(c.Given, "meters") && !strings.Contains(c.Given, "000 ") {
		return c.Given
	}
	from, to := "", ""
	if c.Axis.From > 0 {
		from = markedIn(spectrum.Wavelength, c.Axis.From, markDigits)
	}
	if c.Axis.To > 0 {
		to = markedIn(spectrum.Wavelength, c.Axis.To, markDigits)
	}
	switch {
	case from == "":
		return "under " + to
	case to == "":
		return "over " + from
	}
	return from + " to " + to
}

// waysFromBand are the people who found it, the moments it was found at and the bands beside it
// (FR-032).
func (d *Desk) waysFromBand(b *spectrum.Band) (out atlas.Ways) {
	for _, id := range b.People {
		if p := d.People.One(id); p != nil {
			out = append(out, atlas.Way{Name: p.Name, See: func() { d.SeePerson(id) }})
		}
	}
	for _, id := range b.Moments {
		if m := d.Moments.One(id); m != nil {
			out = append(out, atlas.Way{Name: m.Label, See: func() { d.SeeMoment(id) }})
		}
	}
	for _, n := range []int{1, -1} {
		if o := d.bandBeside(b, n); o != nil {
			out = append(out, atlas.Way{Name: o.Name, See: func() { d.SeeBand(o.ID) }})
		}
	}
	return out
}

// FollowFinder goes to detector i of those that serve the band showing.
func (d *Desk) FollowFinder(i int) { d.SeeDetector(d.Detectors.Serving(d.page.Spectrum.Band)[i].ID) }

// FollowBand goes where way i of the band showing leads.
func (d *Desk) FollowBand(i int) { d.waysFromBand(d.band().Band)[i].See() }
