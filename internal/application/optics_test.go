package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/optics"
	"luminarium/internal/domain/science"
	"luminarium/testkit"
)

// FR-090: every component has its page with its words and what it leads to, one principle at least; each
// way leads away from it.
func TestEveryComponent(t *testing.T) {
	t.Parallel()
	d := opened()
	all, _ := d.TheOptics()
	same(t, "the components", len(all), 24)
	for i, cell := range all {
		d.Show(Optics)
		d.SeeOpticAt(i)
		of := d.TheOptic()
		same(t, "its title", d.Head().Title, cell.Name)
		same(t, "its kind", d.Head().Kind, "Schematic")
		same(t, cell.Name+" is told of", len(of.Told) > 0 && len(of.Facts) == 4 && of.Article && d.Article() != "", true)
		same(t, cell.Name+" has a principle", strings.HasPrefix(of.Also[0], "Science: "), true)
		same(t, "the credit names a formula", strings.HasPrefix(d.Head().Credit, "Words and formula: "), of.Formula != nil)
		for way := range of.Also {
			d.SeeOpticAt(i)
			d.FollowOptic(way)
			same(t, of.Also[way]+" leads away", d.Page().Subject != Optics, true)
		}
	}
	d.SeeOptic("grating")
	_, chosen := d.TheOptics()
	same(t, "the one last looked at", all[chosen].Name, "Diffraction grating")
}

// FR-090: the grating's page works out where it sends three colours.
func TestTheGratingsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeOptic("lens")
	same(t, "none of a lens", d.TheOptic().Grating == nil, true)
	d.SeeOptic("grating")
	of := d.TheOptic()
	var said []string
	for _, o := range of.Grating.Of {
		said = append(said, o.Name+": "+o.Says)
	}
	same(t, "the orders", strings.Join(said, "; "), "red, 650 nm: 22.954°, then 51.261°; green, 550 nm: 19.269°, then 41.3°; blue, 450 nm: 15.664°, then 32.684°")
	same(t, "the angles drawn", len(of.Grating.Of[0].To), 2)
	same(t, "its experiment", slices.Contains(of.Also, "Experiment: Slits"), true)
	same(t, "the title", of.Grating.Title, "Worked out: where 600 lines a millimetre send each colour")
	d.FollowOptic(slices.Index(of.Also, "Experiment: Slits"))
	same(t, "it leads there", d.Page().Laboratory.View, OneSlit)
}

// FR-008, FR-014, FR-016: the arrows go round, a component is found under any of its names and may be
// noted on; the way back is the page of them all.
func TestAComponentIsFoundAndStepped(t *testing.T) {
	t.Parallel()
	d := opened()
	all := testkit.Sources().Optics.All()
	d.SeeOptic(all[len(all)-1].ID)
	d.Move(1)
	same(t, "after the last", d.Page().Optics.Part, all[0].ID)
	d.Move(-1)
	same(t, "before the first", d.Page().Optics.Part, all[len(all)-1].ID)
	same(t, "its notes", d.NotesLabel(), atlas.NotesTitle)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "its bookmark", rows[0].Name, "Metasurface")
	d.First()
	same(t, "back to all", d.Page().Optics.View, AllOptics)
	same(t, "the page of them all has none", d.NotesLabel(), "")
	for _, name := range []string{"Micromirror chip", "DLP", "fiber"} {
		same(t, "found by "+name, len(d.Find(name).Rows) > 0, true)
	}
}

// What is built in may lose a part: a page then goes without it.
func TestOpticsOfPoorerSources(t *testing.T) {
	t.Parallel()
	d := opened()
	src := testkit.Sources()
	src.Science, src.Optics = science.New(nil, nil), optics.New([]optics.Part{{ID: "bare", Name: "Bare", Principles: []string{"gone"}, Kinds: []string{"gone"}}})
	poor := Open(src, d.own.Kept(), d.kept, d.books, d.log)
	poor.SeeOptic("bare")
	same(t, "it leads nowhere", len(poor.TheOptic().Also), 0)
	same(t, "no formula", poor.TheOptic().Formula == nil, true)
}

// FR-091: the list has every detector with the bands it serves; every band has one at least and each is
// told on the page of its bands.
func TestTheDetectors(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Detectors)
	of := d.TheDetectors()
	var letters string
	for _, k := range of.Keys {
		letters += k.Letter
	}
	same(t, "the letters differ", letters, "RMTIVUXG")
	same(t, "a key", of.Keys[0].Name+", "+of.Keys[5].Name+", "+of.Keys[6].Name, "radio, ultraviolet, X-rays")
	same(t, "the detectors", len(of.Rows), 20)
	src, served := testkit.Sources(), make([]int, len(of.Keys))
	for i, row := range of.Rows {
		some := 0
		for b, on := range row.Serves {
			if !on {
				continue
			}
			some++
			served[b]++
			d.SeeBand(src.Spectrum.All()[b].ID)
			at := slices.Index(d.TheBand().FoundBy, row.Name)
			same(t, row.Name+" stands on the page of its band", at >= 0, true)
			d.FollowFinder(at)
			same(t, "which leads to it", d.Head().Title, row.Name)
		}
		same(t, row.Name+" serves a band", some > 0, true)
		same(t, "a reading or a picture", row.Gives == "picture", src.Detectors.All()[i].Picture)
	}
	same(t, "every band is served", slices.Contains(served, 0), false)
}

// FR-091: every detector has its page: its steps, its words, what it gives and the bands it serves. No
// figure stands without what it holds for.
func TestEveryDetector(t *testing.T) {
	t.Parallel()
	d := opened()
	for i, f := range testkit.Sources().Detectors.All() {
		d.SeeDetectorAt(i)
		of := d.TheDetector()
		same(t, "its title", d.Head().Title, f.Name)
		same(t, "its kind", d.Head().Kind, "Schematic")
		same(t, "its article", d.Article(), f.Article)
		same(t, f.Name+" is told of", len(of.Steps) >= 3 && len(of.Told) > 0 && len(of.Facts) == 3 && len(of.Bands) == 8 && of.Article, true)
		for _, v := range of.Figures {
			same(t, f.Name+", "+v.Label, v.Value != "" && v.Note != "", true)
		}
		same(t, "the credit names figures", strings.HasPrefix(d.Head().Credit, "Words and figures: "), len(of.Figures) > 0)
		same(t, "the last way", of.Also[len(of.Also)-1], "What a detector gives")
		for way := range of.Also {
			d.SeeDetectorAt(i)
			d.FollowDetector(way)
			same(t, of.Also[way]+" leads away", d.Page().Detectors.View != OneDetector || d.Page().Subject != Detectors, true)
		}
	}
}

// FR-008, FR-014, FR-016: the arrows go round, a detector is found under any of its names and may be
// noted on.
func TestADetectorIsFoundAndStepped(t *testing.T) {
	t.Parallel()
	d := opened()
	all := testkit.Sources().Detectors.All()
	d.SeeDetector(all[0].ID)
	d.Move(-1)
	same(t, "before the first", d.Page().Detectors.Detector, all[len(all)-1].ID)
	same(t, "its notes", d.NotesLabel(), atlas.NotesTitle)
	d.First()
	same(t, "back to all", d.Page().Detectors.View, AllDetectors)
	same(t, "the page of them all has none", d.NotesLabel(), "")
	d.Move(1)
	same(t, "nor a next one", d.Page().Detectors.View, AllDetectors)
	for _, name := range []string{"CCD", "night vision", "false colour"} {
		same(t, "found by "+name, len(d.Find(name).Rows) > 0, true)
	}
}

// FR-091: a reading, a picture and false colour are told apart over one set of numbers.
func TestWhatADetectorGives(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeWhatIsGiven()
	same(t, "its title", d.Head().Title, "What a detector gives")
	same(t, "its kind", d.Head().Kind, "Made up")
	same(t, "nothing to note on", d.NotesLabel(), "")
	of := d.WhatADetectorGives()
	least, most := of.Most, 0
	for _, line := range of.Numbers {
		same(t, "a line", len(line), 8)
		least, most = min(least, slices.Min(line)), max(most, slices.Max(line))
	}
	same(t, "the numbers", len(of.Numbers) == 7 && least >= 0 && most <= of.Most, true)
	same(t, "from dark to bright", least < of.Ranges[1].Least && most >= of.Ranges[4].Least, true)
	same(t, "no gap", of.Ranges[0].Least == 0 && of.Ranges[4].Most == of.Most, true)
	for i, r := range of.Ranges[1:] {
		same(t, "nor within", r.Least, of.Ranges[i].Most+1)
	}
	for i, says := range []string{"unprocessed data straight from a digital camera", "0 is black, 99 is white", "depicts an object in colors that differ"} {
		same(t, says, strings.Contains(of.Ways[i].Words, says), true)
	}
	src := testkit.Sources()
	src.Detectors = optics.NewDetectors(nil, nil)
	poor := Open(src, d.own.Kept(), d.kept, d.books, d.log)
	same(t, "without its sources it says its own words", poor.WhatADetectorGives().Ways[0].Words, "Numbers: how much each pixel took in.")
}

// The angles the grating's page tells are those of its formula.
func TestTheOrdersAreThoseDrawn(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeOptic("grating")
	same(t, "the first order of red", d.TheOptic().Grating.Of[0].To[0], laboratory.Orders(600, 650*laboratory.Nanometre)[0])
}
