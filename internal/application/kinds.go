package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/atlas"

	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/mechanisms"
)

// KindsView is a page of the light sources or of the displays, which are two subjects over one
// list. What is kept has its number, so a new one goes at the end.
type KindsView int

const (
	AllFamilies KindsView = iota
	OneFamily
	OneKind
	OneMechanism
	PixelLayouts // of the displays alone, as the next two
	SideBySideKinds
	PickKind // asks which kind stands beside the others
	kindsViews
)

// KindsAt is where the reader is among the kinds of one of the two. Family, Kind and Mechanism
// are the IDs of those last looked at; Stage is the one of the mechanism's showing, from 0. Layout is
// the ID of the layout of pixels last shown, empty for the first. Beside are the IDs of the displays side by
// side, empty for none; Place is the one that another is being picked for.
type KindsAt struct {
	View                    KindsView
	Family, Kind, Mechanism string
	Stage                   int
	Layout                  string
	Beside                  [MostBeside]string
	Place                   int
}

// with is at gone to the page from is on: what that page does not show stays as the reader left
// it (FR-009).
func (at KindsAt) with(from KindsAt) KindsAt {
	at.View = from.View
	switch from.View {
	case OneFamily:
		at.Family = from.Family
	case OneKind:
		at.Kind = from.Kind
	case OneMechanism:
		at.Mechanism, at.Stage = from.Mechanism, from.Stage
	case PixelLayouts:
		at.Layout = from.Layout
	case SideBySideKinds, PickKind:
		at.Beside, at.Place = from.Beside, from.Place
	}
	return at
}

// kindsAt is that of the branch's subject in p.
func (p *Page) kindsAt(b kinds.Branch) *KindsAt {
	if b == kinds.Displays {
		return &p.Displays
	}
	return &p.Light
}

// subjectOf is the one that shows a branch.
func subjectOf(b kinds.Branch) Subject {
	if b == kinds.Displays {
		return Displays
	}
	return Light
}

// branch is that of the subject showing.
func (d *Desk) branch() kinds.Branch {
	if d.page.Subject == Displays {
		return kinds.Displays
	}
	return kinds.Sources
}

// staged is how a mechanism is drawn stage by stage; none for one with no sentence on how it goes on,
// which was not set out in stages (FR-024).
func (d *Desk) staged(id string) []mechanisms.Stage {
	if m := d.Mechanisms.One(id); m == nil || len(m.Steps) == 0 {
		return nil
	}
	return d.Mechanisms.Drawn(id)
}

// kindsTopic is the desk as these two subjects use it.
type kindsTopic struct{ ofSubject }

func (t kindsTopic) branch() kinds.Branch {
	if t.of == Displays {
		return kinds.Displays
	}
	return kinds.Sources
}

func (t kindsTopic) at() *KindsAt { return t.page.kindsAt(t.branch()) }

// What the notes of these pages belong to and what is told of in Find.
const (
	aKind       = "Kind"
	aMechanism  = "How it works"
	ofAKind     = "kind-"
	ofMechanism = "mechanism-"
)

// aboutKinds is what a page is about: its article is empty where it has none, its key where it
// has no notebook.
type aboutKinds struct{ name, article, key, sort string }

func (t kindsTopic) about() aboutKinds {
	switch at := t.at(); at.View {
	case OneFamily:
		return aboutKinds{name: t.Desk.Kinds.Families.One(at.Family).Name}
	case OneKind:
		k := t.Desk.Kinds.Kinds.One(at.Kind)
		return aboutKinds{k.Name, k.Article, ofAKind + k.ID, aKind}
	case OneMechanism:
		m := t.Mechanisms.One(at.Mechanism)
		return aboutKinds{m.Name, m.Article, ofMechanism + m.ID, aMechanism}
	case SideBySideKinds:
		return aboutKinds{name: "Side by side"}
	case PickKind:
		return aboutKinds{name: "Pick a kind"}
	}
	return aboutKinds{name: t.of.String()}
}

func (t kindsTopic) Heading() string { return t.about().name }
func (t kindsTopic) Reading() string { return t.about().article }

// Called tells the stages of one mechanism apart among the bookmarks.
func (t kindsTopic) Called() string {
	if at := t.at(); at.View == OneMechanism && len(t.staged(at.Mechanism)) > 0 {
		return fmt.Sprintf("%s, stage %d", t.Heading(), at.Stage+1)
	} else if at.View == SideBySideKinds {
		return t.Heading() + ": " + namesOfKinds(t.besideKinds())
	}
	return t.Heading()
}

func (t kindsTopic) Basis() string {
	if t.at().View == OneMechanism {
		return schematic
	}
	return sourced
}

func (t kindsTopic) Matter() (atlas.Thing, bool) {
	of := t.about()
	return atlas.Thing{Key: of.key, Name: of.name, Sort: of.sort}, of.key != ""
}

func (t kindsTopic) Mend(p *Page) {
	at, all, b := p.kindsAt(t.branch()), t.Desk.Kinds, t.branch()
	there := at.View >= 0 && at.View < kindsViews
	switch at.View {
	case OneFamily:
		f := all.Families.One(at.Family)
		there = f != nil && f.Branch == b
	case OneKind:
		there = all.Kinds.One(at.Kind) != nil && all.BranchOf(at.Kind) == b
	case OneMechanism:
		m := t.Mechanisms.One(at.Mechanism)
		there = m != nil && m.Display == (b == kinds.Displays)
	case PixelLayouts, SideBySideKinds, PickKind:
		there = b == kinds.Displays
	}
	if !there {
		at.View = AllFamilies
	}
	if at.Stage < 0 || at.Stage >= max(1, len(t.staged(at.Mechanism))) {
		at.Stage = 0
	}
	if t.Pixels.One(at.Layout) == nil {
		at.Layout = ""
	}
	to := together
	if at.View == PickKind {
		to = picking
	}
	t.sidesOfKinds(at).mend(to, at.View == SideBySideKinds || at.View == PickKind)
}

func (t kindsTopic) Enter() { t.at().View = AllFamilies }

// Lead goes from picking a kind back to where that was asked for, from any other page to all of them.
func (t kindsTopic) Lead() {
	if t.at().View == PickKind {
		t.KindsBeside().Back()
		return
	}
	t.Enter()
}

// Step goes to the family, the kind or the stage so many on; the last leads to the first (FR-023).
func (t kindsTopic) Step(n int) {
	at, b := t.at(), t.branch()
	switch at.View {
	case OneFamily:
		of := t.Desk.Kinds.FamiliesOf(b)
		here := slices.IndexFunc(of, func(f *kinds.Family) bool { return f.ID == at.Family })
		at.Family = of[round(here+n, len(of))].ID
	case OneKind:
		of := t.Desk.Kinds.In(b)
		here := slices.IndexFunc(of, func(k *kinds.Kind) bool { return k.ID == at.Kind })
		at.Kind = of[round(here+n, len(of))].ID
	case OneMechanism:
		if all := len(t.staged(at.Mechanism)); all > 0 {
			at.Stage = round(at.Stage+n, all)
		}
	}
}

// round is a place among so many, where the last leads to the first.
func round(at, all int) int { return (at%all + all) % all }

// Entries are the families, the kinds by all their names and how they work (FR-014).
func (t kindsTopic) Entries() (out []atlas.Findable[Page]) {
	b := t.branch()
	add := func(name, under string, also []string, at KindsAt) {
		p := Page{Subject: t.of}
		*p.kindsAt(b) = at
		out = append(out, atlas.Findable[Page]{Name: name, Under: under, Also: also, Page: p})
	}
	for _, f := range t.Desk.Kinds.FamiliesOf(b) {
		add(f.Name, "Family of kinds, "+t.of.String(), nil, KindsAt{View: OneFamily, Family: f.ID})
	}
	for _, k := range t.Desk.Kinds.In(b) {
		add(k.Name, aKind+", "+t.Desk.Kinds.Families.One(k.Family).Name, k.Also, KindsAt{View: OneKind, Kind: k.ID})
	}
	for _, m := range t.Mechanisms.Of(b == kinds.Displays) {
		add(m.Name, aMechanism, nil, KindsAt{View: OneMechanism, Mechanism: m.ID})
	}
	return out
}

// OnPixels reports whether the layouts of pixels are showing.
func (d *Desk) OnPixels() bool {
	return d.page.Subject == Displays && d.page.Displays.View == PixelLayouts
}

// SeePixels shows them.
func (d *Desk) SeePixels() { d.page.Subject, d.page.Displays.View = Displays, PixelLayouts }

// KindsShowing is which page of these two subjects shows.
func (d *Desk) KindsShowing() KindsView { return d.page.kindsAt(d.branch()).View }
