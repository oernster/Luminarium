package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/moments"
	"luminarium/internal/domain/science"
)

// KindPage is one kind (FR-021). Ways are the names of the pages it leads to. Objects says that the
// collection has some of it.
type KindPage struct {
	Picture KindPicture
	Facts   []atlas.Row
	Said    []string
	Figures []KindFigure
	Ways    []string
	Objects bool
	Article bool // there is one to read
	Beside  bool // it can stand side by side with others of its subject
	Panel   string
}

// KindFigure is a figure with all that it holds for (FR-025).
type KindFigure struct{ What, Value, Terms string }

const (
	firstKnown = "First known"
	theObjects = "Objects"
)

// TheKind is that page.
func (d *Desk) TheKind() KindPage {
	k := d.kindShowing()
	of := KindPage{
		Picture: d.kindPicture(k), Facts: append(lightOf(k), atlas.Row{Label: firstKnown, Value: firstOf(k, NotKnown)}),
		Said: sentences(k.Words), Figures: d.kindFigures(k), Ways: d.kindWays(k).Names(), Objects: len(d.Collection.OfKind(k.ID)) > 0, Panel: panel,
		Article: k.Article != "", Beside: d.branch() == kinds.Displays,
	}
	if !of.Objects {
		of.Facts = append(of.Facts, atlas.Row{Label: theObjects, Value: NotAnObject})
	}
	return of
}

func (d *Desk) kindShowing() *kinds.Kind {
	return d.Kinds.Kinds.One(d.page.kindsAt(d.branch()).Kind)
}

// SeeObjectsOfKind shows the objects of the kind showing; SeePictured the one on its photograph.
func (d *Desk) SeeObjectsOfKind() {
	d.SeeObjectsOf(Choice{Kind: Choice{}.Kind.Turned(d.kindShowing().ID)})
}

func (d *Desk) SeePictured() { d.SeeObject(d.kindPicture(d.kindShowing()).Photo.Object) }

// SeeDrawn shows the mechanism whose drawing shows the kind.
func (d *Desk) SeeDrawn() {
	of := d.kindShowing().Mechanisms
	d.SeeMechanism(of[slices.IndexFunc(of, func(id string) bool { return len(d.staged(id)) > 0 })])
}

// sentences are those of some words, one after another.
func sentences(of []cited.Words) (out []string) {
	for _, w := range of {
		out = append(out, w.Sentences...)
	}
	return out
}

// How a figure is told.
const (
	noneGiven    = "no free source gives one"
	asPrinted    = "as printed" // is given of a figure whose source says no more
	noTerms      = "its source gives no conditions"
	lumensAWatt  = "lm/W"
	lumensInFull = "lumens per watt"
	thousandUnit = "1,000 "
	theFigure    = "Any figure"
)

// kindFigures are the figures of a kind. Those of one sort that hold for the same stand together. A
// kind for which no source gives how much light a watt makes says so (FR-026); what gives nothing
// that eyes see has no such figure to miss.
func (d *Desk) kindFigures(k *kinds.Kind) (out []KindFigure) {
	efficacy := false
	for _, of := range d.alikeOf(k) {
		efficacy = efficacy || strings.HasPrefix(of[0].Quantity, science.Efficacy)
		out = append(out, figured(of, k.Name))
	}
	unseen := slices.ContainsFunc(k.Lasers, func(id string) bool {
		l := d.Lasers.One(id)
		return len(l.Lies) > 0 && !l.Seen()
	})
	switch {
	case !efficacy && !unseen:
		return append(out, KindFigure{capital(science.Efficacy), NotKnown, noneGiven})
	case len(out) == 0:
		return []KindFigure{{theFigure, NotKnown, noneGiven}}
	}
	return out
}

// alikeOf are the figures of a kind, those that are alike together.
func (d *Desk) alikeOf(k *kinds.Kind) (all [][]*science.Figure) {
	for _, id := range k.Figures {
		f := d.Science.Figures.One(id)
		if last := len(all) - 1; last >= 0 && alike(all[last][0], f) {
			all[last] = append(all[last], f)
			continue
		}
		all = append(all, []*science.Figure{f})
	}
	return all
}

// eachOf are the values of some that are alike, each after what tells it from the others.
func eachOf(of []*science.Figure) string {
	var each []string
	for _, one := range of {
		_, which := parted(one.Thing)
		each = append(each, which+" "+withUnit(one))
	}
	return strings.Join(each, ", ")
}

// parted is what a figure is of, with what tells it from another of the same, as its colour.
func parted(thing string) (of, which string) {
	if at := strings.LastIndex(thing, ", "); at >= 0 {
		return thing[:at], thing[at+len(", "):]
	}
	return thing, ""
}

// alike says that two figures are of one sort and hold for the same.
func alike(a, b *science.Figure) bool {
	ofA, whichA := parted(a.Thing)
	ofB, whichB := parted(b.Thing)
	return ofA == ofB && whichA != "" && whichB != "" && a.Quantity == b.Quantity && a.Unit == b.Unit &&
		a.Of == b.Of && a.Given == b.Given && a.Count == b.Count && a.From == b.From
}

// figured is one row of some that are alike, else of one.
func figured(of []*science.Figure, kind string) KindFigure {
	f := of[0]
	thing, value := f.Thing, withUnit(f)
	if len(of) > 1 {
		thing, _ = parted(f.Thing)
		value = eachOf(of)
	}
	given := f.Given
	if given == "" || given == asPrinted {
		given = noTerms
	}
	terms := []string{f.Of, given}
	if !strings.EqualFold(thing, kind) {
		terms = append([]string{thing}, terms...)
	}
	if f.Count > 0 {
		terms = append(terms, atlas.Count(f.Count)+" counted")
	}
	return KindFigure{capital(f.Quantity), value, strings.Join(terms, "; ")}
}

// withUnit is a value as printed with its unit, which some have within.
func withUnit(f *science.Figure) string {
	switch {
	case f.Unit == "" || strings.Contains(f.Value, f.Unit) || f.Unit == lumensAWatt && strings.Contains(f.Value, lumensInFull):
		return f.Value
	case strings.HasPrefix(f.Unit, thousandUnit):
		return f.Value + " × " + f.Unit
	}
	return f.Value + " " + f.Unit
}

func capital(words string) string { return strings.ToUpper(words[:1]) + words[1:] }

// kindWays are the pages a kind leads to: one of each sort, then the rest of them (FR-021).
func (d *Desk) kindWays(k *kinds.Kind) atlas.Ways {
	happened := d.Moments.Of(k.ID)
	var works, why, who, layouts, lasers []atlas.Way
	for _, id := range k.Mechanisms {
		works = append(works, atlas.Way{Name: "Mechanism: " + d.Mechanisms.One(id).Name, See: func() { d.SeeMechanism(id) }})
	}
	for _, id := range k.Principles {
		why = append(why, d.scienceWay(id))
	}
	seen := map[string]bool{}
	for _, m := range happened {
		for _, id := range m.People {
			if !seen[id] {
				seen[id] = true
				who = append(who, atlas.Way{Name: "Person: " + d.People.One(id).Name, See: func() { d.SeePerson(id) }})
			}
		}
	}
	for _, id := range k.Layouts {
		layouts = append(layouts, atlas.Way{Name: "Pixels: " + d.Pixels.One(id).Name, See: d.SeePixels})
	}
	for _, id := range k.Lasers {
		lasers = append(lasers, atlas.Way{Name: "Laser: " + d.Lasers.One(id).Name, See: func() { d.SeeLaser(id) }})
	}
	return inTurn(works, why, who, d.momentWays(happened), layouts, lasers)
}

func (d *Desk) scienceWay(id string) atlas.Way {
	return atlas.Way{Name: "Science: " + d.Science.One(id).Title, See: func() { d.SeePrinciple(id) }}
}

func (d *Desk) momentWays(of []*moments.Moment) (out []atlas.Way) {
	for _, m := range of {
		out = append(out, atlas.Way{Name: "Moment: " + m.Label, See: func() { d.SeeMoment(m.ID) }})
	}
	return out
}

// inTurn is the first of each sort, then the rest sort by sort.
func inTurn(sorts ...[]atlas.Way) (out atlas.Ways) {
	var rest []atlas.Way
	for _, of := range sorts {
		if len(of) > 0 {
			out, rest = append(out, of[0]), append(rest, of[1:]...)
		}
	}
	return append(out, rest...)
}

// FollowKind goes the way at a place among those of the page showing.
func (d *Desk) FollowKind(at int) {
	if d.KindsShowing() == OneMechanism {
		d.mechanismWays(d.mechanismShowing())[at].See()
		return
	}
	d.kindWays(d.kindShowing())[at].See()
}
