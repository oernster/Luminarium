package application_test

import (
	"math"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	. "luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/people"
	"luminarium/internal/domain/spectrum"
	"luminarium/testkit"
)

const nanometre = laboratory.Nanometre

// factsTold are rows as one line.
func factsTold(rows []atlas.Row) string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Label+": "+r.Value)
	}
	return strings.Join(out, "; ")
}

// FR-030: the whole axis has every power of ten from a picometre to a kilometre; the visible part is
// 2.08% of it and the strip says how many times it is magnified.
func TestTheWholeAxis(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Spectrum)
	of := d.TheSpectrum()
	same(t, "the marks", len(of.Marks), 16)
	same(t, "the ends", of.Marks[0].Label+" to "+of.Marks[15].Label, "1 pm to 1 km")
	same(t, "the middle", of.Marks[3].Label+", "+of.Marks[6].Label+", "+of.Marks[7].Label+", "+of.Marks[12].Label, "1 nm, 1 μm, 10 μm, 1 m")
	same(t, "the strip", of.Magnify, "The visible part, magnified 48 times")
	var names []string
	seen := 0
	for _, b := range of.Bands {
		names = append(names, b.Short)
		if b.Seen {
			seen++
			same(t, "what eyes see", b.Axis, spectrum.Seen)
			share := spectrum.Whole.Share(b.Axis.To) - spectrum.Whole.Share(b.Axis.From)
			same(t, "how much of the axis it is", math.Round(share*10000), 208)
		}
		same(t, b.Name+" lies under the others", b.Beside, b.Name == "Terahertz waves")
	}
	same(t, "one is seen", seen, 1)
	same(t, "the bands", strings.Join(names, ", "), "Gamma rays, X-rays, Ultraviolet, Visible light, Infrared, Terahertz, Microwaves, Radio waves")
	same(t, "no gap beside what is seen", of.Bands[2].Axis.To == spectrum.Seen.From && of.Bands[4].Axis.From == spectrum.Seen.To, true)
	same(t, "its words", strings.HasPrefix(of.Words, "The electromagnetic spectrum is the full range"), true)
	same(t, "with nothing built in", over(testkit.NewOwn()).TheSpectrum().Words, "")
}

// FR-031, NFR-DIGITS-001: a place on the axis has its wavelength, its frequency and the energy of one
// photon; marked in another of them the place stays and the numbers grow the other way.
func TestAPlaceOnTheAxis(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Spectrum)
	of := d.TheSpectrum()
	same(t, "the first place", of.Named+" "+of.Value, "Wavelength in vacuum 550 nm")
	same(t, "its facts", factsTold(of.Facts), "Frequency: 545.08 THz; Energy of one photon: 2.2543 eV; Name of the colour: green")
	d.Mark(spectrum.Frequency)
	of = d.TheSpectrum()
	same(t, "the same place", of.Place, d.Page().Spectrum.Place.Metres()+spectrum.FirstPlace.Metres())
	same(t, "in hertz", of.Named+" "+of.Value, "Frequency 545.08 THz")
	same(t, "the other two", factsTold(of.Facts), "Wavelength in vacuum: 550 nm; Energy of one photon: 2.2543 eV; Name of the colour: green")
	first, last := of.Marks[0], of.Marks[len(of.Marks)-1]
	same(t, "the numbers grow the other way", first.Label+" "+last.Label, "1 MHz 100 EHz")
	same(t, "from the longest waves", first.At > last.At, true)
	same(t, "the borders of the names", of.Borders[0].Label+", "+of.Borders[1].Label+", "+of.Borders[7].Label, "789 THz, 689, 384 THz")
	d.Mark(spectrum.Energy)
	same(t, "in electronvolts", d.TheSpectrum().Value, "2.2543 eV")
	d.Mark(spectrum.Wavelength)
	d.GoTo(10 * laboratory.Micrometre)
	same(t, "a body's heat", d.TheSpectrum().Value+"; "+factsTold(d.TheSpectrum().Facts), "10 μm; Frequency: 29.979 THz; Energy of one photon: 123.98 meV; Name of the colour: none: not seen")
	d.GoAlong(1)
	same(t, "a step on", d.TheSpectrum().Value, "11 μm")
	d.GoAlong(-1)
	same(t, "a step back", d.TheSpectrum().Value, "10 μm")
	d.GoTo(1e9)
	same(t, "past the end", d.TheSpectrum().Value, "1 km")
	d.SeePrinciple("speed")
	d.SeeAxis()
	same(t, "it stays while the reader is away", d.TheSpectrum().Value, "1 km")
}

// FR-034: 550 nm reads green; each name begins where the source has it; the page says that no panel
// shows the colours of light and names who gave the borders of the names.
func TestTheNamesOfTheColours(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Spectrum)
	for at, want := range map[laboratory.Metres]string{550: "green", 380: "violet", 780: "red", 575: "yellow", 490: "blue-green", 790: "none: not seen"} {
		d.GoTo(at * nanometre)
		all := d.TheSpectrum().Facts
		same(t, "its colour", all[len(all)-1].Value, want)
	}
	of := d.TheSpectrum()
	same(t, "the borders", of.Borders[0].Label+", "+of.Borders[1].Label+", "+of.Borders[7].Label, "380 nm, 435, 780 nm")
	same(t, "the panel", of.Panel, "This panel shows neither the true colour nor the brightness of light.")
	same(t, "who named them", strings.Contains(d.Head().Credit, "K. L. Kelly, National Bureau of Standards, 1943"), true)
}

// FR-032, FR-003, FR-012: each band has its sentences, unchanged; it leads to its people, its moments
// and its neighbours.
func TestEachBand(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, b := range d.Spectrum.All() {
		d.SeeBand(b.ID)
		of, h := d.TheBand(), d.Head()
		same(t, b.ID+"'s kind", h.Kind, "Sources")
		same(t, "its title", h.Title, b.Name)
		same(t, "its credit", strings.HasPrefix(h.Credit, "Words: Wikipedia, CC BY-SA 4.0."), true)
		same(t, "its article", d.Article(), b.Article)
		same(t, "its people and moments", of.Must, len(b.People)+len(b.Moments))
		same(t, "it has all its parts", of.Is != "" && of.Found != "" && of.Harm != "" && len(of.Serves) == 3 && of.Article, true)
		same(t, "what detects it", of.Serves[1].Label+of.Serves[1].Value, DetectedBy)
		same(t, "a detector of it", len(of.FoundBy) > 0, true)
		var all []string
		for _, w := range [][]cited.Words{b.Is, b.Made, b.Used, b.Harm} {
			for _, s := range w {
				all = append(all, s.Sentences...)
			}
		}
		for _, s := range []string{of.Is, of.Harm, of.Serves[0].Value, of.Serves[2].Value} {
			found := false
			for _, whole := range all {
				found = found || whole == s
			}
			same(t, "a whole sentence: "+s, found, true)
		}
		for i := range of.Also {
			d.SeeBand(b.ID)
			d.FollowBand(i)
			same(t, "where "+of.Also[i]+" leads", d.Page().Subject == Spectrum && d.Page().Spectrum.Band == b.ID, false)
		}
	}
	d.SeeBand("infrared")
	same(t, "infrared leads to who found it", d.TheBand().Also[0], "William Herschel")
	d.FollowBand(0)
	same(t, "the person", d.Page().People.Person, "william-herschel")
	d.SeeBand("infrared")
	d.FollowBand(1)
	same(t, "the moment", d.Page().Timeline.Moment, "herschel-finds-heat-beyond-the-red")
}

// FR-033: every source keeps its own borders under its own name; the page of X-rays and that of gamma
// rays say that a name may go by where the rays come from; a band no table has shows the borders that
// its own source gives.
func TestWhereABandBegins(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeBand("x-rays")
	of := d.TheBand()
	var got []string
	for _, b := range of.Borders.Of {
		got = append(got, b.Source+": "+b.Given)
	}
	same(t, "the sources", strings.Join(got, "; "), "NASA, its table: 10 pm to 10 nm; NASA, its text: 100 eV to 100 keV; NASA Science: 30 pm to 3 nm; ISO 21348, a proof of 2007: 0.001 to 10 nm")
	same(t, "what serves", of.FoundBy[0], "Photographic plate")
	same(t, "the shorter end", of.Borders.Begins, spectrum.Axis{From: 1e-12, To: 3e-11})
	same(t, "the longer end", of.Borders.Ends, spectrum.Axis{From: 3e-9, To: 1.23984198e-8})
	same(t, "they differ", of.Borders.Differ, "Here the sources differ: a border is a convention.")
	same(t, "the neighbours", of.Borders.Shorter+", "+of.Borders.Longer, "gamma rays, ultraviolet")
	same(t, "each source gives both ends", of.Borders.Open, "")
	const origin = "Lower energy gamma radiation overlaps the upper end of X-ray radiation; they are distinguished by their different origins."
	for id, want := range map[string]string{"x-rays": origin, "gamma-rays": origin, "ultraviolet": "", "radio": ""} {
		d.SeeBand(id)
		same(t, id, d.TheBand().Borders.ByWhat, want)
	}
	d.SeeBand("terahertz")
	own := d.TheBand().Borders
	same(t, "its own source's", own.Heading+" "+own.Of[0].Source+": "+own.Of[0].Given, "Where they begin and end Wikipedia: 30 μm to 3 mm")
	same(t, "nothing to differ from", own.Differ, "")
	d.SeeBand("gamma-rays")
	same(t, "one with a longer end alone", d.TheBand().Borders.Of[0].Given, "under 10 pm")
	d.SeeBand("radio")
	same(t, "one with a shorter end alone", d.TheBand().Borders.Of[0].Given, "over 100 mm")
	same(t, "one left open", d.TheBand().Borders.Open, "A point: that source leaves the end open.")
	d.SeeBand("infrared")
	same(t, "the band after it in the tables", d.TheBand().Borders.Longer, "microwaves")
	same(t, "one alone", d.TheBand().Borders.Heading, "Where it begins and ends")
	one := []spectrum.Borders{{Name: "one", Of: []spectrum.Border{{Band: "a", Given: "b", Axis: spectrum.Axis{From: 1, To: 2}}}}}
	d.Spectrum = spectrum.New([]spectrum.Band{{ID: "a", Name: "As", Is: []cited.Words{{Sentences: []string{"One \u2013 two."}}}}}, one, nil)
	d.SeeBand("a")
	same(t, "one source alone", d.TheBand().Borders.Differ, "")
	same(t, "no other sentence than one with a dash", d.TheBand().Is, "One \u2013 two.")
	same(t, "nothing found", d.TheBand().Found, "")
	same(t, "it leads nowhere", len(d.TheBand().Also), 0)
}

// FR-032: harm is told of with no limit; that a band may harm is said where its source tells of
// health.
func TestTheHarmOfABand(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]string{
		"x-rays": "Nobody sees X-rays, yet they can harm. Limits exist; none is given here.", "infrared": "Nobody sees infrared, yet it can harm. Limits exist; none is given here.",
		"terahertz": "Nobody sees terahertz waves. Limits exist; none is given here.", "visible": "Limits exist; none is given here.",
	} {
		d.SeeBand(id)
		same(t, id, d.TheBand().Limits, want)
	}
}

// FR-032, FR-054: the portrait is of the first who has one, with what they did and when; one with none
// leaves no empty box.
func TestTheFaceOfABand(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]string{
		"x-rays": "Wilhelm Röntgen, discovered, 1895", "radio": "Heinrich Hertz, made and shown in the laboratory, 1887", "ultraviolet": "", "gamma-rays": "", "terahertz": "",
	} {
		d.SeeBand(id)
		got := ""
		if f := d.TheBand().Face; f != nil {
			got = f.Name + ", " + f.What + ", " + f.When
		}
		same(t, id, got, want)
		if f := d.TheBand().Face; f != nil {
			same(t, "it is of their own time", f.Later, "")
			who := *d.People.One(d.Spectrum.One(id).People[0])
			who.Portrait = &people.Portrait{Later: true}
			own := opened()
			own.People = people.New([]people.Person{who})
			own.SeeBand(id)
			same(t, "one that is not", own.TheBand().Face.Later, "imagined later")
		}
		same(t, "its maker is named", strings.Contains(d.Head().Credit, "Portrait: "), want != "")
	}
}

// FR-012, FR-009, FR-013, FR-016: the arrows go round the bands; the row under the axis opens each; a
// band is found by its names, has notes and leaves the axis as it was.
func TestAroundTheBands(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Spectrum)
	same(t, "the axis has no notes", d.NotesLabel(), "")
	for i, b := range d.TheSpectrum().Bands {
		d.SeeBandAt(i)
		same(t, "what the button opens", d.Head().Title, b.Name)
	}
	d.Move(1)
	same(t, "after the last", d.Page().Spectrum.Band, "microwave")
	d.Move(-1)
	same(t, "back", d.Page().Spectrum.Band, "radio")
	same(t, "notes", d.NotesLabel() != "", true)
	same(t, "a page leads to it", d.Inner(), true)
	d.First()
	same(t, "on the axis", d.Page().Spectrum.View, TheAxis)

	d.Mark(spectrum.Energy)
	d.GoTo(nanometre)
	at := d.Page().Spectrum
	found := false
	for _, r := range d.Find("X-ray").Rows {
		if r.Name == "X-rays" {
			d.Look(r.At)
			found = true
		}
	}
	same(t, "found", found && d.Head().Title == "X-rays", true)
	same(t, "the axis stays as it was", d.Page().Spectrum.Marked == at.Marked && d.Page().Spectrum.Place == at.Place, true)
	bad := opened(Page{Subject: Spectrum, Spectrum: SpectrumAt{Place: 7}})
	bad.Return(0)
	same(t, "a place off the axis", bad.TheSpectrum().Value, "550 nm")
}
