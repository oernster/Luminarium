package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/spectrum"
)

// SpectrumView is a page of this subject. What is kept has its number, so a new one goes at the end.
type SpectrumView int

const (
	TheAxis SpectrumView = iota
	OneBand
	spectrumViews
)

// SpectrumAt is where the reader is on the spectrum. Band is the ID of the one last looked at,
// Marked what the axis is marked with, Place the wavelength last tapped; 0 is that of the first
// start.
type SpectrumAt struct {
	View   SpectrumView
	Band   string
	Marked spectrum.Marked
	Place  spectrum.Place
}

// with is at gone to the place from has: a band takes the place on the axis and its marks with it no
// more than the axis takes the band.
func (at SpectrumAt) with(from SpectrumAt) SpectrumAt {
	at.View = from.View
	if from.View == OneBand {
		at.Band = from.Band
		return at
	}
	at.Marked, at.Place = from.Marked, from.Place
	return at
}

// place is the wavelength the axis is read at.
func (at SpectrumAt) place() spectrum.Place {
	if at.Place == 0 {
		return spectrum.FirstPlace
	}
	return at.Place
}

// spectrumTopic is the desk as this subject uses it.
type spectrumTopic struct{ ofSubject }

// onABand says that the page showing is that of one.
func (t spectrumTopic) onABand() bool { return t.page.Spectrum.View == OneBand }

func (t spectrumTopic) Basis() string {
	if t.onABand() {
		return sourced
	}
	return worked
}

func (t spectrumTopic) Heading() string {
	if t.onABand() {
		return t.band().Name
	}
	return t.of.String()
}

func (t spectrumTopic) Called() string { return t.Heading() }

// spectrumCredit names what the axis is made of.
const spectrumCredit = "Borders of the bands: NASA. Terahertz and words: " + credits.Wikipedia + ". Constants: NIST. Names of the colours: K. L. Kelly, National Bureau of Standards, 1943."

func (t spectrumTopic) Credits() string {
	if !t.onABand() {
		return spectrumCredit
	}
	b := t.band()
	out := "Words: " + credits.Line(b.words()) + "."
	if p := t.faceOf(b.Band); p != nil {
		out += " " + credits.Picture("Portrait", &p.Portrait.Picture)
	}
	return out
}

func (t spectrumTopic) Reading() string {
	if t.onABand() {
		return t.band().Article
	}
	return ""
}

func (t spectrumTopic) Mend(p *Page) {
	at := &p.Spectrum
	if at.View < 0 || at.View >= spectrumViews || at.View == OneBand && t.Desk.Spectrum.One(at.Band) == nil {
		at.View = TheAxis
	}
	if at.Marked < 0 || at.Marked >= spectrum.Marks {
		at.Marked = spectrum.Wavelength
	}
	if !at.Place.Holds() {
		at.Place = 0
	}
}

func (t spectrumTopic) Enter() { t.page.Spectrum.View = TheAxis }
func (t spectrumTopic) Lead()  { t.Enter() }

// Step goes round the bands.
func (t spectrumTopic) Step(n int) {
	if t.onABand() {
		t.SeeBand(t.Desk.Spectrum.Beside(t.page.Spectrum.Band, n))
	}
}

func (t spectrumTopic) Matter() (atlas.Thing, bool) {
	if !t.onABand() {
		return atlas.Thing{}, false
	}
	b := t.band()
	return atlas.Thing{Key: "band/" + b.ID, Name: b.Name, Sort: "Band of the spectrum"}, true
}

// Entries are the bands, each found by its article's name as well.
func (t spectrumTopic) Entries() (out []atlas.Findable[Page]) {
	for _, b := range t.Desk.Spectrum.All() {
		var also []string
		if b.Article != b.Name && b.Article != "" {
			also = []string{b.Article}
		}
		out = append(out, atlas.Findable[Page]{
			Name: b.Name, Under: t.of.String() + ": " + b.Range, Also: also, Page: Page{Subject: Spectrum, Spectrum: SpectrumAt{View: OneBand, Band: b.ID}},
		})
	}
	return out
}

func (t spectrumTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, b := range t.Desk.Spectrum.All() {
		of = append(of, bandShown{&b}.words()...)
	}
	words = []string{
		"The place on the axis goes by the power of ten of the wavelength in vacuum. Frequency and photon energy are worked out from it with the constants of CODATA. Results have at most five digits.",
		"The axis ends at one picometre and at one kilometre. The spectrum does not.",
		"The borders of the bands on the axis are those of a table of NASA. The visible part and what lies beside it are drawn from 380 to 780 nanometres, where the names of the colours end. Terahertz waves have no border in that table; theirs is the one Wikipedia gives.",
		"On the page of a band each source keeps its own borders. An end that a source leaves open is drawn open.",
		"The strip of colours is drawn in the pure colours that this panel has. " + panel,
		"The names of the colours are those of figure 1 of K. L. Kelly, Color designations for lights, 1943, read by eye. Its fourteen names were joined into seven here.",
		"Everything was read on 26 December 2026.",
	}
	for _, b := range t.Desk.Spectrum.Borders {
		words = append(words, "Borders: "+b.Name+", "+b.Address)
	}
	return t.of.String(), append(words, credits.Sources(of)...)
}

// band is the one showing.
func (d *Desk) band() bandShown { return bandShown{d.Spectrum.One(d.page.Spectrum.Band)} }

// SeeAxis shows the whole axis as it was left.
func (d *Desk) SeeAxis() { d.page.Subject, d.page.Spectrum.View = Spectrum, TheAxis }

// Mark chooses what the axis is marked in; the place stays (FR-031).
func (d *Desk) Mark(m spectrum.Marked) { d.page.Spectrum.Marked = m }

// GoAlong moves the place a step along the axis; GoTo moves it to a wavelength.
func (d *Desk) GoAlong(way int) { d.page.Spectrum.Place = d.page.Spectrum.place().Step(way) }

func (d *Desk) GoTo(at laboratory.Metres) {
	digits := spectrum.StepDigits
	if spectrum.Seen.Holds(at) {
		digits = seenDigits
	}
	d.page.Spectrum.Place = spectrum.PlaceNear(at, digits)
}

// seenDigits are those of a place on the magnified strip: a nanometre is told from the next.
const seenDigits = 3

// SeeBandAt shows the band in place i of the row of them.
func (d *Desk) SeeBandAt(i int) { d.SeeBand(d.shortestFirst()[i].ID) }

// shortestFirst are the bands as they stand along the axis.
func (d *Desk) shortestFirst() (out []*spectrum.Band) {
	all := d.Spectrum.All()
	for i := range all {
		out = append(out, &all[len(all)-1-i])
	}
	return out
}
