package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"

	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/moments"
)

// MechanismPage is how a source or a display works. One set out in stages shows the one Drawn, with
// the sentences told of it in Said, none where no source has one (FR-023); one that was not has its
// words alone (FR-024). Words are all that is told of it.
type MechanismPage struct {
	Drawn   *mechanisms.Stage
	Stage   int // from 0
	Stages  []string
	Title   string // over the list of the stages
	Said    []string
	Notes   []string // under the drawing
	Words   []atlas.Group
	Ways    []string
	Article bool // there is one to read
}

const (
	swaying  = "how the light sways"
	sways    = "The marks at the right show how the light sways at each height."
	explains = "This drawing explains. It is not to scale and of no one maker's design."
)

// fewWords are small numbers as a heading has them.
var fewWords = map[int]string{1: "one", 2: "two", 3: "three", 4: "four", 5: "five", 6: "six"}

// TheMechanism is that page.
func (d *Desk) TheMechanism() MechanismPage {
	m := d.mechanismShowing()
	of := MechanismPage{Words: mechanismGroups(m), Ways: d.mechanismWays(m).Names(), Article: m.Article != ""}
	all := d.staged(m.ID)
	if len(all) == 0 {
		return of
	}
	of.Stage = d.page.kindsAt(d.branch()).Stage
	of.Drawn, of.Title = &all[of.Stage], "The "+or(fewWords[len(all)], atlas.Count(len(all)))+" stages"
	for _, s := range all {
		of.Stages = append(of.Stages, text.Capital(s.Name))
	}
	for _, s := range m.At(of.Stage + 1) {
		of.Said = append(of.Said, s.Words.Sentences...)
	}
	if slices.ContainsFunc(of.Drawn.Labels, func(l mechanisms.Label) bool { return l.Words == swaying }) {
		of.Notes = append(of.Notes, sways)
	}
	of.Notes = append(of.Notes, explains)
	if m.Unlike != "" {
		of.Notes = append(of.Notes, m.Unlike)
	}
	of.Notes = append(of.Notes, panel)
	return of
}

// SeeStage shows the stage at a place among those of the mechanism showing.
func (d *Desk) SeeStage(at int) { d.page.kindsAt(d.branch()).Stage = at }

func (d *Desk) mechanismShowing() *mechanisms.Mechanism {
	return d.Mechanisms.One(d.page.kindsAt(d.branch()).Mechanism)
}

// mechanismGroups are all the words told of one. A sentence that two parts of it have stands in the
// first; a part of the thing always has its own.
func mechanismGroups(m *mechanisms.Mechanism) []atlas.Group {
	seen, of := map[string]bool{}, atlas.Group{Title: aMechanism}
	add := func(label string, always bool, words ...cited.Words) {
		for _, w := range words {
			var fresh []string
			for _, s := range w.Sentences {
				if always || !seen[s] {
					fresh = append(fresh, s)
				}
				seen[s] = true
			}
			if len(fresh) > 0 {
				said := strings.Join(fresh, " ")
				of.Rows = append(of.Rows, atlas.Row{Label: label, Value: said, Short: said})
			}
		}
	}
	add("What it is", false, m.Explains...)
	for i, s := range m.Steps {
		add(fmt.Sprintf("Step %d", i+1), true, s.Words)
	}
	for _, p := range m.Parts {
		add("Part: "+p.Name, true, p.Words)
	}
	add("History", false, m.History...)
	add("Disputed", true, m.Disputed...)
	add("Other forms", false, m.Forms...)
	add("Sources differ", true, m.Differ...)
	return []atlas.Group{of}
}

// mechanismWays are the pages a mechanism leads to: the kinds it is in, the science of it and the
// moments of those kinds, one of each, then the rest.
func (d *Desk) mechanismWays(m *mechanisms.Mechanism) atlas.Ways {
	var of, why []atlas.Way
	var happened []*moments.Moment
	for _, k := range d.Kinds.WorkingBy(m.ID) {
		of = append(of, d.kindWay(k))
		for _, e := range d.Moments.Of(k.ID) {
			if !slices.Contains(happened, e) {
				happened = append(happened, e)
			}
		}
	}
	for _, p := range d.Science.In(m.ID) {
		why = append(why, d.scienceWay(p.ID))
	}
	return inTurn(of, why, d.momentWays(happened))
}

func (d *Desk) kindWay(k *kinds.Kind) atlas.Way {
	return atlas.Way{Name: aKind + ": " + k.Name, See: func() { d.SeeKind(k.ID) }}
}
