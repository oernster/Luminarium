// Package lasers is the families of masers and lasers.
package lasers

import (
	"slices"

	"luminarium/internal/domain/spectrum"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Family is one of them. Maser says that it gives microwaves and no light. Shown is its wavelength
// as its source prints it, empty where none gives one; Lies are the places on the axis that stand
// for it, each a single one or a stretch, none where the source gives no figure. Medium is what
// gives the light and Runs whether it comes in pulses, empty where no source says.
type Family struct {
	ID, Name, Short     string
	Sort                string // what the medium is, as "gas"
	Maser               bool
	Medium, Shown, Runs string
	Lies                []spectrum.Axis
	Words               []cited.Words
	Firsts              []spectrum.Event
	Article             string
	Mechanism           string
}

// The lines on harm (FR-037). They give no limit: others set those.
const (
	HarmSeen   = "Laser light can harm, seen or not. Limits exist; none is given here."
	HarmUnseen = "Light that nobody sees can harm too. Limits exist; none is given here."
)

// Seen says that some of the family's light can be seen.
func (f *Family) Seen() bool {
	for _, a := range f.Lies {
		if a.From <= spectrum.Seen.To && a.To >= spectrum.Seen.From {
			return true
		}
	}
	return false
}

// Harm is the line on harm for its page: only light outside what is seen is called unseen, which
// needs a figure.
func (f *Family) Harm() string {
	if len(f.Lies) > 0 && !f.Seen() {
		return HarmUnseen
	}
	return HarmSeen
}

// What there is to tell of all of them: how they work, that the maser came first, whom sources
// credit and who sets the limits.
const (
	Stimulated = "stimulated"
	Inversion  = "inversion"
	MaserFirst = "maser-and-laser"
	Credit     = "credit"
	Safety     = "safety"
)

// Talk is what sources say about one of those.
type Talk struct {
	ID    string
	Words []cited.Words
}

// List is the families, the masers first since they came first, with what is told of all of them.
type List struct {
	*keyed.List[Family]
	Talk *keyed.List[Talk]
}

// New is a list of families with what is told of all of them.
func New(all []Family, talk []Talk) *List {
	return &List{keyed.New(all, func(f *Family) string { return f.ID }), keyed.New(talk, func(t *Talk) string { return t.ID })}
}

// Within are the families with light in a part of the spectrum.
func (l *List) Within(a spectrum.Axis) []*Family {
	return l.Where(func(f *Family) bool {
		return slices.ContainsFunc(f.Lies, func(at spectrum.Axis) bool { return at.From <= a.To && at.To >= a.From })
	})
}
