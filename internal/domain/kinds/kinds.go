// Package kinds is the light sources and the displays, each a branch of its own, with the families
// they stand in.
package kinds

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Branch is which of the two a family belongs to.
type Branch int

// The branches (FR-020, FR-027).
const (
	Sources Branch = iota
	Displays
	Branches // how many there are
)

// Way is how the picture of a display reaches the eye.
type Way int

// The ways, in the order the families of displays are listed; None is of a light source.
const (
	None Way = iota
	Emits
	LetsThrough
	SendsBack
	Throws
	Ways // how many there are
)

// String is the way's heading.
func (w Way) String() string {
	return [Ways]string{"", "Give light", "Let it through", "Send it back", "Throw it"}[w]
}

// Family is the kinds that give light, or make a picture, in one way. Name is short enough for its
// card and Gives says how they do. Way is the one most of its displays have. Object is the ID of
// the one whose photograph stands for it; where none is held Kind has the ID of the kind whose own
// photograph does.
type Family struct {
	ID, Name, Gives string
	Branch          Branch
	Way             Way
	Object, Kind    string
}

// First is the first date a source gives for a kind. Of says what it is the date of, where the
// source does.
type First struct {
	Date, Of string
	Year     int
	Words    cited.Words
}

// Kind is one sort of light source or display. Driven is what drives it, From what the light comes
// from and Line the few words of its card. First is nil where no source read has a date. Ways are
// those of a display. Object is the one its page shows, empty where none is held; Picture is then
// a photograph of the kind itself with what is on it, nil where there is no free one.
type Kind struct {
	ID, Name, Family                                 string
	Also                                             []string
	Driven, From, Line                               string
	Ways                                             []Way
	Words                                            []cited.Words
	Article                                          string
	First                                            *First
	Object, Shows                                    string
	Picture                                          *cited.Picture
	Mechanisms, Principles, Lasers, Layouts, Figures []string
}

// List is the families and the kinds, both in the order they are shown: the kinds family by family.
type List struct {
	Families *keyed.List[Family]
	Kinds    *keyed.List[Kind]
}

// New is a list of these.
func New(families []Family, kinds []Kind) *List {
	return &List{
		Families: keyed.New(families, func(f *Family) string { return f.ID }),
		Kinds:    keyed.New(kinds, func(k *Kind) string { return k.ID }),
	}
}

// FamiliesOf are the families of a branch; InWay those of the displays that make their picture so.
func (l *List) FamiliesOf(b Branch) []*Family {
	return l.Families.Where(func(f *Family) bool { return f.Branch == b })
}

func (l *List) InWay(w Way) []*Family {
	return l.Families.Where(func(f *Family) bool { return f.Way == w })
}

// Of are the kinds of a family; In those of a whole branch.
func (l *List) Of(family string) []*Kind {
	return l.Kinds.Where(func(k *Kind) bool { return k.Family == family })
}

func (l *List) In(b Branch) []*Kind {
	return l.Kinds.Where(func(k *Kind) bool { return l.BranchOf(k.ID) == b })
}

// BranchOf is the branch a kind belongs to.
func (l *List) BranchOf(kind string) Branch {
	if k := l.Kinds.One(kind); k != nil {
		if f := l.Families.One(k.Family); f != nil {
			return f.Branch
		}
	}
	return Sources
}

// WorkingBy are the kinds that a mechanism is in; Behind those that a principle explains; Laser the
// one that a family of masers or lasers is, nil for none.
func (l *List) WorkingBy(mechanism string) []*Kind {
	return l.Kinds.Where(func(k *Kind) bool { return slices.Contains(k.Mechanisms, mechanism) })
}

func (l *List) Behind(principle string) []*Kind {
	return l.Kinds.Where(func(k *Kind) bool { return slices.Contains(k.Principles, principle) })
}

func (l *List) Laser(id string) *Kind {
	for _, k := range l.Kinds.Where(func(k *Kind) bool { return slices.Contains(k.Lasers, id) }) {
		return k
	}
	return nil
}

// Photograph is the key a photograph of the kind itself is kept by.
func (k *Kind) Photograph() string { return "kind-" + k.ID }
