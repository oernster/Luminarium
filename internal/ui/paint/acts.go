package paint

import (
	"slices"

	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
)

// Where the acts of each subject's own pages start; they are beside those pages.
const (
	KindsActs  = atlas.Own + atlas.Each*iota
	PixelsActs // the layouts of pixels
	SpectrumActs
	LasersActs
	CollectionActs
	ObjectActs // an object's page and the objects side by side
	TimelineActs
	PeopleActs
	ScienceActs
	OpticsActs
	DetectorsActs
	LaboratoryActs
	MatrixActs // mixing, the matrix, row by row and the real board
	FrontActs
)

// SeeDay opens the page of the object of the day.
const SeeDay = FrontActs

// firsts are the foot's second control: from an inner page of a subject the way back to the one it
// opens on, from that one the way on to another subject.
var firsts = atlas.Firsts{Control: map[int]atlas.Control{}, Onward: map[int]atlas.Control{}}

func init() {
	for _, of := range []struct {
		from  application.Subject
		first string // what the page it opens on is called at the foot
		on    application.Subject
	}{
		{application.Light, "Families", application.Displays}, {application.Displays, "Displays", application.Light},
		{application.Spectrum, "List", application.Science}, {application.Lasers, "Lasers", application.Spectrum},
		{application.Collection, "Objects", application.Timeline}, {application.Timeline, "Timeline", application.People},
		{application.People, "People", application.Timeline}, {application.Science, "Science", application.Laboratory},
		{application.Laboratory, "Experiments", application.Science},
		{application.Optics, "Optics", application.Science}, {application.Detectors, "List", application.Science},
	} {
		firsts.Control[int(of.from)] = atlas.Control{Label: of.first, Nav: atlas.NavFirst}
		firsts.Onward[int(of.from)] = atlas.Control{Label: of.on.String(), Act: atlas.Open, At: slices.Index(application.Subjects, of.on)}
	}
}
