package application_test

import (
	"testing"

	"remarkablepro-common/application/atlas"

	. "luminarium/internal/application"
)

// FR-018, FR-024, FR-029, FR-032, FR-036, FR-038, FR-045, FR-053, FR-061, FR-070: each thing has its
// page, which stands in its own subject; what was left elsewhere stays.
func TestTheWaysFromOneToAnother(t *testing.T) {
	t.Parallel()
	d := opened()
	for what, c := range map[string]struct {
		see  func()
		want func(p *Page)
	}{
		"a source":            {func() { d.SeeKind("tungsten") }, func(p *Page) { p.Subject, p.Light = Light, KindsAt{View: OneKind, Kind: "tungsten"} }},
		"a display":           {func() { d.SeeKind("nixie") }, func(p *Page) { p.Subject, p.Displays = Displays, KindsAt{View: OneKind, Kind: "nixie"} }},
		"a family":            {func() { d.SeeFamily("laser") }, func(p *Page) { p.Subject, p.Light = Light, KindsAt{View: OneFamily, Family: "laser"} }},
		"a family of them":    {func() { d.SeeFamily("tubes") }, func(p *Page) { p.Subject, p.Displays = Displays, KindsAt{View: OneFamily, Family: "tubes"} }},
		"how a lamp works":    {func() { d.SeeMechanism("led") }, func(p *Page) { p.Subject, p.Light = Light, KindsAt{View: OneMechanism, Mechanism: "led"} }},
		"how a display works": {func() { d.SeeMechanism("dmd") }, func(p *Page) { p.Subject, p.Displays = Displays, KindsAt{View: OneMechanism, Mechanism: "dmd"} }},
		"the pixels":          {func() { d.SeePixels() }, func(p *Page) { p.Subject, p.Displays = Displays, KindsAt{View: PixelLayouts} }},
		"a band":              {func() { d.SeeBand("a") }, func(p *Page) { p.Subject, p.Spectrum = Spectrum, SpectrumAt{View: OneBand, Band: "a"} }},
		"a laser":             {func() { d.SeeLaser("a") }, func(p *Page) { p.Subject, p.Lasers = Lasers, LasersAt{View: OneLaser, Laser: "a"} }},
		"a component":         {func() { d.SeeOptic("a") }, func(p *Page) { p.Subject, p.Optics = Optics, OpticsAt{View: OneOptic, Part: "a"} }},
		"a detector":          {func() { d.SeeDetector("a") }, func(p *Page) { p.Subject, p.Detectors = Detectors, DetectorsAt{View: OneDetector, Detector: "a"} }},
		"what is given":       {func() { d.SeeWhatIsGiven() }, func(p *Page) { p.Subject, p.Detectors.View = Detectors, WhatIsGiven }},
		"an object":           {func() { d.SeeObject("a") }, func(p *Page) { p.Subject, p.Collection = Collection, CollectionAt{View: OneObject, Object: "a"} }},
		"some objects":        {func() { d.SeeObjectsOf(Choice{Kind: "a"}) }, func(p *Page) { p.Subject, p.Collection = Collection, CollectionAt{Choice: Choice{Kind: "a"}} }},
		"a moment": {func() { d.SeeMoment("a") }, func(p *Page) {
			p.Subject, p.Timeline = Timeline, TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: "a"}}
		}},
		"a story":       {func() { d.SeeStory("a", 2) }, func(p *Page) { p.Subject, p.Timeline = Timeline, TimelineAt{View: OneStory, Story: "a", Step: 2} }},
		"a person":      {func() { d.SeePerson("a") }, func(p *Page) { p.Subject, p.People = People, PeopleAt{View: OnePerson, Person: "a"} }},
		"a principle":   {func() { d.SeePrinciple("a") }, func(p *Page) { p.Subject, p.Science = Science, ScienceAt{View: OnePrinciple, Principle: "a"} }},
		"an experiment": {func() { d.SeeExperiment(ThePrism) }, func(p *Page) { p.Subject, p.Laboratory.View = Laboratory, ThePrism }},
	} {
		d = opened()
		want := d.Page()
		c.want(&want)
		c.see()
		same(t, what, d.Page(), want)
	}
	for _, p := range d.Science.All() {
		_, ok := Experiment(p.Experiment)
		same(t, "what "+p.ID+" leads to", ok, p.Experiment != "")
	}
	v, _ := Experiment("resonator")
	same(t, "the last of them", v, Modes)
}

// FR-009: a page kept or found changes where the reader is in its own subject and nothing that it
// does not show: the settings of the other experiments stay.
func TestWhatStaysWithAnotherPage(t *testing.T) {
	t.Parallel()
	at := KindsAt{Family: "f", Kind: "k", Mechanism: "m", Beside: [MostBeside]string{"b"}}
	mine := Page{Light: at, Displays: at, Collection: CollectionAt{Object: "o", Beside: [MostBeside]string{"b"}, Choice: Choice{Kind: "k"}}}
	theirs := KindsAt{Family: "F", Kind: "K", Mechanism: "M", Stage: 1, Beside: [MostBeside]string{"B"}, Place: 1}
	other := Page{
		Light: theirs, Displays: theirs, Collection: CollectionAt{Object: "O", Beside: [MostBeside]string{"B"}, Place: 1, Choice: Choice{Kind: "K"}}, Laboratory: first,
		Spectrum: SpectrumAt{Marked: 1, Place: 2e6}, Lasers: LasersAt{Laser: "L"}, Timeline: TimelineAt{TimesAt: atlas.TimesAt{Moment: "M"}}, People: PeopleAt{Person: "P"}, Science: ScienceAt{Principle: "P"}, Optics: OpticsAt{Part: "P"}, Detectors: DetectorsAt{Detector: "D"},
	}
	for v, change := range map[KindsView]func(*KindsAt){
		AllFamilies: func(*KindsAt) {}, OneFamily: func(at *KindsAt) { at.Family = "F" }, OneKind: func(at *KindsAt) { at.Kind = "K" }, OneMechanism: func(at *KindsAt) { at.Mechanism, at.Stage = "M", 1 },
		SideBySideKinds: func(at *KindsAt) { at.Beside, at.Place = theirs.Beside, 1 }, PickKind: func(at *KindsAt) { at.Beside, at.Place = theirs.Beside, 1 },
	} {
		for _, s := range []Subject{Light, Displays} {
			from, want := other.At(s), mine.At(s)
			from.Light.View, from.Displays.View = v, v
			if s == Light {
				want.Light.View = v
				change(&want.Light)
			} else {
				want.Displays.View = v
				change(&want.Displays)
			}
			same(t, "a page of "+s.String(), mine.With(from), want)
		}
	}
	for v, change := range map[CollectionView]func(*CollectionAt){
		AllObjects: func(at *CollectionAt) { at.Choice.Kind = "K" }, OneObject: func(at *CollectionAt) { at.Object = "O" }, SideBySide: func(at *CollectionAt) { at.Beside, at.Place = [MostBeside]string{"B"}, 1 },
	} {
		from, want := other.At(Collection), mine.At(Collection)
		from.Collection.View, want.Collection.View = v, v
		change(&want.Collection)
		same(t, "a page of the collection", mine.With(from), want)
	}
	for v, change := range map[LaboratoryView]func(*LaboratoryAt){
		AllExperiments: func(*LaboratoryAt) {}, RealBoard: func(*LaboratoryAt) {}, OnePhoton: func(at *LaboratoryAt) { at.Photon = first.Photon }, GlowingBody: func(at *LaboratoryAt) { at.Body = first.Body },
		Refraction: func(at *LaboratoryAt) { at.Border = first.Border }, ThePrism: func(at *LaboratoryAt) { at.Border = first.Border }, Mixing: func(at *LaboratoryAt) { at.Mixing = first.Mixing },
		TheMatrix: func(at *LaboratoryAt) { at.Matrix = first.Matrix }, RowByRow: func(at *LaboratoryAt) { at.Matrix = first.Matrix }, OnASurface: func(at *LaboratoryAt) { at.Surface = first.Surface },
		DisplaySize: func(at *LaboratoryAt) { at.Size = first.Size },
		OneSlit:     func(at *LaboratoryAt) { at.Slits = first.Slits }, TwoSlits: func(at *LaboratoryAt) { at.Slits = first.Slits }, Polarisers: func(at *LaboratoryAt) { at.Turned = first.Turned }, Fibre: func(at *LaboratoryAt) { at.Fibre = first.Fibre },
		LEDColour: func(at *LaboratoryAt) { at.LED = first.LED }, Modes: func(at *LaboratoryAt) { at.Modes = first.Modes },
	} {
		from, want := other.At(Laboratory), mine.At(Laboratory)
		from.Laboratory.View, want.Laboratory.View = v, v
		change(&want.Laboratory)
		same(t, "an experiment", mine.With(from), want)
	}
	for s, change := range map[Subject]func(*Page){
		Spectrum: func(p *Page) { p.Spectrum = other.Spectrum }, Lasers: func(p *Page) { p.Lasers = other.Lasers }, Timeline: func(p *Page) { p.Timeline = other.Timeline },
		People: func(p *Page) { p.People = other.People }, Science: func(p *Page) { p.Science = other.Science }, Optics: func(p *Page) { p.Optics = other.Optics }, Detectors: func(p *Page) { p.Detectors = other.Detectors },
	} {
		want := mine.At(s)
		change(&want)
		same(t, s.String(), mine.With(other.At(s)), want)
	}
}
