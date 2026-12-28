package application_test

import (
	"slices"
	"strings"
	"testing"

	. "luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/testkit"
)

// labSettings are the pages of this subject but those of the matrix, with how many settings each has.
var labSettings = map[LaboratoryView]int{OnePhoton: 2, GlowingBody: 2, Refraction: 3, ThePrism: 1, OnASurface: 3, DisplaySize: 6, OneSlit: 2, TwoSlits: 3, Polarisers: 1, Fibre: 3, LEDColour: 2, Modes: 3}

// onPage is the desk on the page of an experiment with its settings.
func onPage(v LaboratoryView, set func(*LaboratoryAt)) desk {
	d := opened()
	d.SeeExperiment(v)
	if set != nil {
		d.Set(set)
	}
	return d
}

// said is a page's results, each as its label, its note and its value.
func (d desk) said() (out []string) {
	for _, r := range d.TheLaboratory().Rows {
		out = append(out, strings.Join(slices.DeleteFunc([]string{r.Label, r.Note, r.Value}, func(s string) bool { return s == "" }), " | "))
	}
	return out
}

// results holds them to what is worked out by hand or stands in the research.
func (d desk) results(t *testing.T, want ...string) {
	t.Helper()
	same(t, "the results", strings.Join(d.said(), "\n"), strings.Join(want, "\n"))
}

// knob is a setting of the page.
func (d desk) knob(t *testing.T, k Knob) Setting {
	t.Helper()
	for _, s := range d.TheLaboratory().Settings {
		if s.Knob == k {
			return s
		}
	}
	t.Fatalf("no knob %d on the page", k)
	return Setting{}
}

// FR-070: the page of the experiments has a card for each with what it answers.
func TestTheCardsOfTheLaboratory(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Laboratory)
	of := d.TheLaboratory()
	var said []string
	for _, c := range of.Cards {
		said = append(said, c.Name+": "+c.Asks)
		d.SeeExperiment(c.View)
		same(t, "it leads there", d.Page().Laboratory.View, c.View)
	}
	same(t, "the cards", strings.Join(said, "; "), "Photon: What does one photon carry?; Glowing body: What does a hot black body give off?; Refraction: How far does light turn at a border?; RGB matrix: How do lamps show a picture?; Light on a surface: How much light falls on a surface?; Size of a display: How small is one pixel?; Slits: What does light do behind a slit?; Polarisers: How much gets past two sheets?; Optical fibre: What light does it keep in?; Colour of an LED: What light goes with a band gap?; Resonator: How far apart do its modes lie?")
	same(t, "no settings", len(of.Settings), 0)
	same(t, "what is drawn on them", len(of.Tiles.Glow) == 2 && len(of.Tiles.Glyphs) == 3 && len(of.Tiles.Body.Parts) == len(of.Tiles.Hues) && len(of.Tiles.Slits) == 2 && of.Tiles.LED.Hue != nil && len(of.Tiles.Halves) == 2, true)
}

// FR-071, FR-086, FR-003: every experiment has its settings, its results, its formula with its
// letters, what is taken for granted, what it leaves out, a source and the words "Worked out".
func TestWhatEveryExperimentShows(t *testing.T) {
	t.Parallel()
	for v, settings := range labSettings {
		d := onPage(v, nil)
		of := d.TheLaboratory()
		same(t, v.String(), d.Head().Kind, "Worked out")
		same(t, "its settings", len(of.Settings), settings)
		same(t, "its results", len(of.Rows)+len(of.Resonator.Waves) >= 3, true)
		same(t, "its formula", len(of.Told.Formulas) > 0, true)
		for what, words := range map[string]string{"letters": of.Told.Letters, "granted": of.Told.Granted, "left out": of.Told.Leaves, "source": d.Head().Credit, "title": d.Head().Title} {
			same(t, what, words != "", true)
		}
		switch v {
		case Polarisers, Fibre: // each stands alone
		case LEDColour, Modes:
			same(t, "where it leads", of.Onward != "", true)
		default:
			same(t, "where it leads", len(of.Beside), 2)
		}
		for _, s := range of.Settings {
			same(t, "a setting", s.Label != "" && s.Value != "" && s.Under != "", true)
		}
	}
}

// FR-034, FR-073 to FR-084: where hues or light are drawn, the page says what no panel can show.
func TestTheExperimentsSpeakOfThePanel(t *testing.T) {
	t.Parallel()
	const words = "This panel shows neither the true colour nor the brightness of light."
	for v := range labSettings {
		want := words
		if v == DisplaySize || v == Modes { // they draw neither
			want = ""
		}
		same(t, v.String(), onPage(v, nil).TheLaboratory().Told.Panel, want)
	}
	d := opened()
	d.Show(Laboratory)
	same(t, "the cards", strings.HasSuffix(d.Head().Credit, words), true)
}

// FR-071: Reset gives back the settings of the experiment showing; every other keeps its own.
func TestResetOfAnExperiment(t *testing.T) {
	t.Parallel()
	turned := first
	turned.Photon.Seen, turned.Body.Temperature, turned.Border.Angle = 600, 5000, 45
	turned.Surface.Tilt, turned.Size.Opening = 60, 5
	turned.Slits.Wavelength, turned.Turned.Turn, turned.Fibre.Core = 600, 30, 1500
	turned.LED.Gap, turned.Modes.Length = 300, 10
	for v, back := range map[LaboratoryView]func(*LaboratoryAt){
		OnePhoton:   func(at *LaboratoryAt) { at.Photon = laboratory.FirstPhoton },
		GlowingBody: func(at *LaboratoryAt) { at.Body = laboratory.FirstBody },
		Refraction:  func(at *LaboratoryAt) { at.Border = laboratory.FirstBorder },
		ThePrism:    func(at *LaboratoryAt) { at.Border = laboratory.FirstBorder },
		OnASurface:  func(at *LaboratoryAt) { at.Surface = laboratory.FirstSurface },
		DisplaySize: func(at *LaboratoryAt) { at.Size = laboratory.FirstSize },
		OneSlit:     func(at *LaboratoryAt) { at.Slits = laboratory.FirstSlits },
		TwoSlits:    func(at *LaboratoryAt) { at.Slits = laboratory.FirstSlits },
		Polarisers:  func(at *LaboratoryAt) { at.Turned = laboratory.FirstPolariser },
		Fibre:       func(at *LaboratoryAt) { at.Fibre = laboratory.FirstFibre },
		LEDColour:   func(at *LaboratoryAt) { at.LED = laboratory.FirstLED },
		Modes:       func(at *LaboratoryAt) { at.Modes = laboratory.FirstResonator },
	} {
		d := onPage(v, func(at *LaboratoryAt) { *at = turned; at.View = v })
		d.Reset()
		want := turned
		want.View = v
		back(&want)
		same(t, v.String()+" alone is given back", d.Page().Laboratory == want, true)
		same(t, "it is kept", d.own.Experiments.State == want, true)
	}
	d := onPage(AllExperiments, func(at *LaboratoryAt) { *at = turned })
	d.Reset()
	same(t, "where there is nothing to give back", d.Page().Laboratory, turned)
}

// FR-072: every setting stops at both its limits, which stand under it with the arrow past them
// dead.
func TestTheLimitsOfTheExperiments(t *testing.T) {
	t.Parallel()
	for v := range labSettings {
		for _, s := range onPage(v, nil).TheLaboratory().Settings {
			d := onPage(v, nil)
			for n, word := range map[int]string{-1: " at least", 1: " at most"} {
				goes := func() bool {
					if now := d.knob(t, s.Knob); n < 0 {
						return now.Less
					} else {
						return now.More
					}
				}
				for steps := 0; goes(); steps++ {
					if d.Change(s.Knob, n); steps > laboratory.DownPixels.Most {
						t.Fatalf("%s has no limit", s.Label)
					}
				}
				end := d.knob(t, s.Knob)
				value, _, _ := strings.Cut(end.Value, ", ") // the name of a material
				same(t, s.Label+", the limit beside it", end.Under, value+word)
				before := d.Page()
				d.Change(s.Knob, n)
				same(t, s.Label+", past it", d.Page(), before)
			}
		}
	}
}

// FR-071: what stands between the arrows has its unit and its limits under it.
func TestHowASettingOfAnExperimentReads(t *testing.T) {
	t.Parallel()
	var said []string
	for _, v := range []LaboratoryView{OnePhoton, GlowingBody, Refraction, ThePrism, OnASurface, DisplaySize, TwoSlits, Polarisers, Fibre, LEDColour, Modes} {
		for _, s := range onPage(v, nil).TheLaboratory().Settings {
			said = append(said, s.Label+": "+s.Value+" ("+s.Under+")")
		}
	}
	same(t, "the settings", strings.Join(said, "\n"), `Visible part: 500 nm (380 to 780 nm)
Whole axis: 500 nm (1 pm to 1 km)
Temperature: 3,000 K (300 to 10,000 K)
Reading line: 550 nm (100 to 10,000 nm)
Index above: 1.00, air (1.00 at least)
Index below: 1.50 (1.00 to 2.50)
Angle to the normal: 30° (0 to 89°)
Wavelength: 590 nm (400 to 700 nm)
Intensity: 100 cd (10 to 1,000 cd)
Distance: 2 m (0.5 to 10 m)
Tilt: 0° (0° at least)
Pixels across: 1,620 (50 to 8,000)
Pixels down: 2,160 (10 to 8,000)
Diagonal: 11.8 in (1 to 100 in)
Distance: 400 mm (100 to 10,000 mm)
Opening: 3 mm (1 to 100 mm)
Wavelength: 550 nm (400 to 700 nm)
Slit width: 0.10 mm (0.02 to 0.50 mm)
Between middles: 0.25 mm (0.10 to 1.00 mm)
Wavelength: 500 nm (400 to 700 nm)
Second polariser turned by: 60° (0 to 180°)
Core: 1.480 (1.440 to 1.600)
Cladding: 1.460 (1.400 to 1.600)
Outside: 1.000, air (1.000 at least)
Gap ±0.05 eV: 2.00 eV (0.50 to 6.00 eV)
Gap ±0.50 eV: 2.00 eV (0.50 to 6.00 eV)
Length ±1 mm: 300 mm (1 to 1,000 mm)
Length ±100 mm: 300 mm (1 to 1,000 mm)
Group index: 1.0 (1.0 at least)`)
}

// FR-009, FR-014: an experiment that a search finds is shown as it was left; one that a principle
// or a bookmark leads to with settings has those, the others keep theirs.
func TestAFoundExperimentIsAsItWasLeft(t *testing.T) {
	t.Parallel()
	d := onPage(GlowingBody, func(at *LaboratoryAt) { at.Body.Temperature = 5000 })
	for _, want := range []struct {
		word string
		view LaboratoryView
	}{{"black body", GlowingBody}, {"illuminance", OnASurface}, {"dispersion", ThePrism}, {"electronvolt", OnePhoton}, {"critical angle", Refraction}, {"pixels to the inch", DisplaySize}, {"additive mixing", Mixing}, {"duty", RowByRow}, {"glyphs", TheMatrix}, {"pimoroni", RealBoard}, {"single slit", OneSlit}, {"Young's slits", TwoSlits}, {"crossed polarisers", Polarisers}, {"acceptance angle", Fibre}, {"band gap", LEDColour}, {"free spectral range", Modes}} {
		var under []Page
		for _, row := range d.Find(want.word).Rows {
			if row.Under == Laboratory.String() {
				d.Look(row.At)
				under = append(under, d.Page())
			}
		}
		same(t, want.word, len(under) > 0 && under[0].Laboratory.View == want.view, true)
		same(t, "the body as it was left", d.Page().Laboratory.Body.Temperature, 5000)
	}

	for v, set := range map[LaboratoryView]func(*LaboratoryAt){
		OnePhoton: func(at *LaboratoryAt) { at.Photon.Seen = 600 }, GlowingBody: func(at *LaboratoryAt) { at.Body.Temperature = 5000 },
		Refraction: func(at *LaboratoryAt) { at.Border.Angle = 45 }, ThePrism: func(at *LaboratoryAt) { at.Border.Line = 420 },
		Mixing: func(at *LaboratoryAt) { at.Mixing.First = laboratory.Colour{Blue: laboratory.Full} }, RowByRow: func(at *LaboratoryAt) { at.Matrix = at.Matrix.Deep(4) },
		OnASurface: func(at *LaboratoryAt) { at.Surface.Tilt = 60 }, DisplaySize: func(at *LaboratoryAt) { at.Size.Opening = 5 },
		OneSlit: func(at *LaboratoryAt) { at.Slits.Width = 20 }, TwoSlits: func(at *LaboratoryAt) { at.Slits.Apart = 40 }, Polarisers: func(at *LaboratoryAt) { at.Turned.Turn = 0 }, Fibre: func(at *LaboratoryAt) { at.Fibre.Core = 1500 },
		LEDColour: func(at *LaboratoryAt) { at.LED.Gap = 300 }, Modes: func(at *LaboratoryAt) { at.Modes.Group = 35 },
	} {
		d := onPage(v, set)
		d.Keep()
		want := d.Page().Laboratory
		own := testkit.NewOwn()
		own.Experiments.State = first
		again := reopened(own, d.Page())
		again.Return(0)
		same(t, v.String()+" from a bookmark", again.Page().Laboratory, want)
	}
}

// FR-006: a bookmark of an experiment is told from another of it by what the reader changed.
func TestWhatABookmarkOfAnExperimentIsCalled(t *testing.T) {
	t.Parallel()
	for want, d := range map[string]desk{
		"Laboratory":                          onPage(AllExperiments, nil),
		"The matrix":                          onPage(TheMatrix, nil),
		"A glowing body":                      onPage(GlowingBody, nil),
		"A glowing body: 5,000 K":             onPage(GlowingBody, func(at *LaboratoryAt) { at.Body.Temperature = 5000 }),
		"Refraction: 1.333, 45°":              onPage(Refraction, func(at *LaboratoryAt) { at.Border.Beyond, at.Border.Angle = laboratory.Water, 45 }),
		"The size of a display: 2,000, 1,000": onPage(DisplaySize, func(at *LaboratoryAt) { at.Size.Across, at.Size.Down, at.Size.Opening = 2000, 1000, 9 }),
		"Optical fibre: 1.500":                onPage(Fibre, func(at *LaboratoryAt) { at.Fibre.Core = 1500 }),
		"Colour of an LED: 3.00 eV":           onPage(LEDColour, func(at *LaboratoryAt) { at.LED.Gap = 300 }),
		"Modes of a resonator: 1 mm, 3.5":     onPage(Modes, func(at *LaboratoryAt) { at.Modes = laboratory.ResonatorSet{Length: 1, Group: 35} }),
	} {
		d.Keep()
		rows, _ := d.Bookmarks()
		same(t, "a bookmark", rows[0].Name, want)
	}
}

// FR-004: the sources of the formulas, the constants and the glasses that are drawn are listed.
func TestTheSourcesOfTheLaboratory(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Laboratory)
	var all strings.Builder
	for _, p := range d.Figures().Body {
		all.WriteString(p.Text + "\n")
	}
	for _, want := range []string{"CODATA 2022", "NBS Technical Note 910-8", "NEETS Module 24", "NBS Handbook 140", "Southall", "CSS Color Module", "SP 250-37", "SP 811", "Crowell", "Pimoroni", "N-BK7", "N-SF11", "F2", "refractiveindex.info", "K. L. Kelly", "910-3", "Double-slit experiment", "Gallium nitride", "Gallium phosphide", "Gallium arsenide", "Direct and indirect band gaps", "Longitudinal mode", "Free spectral range"} {
		same(t, want, strings.Contains(all.String(), want), true)
	}
	same(t, "a glass no page draws", strings.Contains(all.String(), "fused silica"), false)
}

// The two pages of refraction are a border and a prism to each other; from elsewhere the first is
// called by its name.
func TestTheButtonsBetweenExperiments(t *testing.T) {
	t.Parallel()
	for v, want := range map[LaboratoryView]string{Refraction: "Border, Prism", ThePrism: "Border, Prism", GlowingBody: "Photon, Refraction", DisplaySize: "Light on a surface, Photon", TwoSlits: "One slit, Two slits"} {
		of, said := onPage(v, nil).TheLaboratory(), []string{}
		for _, to := range of.Beside {
			said = append(said, of.Button(to))
		}
		same(t, v.String(), strings.Join(said, ", "), want)
	}
}
