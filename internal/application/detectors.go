package application

import (
	"math"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/optics"
	"luminarium/internal/domain/spectrum"
)

// DetectorsView is a page of this subject. What is kept has its number, so a new one goes at the end.
type DetectorsView int

const (
	AllDetectors DetectorsView = iota
	OneDetector
	WhatIsGiven // a reading, a picture and false colour
	detectorsViews
)

// DetectorsAt is where the reader is among the detectors. Detector is the ID of the one last looked at.
type DetectorsAt struct {
	View     DetectorsView
	Detector string
}

// detectorsTopic is the desk as this subject uses it.
type detectorsTopic struct{ ofSubject }

// detector is the one showing; nil on the other pages.
func (d *Desk) detector() *optics.Detector {
	if d.page.Detectors.View != OneDetector {
		return nil
	}
	return d.Detectors.One(d.page.Detectors.Detector)
}

// givenTitle is the page that tells a reading from a picture and from false colour.
const givenTitle = "What a detector gives"

func (t detectorsTopic) Heading() string {
	switch t.page.Detectors.View {
	case OneDetector:
		return t.detector().Name
	case WhatIsGiven:
		return givenTitle
	}
	return Detectors.String()
}

func (t detectorsTopic) Called() string { return t.Heading() }

func (t detectorsTopic) Basis() string {
	switch t.page.Detectors.View {
	case OneDetector:
		return schematic
	case WhatIsGiven:
		return "Made up"
	}
	return sourced
}

func (t detectorsTopic) Credits() string {
	switch t.page.Detectors.View {
	case OneDetector:
		what := "Words: "
		if len(t.detector().Figures) > 0 {
			what = "Words and figures: "
		}
		return what + credits.Line(t.detector().Words) + ". " + drawnHere
	case WhatIsGiven:
		return "Words: " + credits.Wikipedia + ". Numbers made up for this drawing."
	}
	return "Bands: " + credits.Wikipedia + ", article by article. A blank: its article names no use there."
}

func (t detectorsTopic) Reading() string {
	if f := t.detector(); f != nil {
		return f.Article
	}
	return ""
}

func (t detectorsTopic) Mend(p *Page) {
	at := &p.Detectors
	if at.View < 0 || at.View >= detectorsViews || at.View == OneDetector && t.Desk.Detectors.One(at.Detector) == nil {
		at.View = AllDetectors
	}
}

func (t detectorsTopic) Enter() { t.page.Detectors.View = AllDetectors }
func (t detectorsTopic) Lead()  { t.Enter() }

// Step goes round the detectors.
func (t detectorsTopic) Step(n int) {
	if f := t.detector(); f != nil {
		t.SeeDetector(t.Desk.Detectors.Beside(f.ID, n))
	}
}

func (t detectorsTopic) Matter() (atlas.Thing, bool) {
	f := t.detector()
	if f == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: "detector/" + f.ID, Name: f.Name, Sort: "Detector"}, true
}

// Entries are the detectors, each found by its other names as well, with the page on what they give.
func (t detectorsTopic) Entries() (out []atlas.Findable[Page]) {
	for _, f := range t.Desk.Detectors.All() {
		out = append(out, atlas.Findable[Page]{Name: f.Name, Under: Detectors.String(), Also: f.Also, Page: Page{Subject: Detectors, Detectors: DetectorsAt{View: OneDetector, Detector: f.ID}}})
	}
	return append(out, atlas.Findable[Page]{Name: givenTitle, Under: Detectors.String(), Also: []string{"false colour", "reading", "raw picture"}, Page: Page{Subject: Detectors, Detectors: DetectorsAt{View: WhatIsGiven}}})
}

func (t detectorsTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, f := range t.Desk.Detectors.All() {
		of = append(of, f.Words...)
	}
	for _, s := range t.Desk.Detectors.Said.All() {
		of = append(of, s.Words...)
	}
	return Detectors.String(), append([]string{
		"A detector stands in each band that its article names a use in. The article may leave one out, so a blank does not say that none is possible.",
		"Each drawing explains; none is to scale. The words are whole sentences of the articles named here; the steps and the short lines are our own, after them.",
	}, credits.Sources(of)...)
}

// BandKey is a band with the letter it has in the list of detectors.
type BandKey struct{ Letter, Name string }

// DetectorRow is one in the list: what it is used for and whether it serves each of the keys.
type DetectorRow struct {
	Name, Gives string
	Serves      []bool
}

// DetectorsPage is the list (FR-091).
type DetectorsPage struct {
	Lead string
	Keys []BandKey
	Rows []DetectorRow
}

// briefly is a band's name without the word for what it is a band of.
func briefly(b spectrum.Band) string {
	name := inASentence(b.Name)
	for _, of := range []string{" waves", " light"} {
		name = strings.TrimSuffix(name, of)
	}
	return name
}

// gives says what a detector is used for: a picture has to be worked on from readings first.
func gives(f *optics.Detector) string {
	if f.Picture {
		return "picture"
	}
	return "reading"
}

// TheDetectors is that page.
func (d *Desk) TheDetectors() DetectorsPage {
	page := DetectorsPage{Lead: "What finds light and its neighbours, with the bands each one serves. Tap a row to read about it."}
	for _, b := range d.Spectrum.All() {
		page.Keys = append(page.Keys, BandKey{b.Name[:1], briefly(b)})
	}
	for _, f := range d.Detectors.All() {
		row := DetectorRow{Name: f.Name, Gives: gives(&f)}
		for _, b := range d.Spectrum.All() {
			row.Serves = append(row.Serves, f.Serves(b.ID))
		}
		page.Rows = append(page.Rows, row)
	}
	return page
}

// BandServed is a band on a detector's page.
type BandServed struct {
	Name string
	On   bool
}

// DetectorPage is one detector. Figures have beside each value what it holds for.
type DetectorPage struct {
	ID      string // what its drawing is known by
	Key     string // what the marks of the drawing are beside the numbers of the steps
	Steps   []string
	Told    []string // whole sentences
	Facts   []atlas.Row
	Bands   []BandServed
	Figures []atlas.Row
	Also    []string // what it leads to
	Article bool
}

// TheDetector is that page.
func (d *Desk) TheDetector() DetectorPage {
	f := d.detector()
	page := DetectorPage{ID: f.ID, Key: f.Key, Steps: f.Steps, Told: laserSentences(f.Words), Facts: rowsOf(f.Facts), Also: d.waysFromDetector(f).Names(), Article: f.Article != ""}
	for _, b := range d.Spectrum.All() {
		page.Bands = append(page.Bands, BandServed{briefly(b), f.Serves(b.ID)})
	}
	for _, v := range f.Figures {
		page.Figures = append(page.Figures, row(v.What, v.Given, v.Value))
	}
	return page
}

// waysFromDetector are the principles behind it and the page on what a detector gives.
func (d *Desk) waysFromDetector(f *optics.Detector) atlas.Ways {
	return d.waysToPrinciples(f.Principles).To(givenTitle, givenTitle, d.SeeWhatIsGiven)
}

// FollowDetector goes where way i of the detector showing leads; SeeDetectorAt shows the one in place
// i of them all.
func (d *Desk) FollowDetector(i int) { d.waysFromDetector(d.detector())[i].See() }
func (d *Desk) SeeDetectorAt(i int)  { d.SeeDetector(d.Detectors.All()[i].ID) }

// GivenWay is one of the three ways the page shows its numbers.
type GivenWay struct{ Title, Words string }

// Range is a stretch of the numbers that has one false colour, with its number.
type Range struct {
	Least, Most int
	Says        string
}

// GivenPage is one set of numbers as the reading, as a picture and in false colour (FR-091).
type GivenPage struct {
	Lead    string
	Numbers [][]int
	Most    int // the highest a number may be
	Ways    [3]GivenWay
	Ranges  []Range
}

const (
	givenAcross, givenDown = 8, 7
	givenMost              = 99
	givenRanges            = 5
	// what the sources say of the two is kept by these.
	saidOfReading = "raw"
	saidOfFalse   = "false-colour"
)

// givenLights are the bright places of the made up numbers: where each stands, how bright it is and
// how far it spreads, over a dark of givenDark.
var givenLights = []struct{ x, y, bright, wide float64 }{{2.2, 2.4, 86, 3.2}, {5.8, 4.6, 60, 2.2}}

const givenDark = 8

// WhatADetectorGives is that page.
func (d *Desk) WhatADetectorGives() GivenPage {
	said := func(id string) string {
		if s := d.Detectors.Said.One(id); s != nil {
			return " " + strings.Join(laserSentences(s.Words), " ")
		}
		return ""
	}
	page := GivenPage{
		Lead: "One set of numbers, shown three ways. A picture is made from a reading; it is not what the detector gave.", Most: givenMost,
		Ways: [...]GivenWay{
			{"1  The reading", "Numbers: how much each pixel took in." + said(saidOfReading)},
			{"2  The finished picture", "The same numbers as shades: 0 is black, " + whole(givenMost) + " is white. A person or a program chose how."},
			{"3  False colour", "Each colour stands for a range of the numbers." + said(saidOfFalse)},
		},
	}
	for y := range givenDown {
		var line []int
		for x := range givenAcross {
			v := float64(givenDark)
			for _, l := range givenLights {
				v += l.bright * math.Exp(-(math.Pow(float64(x)-l.x, 2)+math.Pow(float64(y)-l.y, 2))/l.wide)
			}
			line = append(line, min(givenMost, int(math.Round(v))))
		}
		page.Numbers = append(page.Numbers, line)
	}
	for i := range givenRanges {
		const each = (givenMost + 1) / givenRanges
		r := Range{Least: i * each, Most: (i+1)*each - 1}
		r.Says = whole(r.Least) + " to " + whole(r.Most)
		page.Ranges = append(page.Ranges, r)
	}
	return page
}
