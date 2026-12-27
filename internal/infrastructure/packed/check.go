package packed

import (
	"errors"
	"fmt"
	"slices"

	"luminarium/internal/domain/collection"
	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/lasers"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/moments"
	"luminarium/internal/domain/people"
	"luminarium/internal/domain/pixels"
	"luminarium/internal/domain/science"
	"luminarium/internal/domain/spectrum"
)

// names are those there are of one sort of thing.
type names map[string]bool

// of are the names of some things; an empty one stands for none, so that is always there.
func of[T any](all []T, name func(T) string) names {
	out := names{"": true}
	for _, v := range all {
		out[name(v)] = true
	}
	return out
}

// same is a name that is itself.
func same(s string) string { return s }

// faults are what is wrong with the lists.
type faults []error

// need is a fault for each name that who gives and there is none of.
func (f *faults) need(who string, there names, some ...string) {
	for _, n := range some {
		f.unless(there[n], who, n)
	}
}

// unless is a fault but where what who says holds.
func (f *faults) unless(holds bool, who, says string) {
	if !holds {
		*f = append(*f, fmt.Errorf("%w: %s names %q", ErrData, who, says))
	}
}

// there is every name that another may give.
type there struct {
	families, kinds, groups, objects, works, layouts, bands, shine, when, who, why, figures, tries names
}

// check holds every name to what it names.
func (l lists) check() error {
	t := there{
		families: of(l.families, func(v kinds.Family) string { return v.ID }),
		kinds:    of(l.kinds, func(v kinds.Kind) string { return v.ID }),
		groups:   of(l.groups, func(v collection.Family) string { return v.ID }),
		objects:  of(l.objects, func(v collection.Object) string { return v.ID }),
		works:    of(l.mechanisms, func(v mechanisms.Mechanism) string { return v.ID }),
		layouts:  of(l.pixels, func(v pixels.Layout) string { return v.ID }),
		bands:    of(l.bands, func(v spectrum.Band) string { return v.ID }),
		shine:    of(l.lasers, func(v lasers.Family) string { return v.ID }),
		when:     of(l.moments, func(v moments.Moment) string { return v.ID }),
		who:      of(l.people, func(v people.Person) string { return v.ID }),
		why:      of(l.principles, func(v science.Principle) string { return v.ID }),
		figures:  of(l.figures, func(v science.Figure) string { return v.ID }),
		tries:    of(Experiments, same),
	}
	var f faults
	l.checkKinds(t, &f)
	l.checkMechanisms(&f)
	l.checkLight(t, &f)
	l.checkOptics(t, &f)
	l.checkHistory(t, &f)
	return errors.Join(f...)
}

func (l lists) checkKinds(t there, f *faults) {
	for _, v := range l.families {
		f.unless(v.Branch >= 0 && v.Branch < kinds.Branches && v.Way >= 0 && v.Way < kinds.Ways && (v.Branch == kinds.Displays) == (v.Way != kinds.None), v.ID, "its branch or its way")
		f.need(v.ID, t.objects, v.Object)
		f.need(v.ID, t.kinds, v.Kind)
	}
	for _, v := range l.kinds {
		f.unless(v.Family != "", v.ID, "no family")
		f.need(v.ID, t.families, v.Family)
		f.need(v.ID, t.objects, v.Object)
		f.need(v.ID, t.works, v.Mechanisms...)
		f.need(v.ID, t.why, v.Principles...)
		f.need(v.ID, t.shine, v.Lasers...)
		f.need(v.ID, t.layouts, v.Layouts...)
		f.need(v.ID, t.figures, v.Figures...)
		f.unless((v.Picture == nil) == (v.Shows == ""), v.ID, "a photograph without what is on it")
	}
	for _, v := range l.groups {
		f.need(v.ID, t.objects, v.Object)
	}
	for _, v := range l.objects {
		f.unless(v.Family != "", v.ID, "no family")
		f.need(v.ID, t.groups, v.Family)
		f.need(v.ID, t.kinds, v.Kind)
		f.need(v.ID, t.who, v.Makers...)
	}
}

func (l lists) checkMechanisms(f *faults) {
	for _, v := range l.mechanisms {
		drawn := l.drawings[v.ID]
		f.unless(len(drawn) == v.Stages, v.ID, fmt.Sprintf("%d stages", v.Stages))
		for _, s := range v.Steps {
			for _, n := range s.Stages {
				f.unless(n > 0 && n <= len(drawn), v.ID, fmt.Sprintf("stage %d", n))
			}
		}
		for _, s := range drawn {
			for _, p := range s.Surfaces {
				f.unless(slices.Contains(mechanisms.Patterns, p.Pattern), v.ID, string(p.Pattern))
			}
			for _, a := range s.Lines {
				f.unless(slices.Contains(mechanisms.Styles, a.Style) && len(a.Points) > 1, v.ID, string(a.Style))
			}
		}
	}
	for _, v := range l.pixels {
		for _, p := range v.Parts {
			f.unless(p.Name != "" && slices.Contains(mechanisms.Patterns, mechanisms.Pattern(p.Pattern)), v.ID, p.Pattern)
		}
	}
}

func (l lists) checkLight(t there, f *faults) {
	for _, v := range l.bands {
		f.unless(v.Axis.From > 0 && v.Axis.To > v.Axis.From, v.ID, "no place on the axis")
		f.need(v.ID, t.who, v.People...)
		f.need(v.ID, t.when, v.Moments...)
	}
	for _, v := range l.borders {
		for _, b := range v.Of {
			f.need(v.ID, t.bands, b.Band)
		}
	}
	for _, v := range l.lasers {
		f.need(v.ID, t.works, v.Mechanism)
		for _, a := range v.Lies {
			f.unless(a.From > 0 && a.To >= a.From, v.ID, "no place on the axis")
		}
	}
	for _, v := range l.principles {
		f.unless(v.Group >= 0 && v.Group < science.Groups, v.ID, "its group")
		f.need(v.ID, t.why, v.Near...)
		f.need(v.ID, t.works, v.Mechanisms...)
		f.need(v.ID, t.tries, v.Experiment)
	}
}

// checkOptics holds a component to a principle at least (FR-090) and a detector to a band (FR-091). Each
// has the key of its drawing; the grating's is drawn with it.
func (l lists) checkOptics(t there, f *faults) {
	const keyed = "grating"
	told := of(l.principles, func(v science.Principle) string {
		if v.Formula == nil {
			return ""
		}
		return v.ID
	})
	for _, v := range l.optics {
		f.unless(len(v.Principles) > 0, v.ID, "no principle")
		f.unless((v.Key == "") == (v.ID == keyed), v.ID, "no key or one too many")
		f.need(v.ID, t.why, v.Principles...)
		f.need(v.ID, told, v.Shows)
		f.need(v.ID, t.tries, v.Experiment)
		f.need(v.ID, t.kinds, v.Kinds...)
	}
	for _, v := range l.detectors {
		f.unless(len(v.Bands) > 0, v.ID, "no band")
		f.unless(v.Key != "", v.ID, "no key")
		f.need(v.ID, t.bands, v.Bands...)
		f.need(v.ID, t.why, v.Principles...)
	}
}

func (l lists) checkHistory(t there, f *faults) {
	sorts := of(moments.Sorts, same)
	for _, v := range l.moments {
		f.unless(v.Sort != "" && v.Region != "", v.ID, "no sort or no part of the world")
		f.need(v.ID, sorts, v.Sort)
		f.need(v.ID, t.kinds, v.Kinds...)
		f.need(v.ID, t.who, v.People...)
	}
	for _, v := range l.stories {
		f.unless(len(v.Moments) > 0, v.ID, "no moments")
		f.need(v.ID, t.when, v.Moments...)
	}
}
