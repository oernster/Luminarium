package application_test

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"

	. "luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/testkit"
)

type desk struct {
	*Desk
	own  *testkit.Own
	kept *commonkit.Kept[atlas.State[Page]]
	log  *commonkit.Log
	// books are the notebooks of what the pages show.
	books *commonkit.Notebooks[string]
}

// opened is the desk over what is built in, with pages kept from before.
func opened(marks ...Page) desk { return reopened(testkit.NewOwn(), marks...) }

// reopened is it on a tablet that kept something of its own.
func reopened(own *testkit.Own, marks ...Page) desk {
	d := desk{own: own, kept: &commonkit.Kept[atlas.State[Page]]{State: atlas.State[Page]{Bookmarks: marks}}, log: &commonkit.Log{}, books: &commonkit.Notebooks[string]{}}
	d.Desk = Open(testkit.Sources(), d.own.Kept(), d.kept, d.books, d.log)
	return d
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-001: eleven subjects, each opened by its own tile, in the order of the drawings, with the
// lines the drawings have.
func TestTheSubjects(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheFront()
	var said []string
	for i, s := range Subjects {
		d.ShowTile(i)
		same(t, "what the tile opens", d.Page().Subject, s)
		title := s.String()
		if s == Collection {
			title = "Objects by date" // what its first page is of
		}
		same(t, "its title", d.Head().Title, title)
		said = append(said, s.String()+": "+of.Under[i])
	}
	same(t, "the tiles", strings.Join(said, "; "), "Light sources: 59 kinds; Displays: 39 kinds; Spectrum: 8 bands; Optics: 24 components; Detectors: 20 kinds; Masers and lasers: 18 families; Collection: 207 objects; Timeline: 110 moments; People: 45 lives, 10 institutions; Science: 50 principles; Laboratory: 11 experiments")
}

// FR-009: every start shows the front page; the first has the settings every experiment starts
// with.
func TestOpensOnTheFrontPage(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Timeline})
	same(t, "the first page", d.Page().Subject, Front)
	same(t, "nothing stands round it", d.Head(), atlas.Head{})
	same(t, "the experiments", d.Page().Laboratory, first)
	d.Show(Collection)
	d.Contents()
	same(t, "back on it", d.Page().Subject, Front)
}

// FR-002, FR-003, FR-012, FR-083: each subject's page has the word for what stands behind it and
// says where its figures are from; it has no article and none stands beside it.
func TestEachSubjectsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	for s, kind := range map[Subject]string{
		Light: "Sources", Displays: "Sources", Spectrum: "Worked out", Lasers: "Sources", Collection: "Sources", Timeline: "Sources", People: "Sources", Science: "Schematic", Laboratory: "Worked out", Optics: "Schematic", Detectors: "Sources",
	} {
		d.Show(s)
		same(t, s.String(), d.Head().Kind, kind)
		same(t, "its credit is said", d.Head().Credit != "", true)
		same(t, s.String()+"'s article", d.Article(), "")
		before := d.Page()
		d.Move(1)
		same(t, "after the arrow", d.Page(), before)
		same(t, "a page leads to it", d.Inner(), false)
	}
	for kind, see := range map[string][]func(){
		"Schematic":  {func() { d.SeeMechanism("led") }, func() { d.SeeMechanism("dmd") }, d.SeePixels},
		"Worked out": {func() { d.SeeExperiment(TheMatrix) }, func() { d.SeeExperiment(RowByRow) }},
		"Sources":    {func() { d.SeeExperiment(RealBoard) }},
	} {
		for _, to := range see {
			to()
			same(t, "an inner page", d.Head().Kind, kind)
		}
	}
}

// FR-004: each subject has a part of About these figures, which says what the app is not for;
// the front page has them all.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	const least = 3 // its heading, its words and what it is not for
	all := len(d.Figures().Body)
	for _, s := range Subjects {
		d.Show(s)
		of := d.Figures().Body
		same(t, "it says something", len(of) >= least, true)
		all -= len(of)
		same(t, "its heading", of[0].Text, s.String())
		last := of[len(of)-1].Text
		same(t, "what it is not for", strings.HasPrefix(last, "This is for exploring.") && strings.Contains(last, "nor with any maker of lamps or displays"), true)
	}
	same(t, "what the front page has over them", all, 0)
}

// first is the laboratory of the first start.
var first = LaboratoryAt{
	Photon: laboratory.FirstPhoton, Body: laboratory.FirstBody, Border: laboratory.FirstBorder, Mixing: laboratory.FirstMixing,
	Matrix: laboratory.FirstMatrix, Surface: laboratory.FirstSurface, Size: laboratory.FirstSize,
	Slits: laboratory.FirstSlits, Turned: laboratory.FirstPolariser, Fibre: laboratory.FirstFibre,
	LED: laboratory.FirstLED, Modes: laboratory.FirstResonator,
}

// FR-006, FR-072: a kept experiment has its settings; one that is past a limit has those of the
// first start.
func TestAKeptExperiment(t *testing.T) {
	t.Parallel()
	const kelvin = 6000
	good := first
	good.View, good.Body.Temperature = GlowingBody, kelvin
	d := opened(Page{Subject: Laboratory, Laboratory: good})
	d.Return(0)
	same(t, "a hot body", d.Page().Laboratory.Body.Temperature, kelvin)
	same(t, "it is kept as any other", d.own.Experiments.State.Body.Temperature, kelvin)
	for what, spoil := range map[string]func(*LaboratoryAt){
		"a photon of no wavelength": func(at *LaboratoryAt) { at.Photon.Seen = 0 },
		"a body of no temperature":  func(at *LaboratoryAt) { at.Body.Temperature = 0 },
		"a glass there is none of":  func(at *LaboratoryAt) { at.Border.Glass = 5 },
		"no colours":                func(at *LaboratoryAt) { at.Mixing = laboratory.MixingSet{} },
		"a lamp off the board":      func(at *LaboratoryAt) { at.Matrix.Column = laboratory.Columns },
		"a surface at no distance":  func(at *LaboratoryAt) { at.Surface.Distance = 0 },
		"a display of no pixels":    func(at *LaboratoryAt) { at.Size.Across = 0 },
		"slits that overlap":        func(at *LaboratoryAt) { at.Slits.Width, at.Slits.Apart = 50, 10 },
		"no polariser":              func(at *LaboratoryAt) { at.Turned.Set = false },
		"a fibre of no glass":       func(at *LaboratoryAt) { at.Fibre.Core = 0 },
		"a page there is none of":   func(at *LaboratoryAt) { at.View = 99 },
	} {
		own := testkit.NewOwn()
		own.Experiments.State = first
		spoil(&own.Experiments.State)
		same(t, what, reopened(own).Page().Laboratory, first)
	}
}

// FR-081, NFR-DATA-001: what is drawn on the matrix and every other setting is there after a
// restart, which opens on the front page; a place in the laboratory is not.
func TestTheExperimentsStayOverARestart(t *testing.T) {
	t.Parallel()
	d := opened()
	red := laboratory.Colour{Red: laboratory.Full}
	d.SeeExperiment(TheMatrix)
	d.Set(func(at *LaboratoryAt) {
		b := at.Matrix.Board()
		at.Matrix = at.Matrix.Draw(at.Matrix.Drawn().With(b, laboratory.Columns-1, laboratory.Rows-1, red))
	})
	drawn := d.Page().Laboratory.Matrix
	again := reopened(d.own)
	same(t, "the drawing", again.Page().Laboratory.Matrix, drawn)
	same(t, "the last lamp", again.Page().Laboratory.Matrix.Drawn().At(laboratory.LargeBoard, laboratory.Columns-1, laboratory.Rows-1), red)
	same(t, "the page", again.Page().Subject, Front)
	same(t, "the place", again.Page().Laboratory.View, AllExperiments)

	kept := d.own.Experiments.State
	d.own.Experiments.Err = errors.New("the disk is full")
	d.Set(func(*LaboratoryAt) {})
	same(t, "nothing changed and nothing is said", d.log.Says("the disk is full"), false)
	d.Set(func(at *LaboratoryAt) { at.Body = laboratory.BodySet{Temperature: 300, Line: 550} })
	same(t, "it stands", d.Page().Laboratory.Body.Temperature, 300)
	same(t, "it is not kept", d.own.Experiments.State, kept)
	same(t, "the log", d.log.Says("the disk is full"), true)
	same(t, "the log of a start", reopened(d.own).log.Says("the experiments: the disk is full"), true)
}

// FR-006: a page of every subject is kept, listed the latest first and shown again.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range Subjects {
		d.Show(s)
		same(t, "keeping", d.Keep(), atlas.NoteKept)
	}
	after := opened(d.kept.State.Bookmarks...)
	rows, _ := after.Bookmarks()
	for i, s := range Subjects {
		at := len(Subjects) - 1 - i
		same(t, "its name", rows[at].Name, s.String())
		after.Return(at)
		same(t, "the page kept", after.Page().Subject, s)
	}
}

// FR-006: a bookmark of what is no longer there and one of a page there never was show the page
// their subject opens on; one of what is there shows it.
func TestABookmarkOfNothing(t *testing.T) {
	t.Parallel()
	const far = 99
	view := func(p Page) int {
		return int(p.Light.View) + int(p.Displays.View) + int(p.Spectrum.View) + int(p.Lasers.View) + int(p.Collection.View) + int(p.Timeline.View) + int(p.People.View) + int(p.Science.View) + int(p.Laboratory.View) + int(p.Optics.View) + int(p.Detectors.View)
	}
	for _, p := range []Page{
		{Subject: Light, Light: KindsAt{View: far}}, {Subject: Light, Light: KindsAt{View: OneFamily, Family: "none"}}, {Subject: Light, Light: KindsAt{View: OneFamily, Family: "projection"}},
		{Subject: Light, Light: KindsAt{View: OneKind, Kind: "nixie"}}, {Subject: Light, Light: KindsAt{View: OneMechanism, Mechanism: "dmd"}}, {Subject: Light, Light: KindsAt{View: PixelLayouts}},
		{Subject: Displays, Displays: KindsAt{View: -1}}, {Subject: Displays, Displays: KindsAt{View: OneKind, Kind: "none"}}, {Subject: Displays, Displays: KindsAt{View: OneMechanism, Mechanism: "none"}},
		{Subject: Spectrum, Spectrum: SpectrumAt{View: far, Marked: far}}, {Subject: Spectrum, Spectrum: SpectrumAt{View: OneBand, Band: "none"}},
		{Subject: Lasers, Lasers: LasersAt{View: far}}, {Subject: Lasers, Lasers: LasersAt{View: OneLaser, Laser: "none"}},
		{Subject: Collection, Collection: CollectionAt{View: far}}, {Subject: Collection, Collection: CollectionAt{View: OneObject, Object: "none"}},
		{Subject: Timeline, Timeline: TimelineAt{View: far, TimesAt: atlas.TimesAt{Sort: "dreamt"}}}, {Subject: Timeline, Timeline: TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: "none"}}}, {Subject: Timeline, Timeline: TimelineAt{View: OneStory, Story: "none", Step: 1}},
		{Subject: People, People: PeopleAt{View: far}}, {Subject: People, People: PeopleAt{View: OnePerson, Person: "none"}},
		{Subject: Science, Science: ScienceAt{View: far}}, {Subject: Science, Science: ScienceAt{View: OnePrinciple, Principle: "none"}},
		{Subject: Laboratory, Laboratory: LaboratoryAt{View: far}},
		{Subject: Optics, Optics: OpticsAt{View: far}}, {Subject: Optics, Optics: OpticsAt{View: OneOptic, Part: "none"}},
		{Subject: Detectors, Detectors: DetectorsAt{View: far}}, {Subject: Detectors, Detectors: DetectorsAt{View: OneDetector, Detector: "none"}},
	} {
		d := opened(p)
		d.Return(0)
		same(t, "its subject", d.Page().Subject, p.Subject)
		same(t, "its view", view(d.Page()), 0)
		same(t, "a step", d.Page().Timeline.Step, 0)
		same(t, "a sort", d.Page().Timeline.Sort, "")
		same(t, "a mark", d.Page().Spectrum.Marked, 0)
	}
	for _, good := range []Page{
		{Subject: Light, Light: KindsAt{View: OneKind, Kind: "tungsten"}}, {Subject: Light, Light: KindsAt{View: OneMechanism, Mechanism: "halogen", Stage: 1}}, {Subject: Displays, Displays: KindsAt{View: PixelLayouts}},
		{Subject: Displays, Displays: KindsAt{View: OneFamily, Family: "projection"}}, {Subject: Timeline, Timeline: TimelineAt{View: OneStory, Story: "displays", Step: 1}},
	} {
		d := opened(good)
		d.Return(0)
		good.Laboratory = first
		same(t, "one of what is there", d.Page(), good)
	}
	for _, stage := range []int{-1, far} {
		d := opened(Page{Subject: Light, Light: KindsAt{View: OneMechanism, Mechanism: "halogen", Stage: stage}})
		d.Return(0)
		same(t, "a stage", d.Page().Light, KindsAt{View: OneMechanism, Mechanism: "halogen"})
	}
}

// FR-007: a bookmark that cannot be saved is said to be.
func TestABookmarkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	d.kept.Err = errors.New("the disk is full")
	same(t, "keeping", d.Keep(), atlas.NoteNotKept)
	same(t, "the log", d.log.Says("the disk is full"), true)
}

// FR-015: what is not found is said and stays as it was entered.
func TestNothingFound(t *testing.T) {
	t.Parallel()
	found := opened().Find("zzz")
	same(t, "what was entered", found.Typed, "zzz")
	same(t, "said", found.None != "", true)
}
