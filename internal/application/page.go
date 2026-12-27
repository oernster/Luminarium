package application

// Subject is a part of the app with a tile of its own. What is kept has its number, so a new
// one goes at the end.
type Subject int

const (
	// Front is the front page, which is no subject.
	Front Subject = iota
	Light
	Displays
	Spectrum
	Lasers
	Collection
	Timeline
	People
	Science
	Laboratory
	Optics
	Detectors
	subjects
)

// Subjects are those with a tile on the front page, in the order of the tiles (FR-001).
var Subjects = []Subject{Light, Displays, Spectrum, Optics, Detectors, Lasers, Collection, Timeline, People, Science, Laboratory}

// Page is what is showing with where each subject was left since the app opened. A bookmark is
// one with its own subject's place alone. What is kept has the names of its fields, so a new
// one is added and none is renamed.
type Page struct {
	Subject         Subject
	Light, Displays KindsAt
	Spectrum        SpectrumAt
	Lasers          LasersAt
	Collection      CollectionAt
	Timeline        TimelineAt
	People          PeopleAt
	Science         ScienceAt
	Laboratory      LaboratoryAt
	Optics          OpticsAt
	Detectors       DetectorsAt
}

// Of is the subject showing; At the page with another in its place.
func (p Page) Of() Subject { return p.Subject }

func (p Page) At(s Subject) Page {
	p.Subject = s
	return p
}

// With is p gone to from's subject at the place from has in it.
func (p Page) With(from Page) Page {
	switch p.Subject = from.Subject; p.Subject {
	case Light:
		p.Light = p.Light.with(from.Light)
	case Displays:
		p.Displays = p.Displays.with(from.Displays)
	case Spectrum:
		p.Spectrum = p.Spectrum.with(from.Spectrum)
	case Lasers:
		p.Lasers = from.Lasers
	case Collection:
		p.Collection = p.Collection.with(from.Collection)
	case Timeline:
		p.Timeline = from.Timeline
	case People:
		p.People = from.People
	case Science:
		p.Science = from.Science
	case Laboratory:
		p.Laboratory = p.Laboratory.with(from.Laboratory)
	case Optics:
		p.Optics = from.Optics
	case Detectors:
		p.Detectors = from.Detectors
	}
	return p
}
