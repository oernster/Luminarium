package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
)

// FR-090: every page of the list holds its names with a drawing over each; every component holds its
// drawing with its key, its facts, its formula, its words and where it leads.
func TestTheOpticsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Optics)
		all, chosen := r.TheOptics()
		r.EachPage("optics", func(page int) atlas.Drawn { return r.p.Optics(r.Head(), all, chosen, page) })
		r.Fits("the page chosen", r.p.Optics(r.Head(), all, chosen, -1))
		for i, c := range all {
			r.SeeOpticAt(i)
			of := r.TheOptic()
			r.Letters(c.Name, c.Name+c.Short+of.Key+strings.Join(of.Told, "")+strings.Join(of.Also, ""))
			for _, f := range of.Facts {
				r.Letters(c.Name, f.Label+f.Value)
			}
			r.Fits(c.Name, r.p.Optic(r.Head(), of, atlaskit.Coming[i%len(atlaskit.Coming)]))
		}
	})
}

// FR-091: so do the list of the detectors, each of them and what a detector gives.
func TestTheDetectorsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Detectors)
		list := r.TheDetectors()
		r.Fits("detectors", r.p.Detectors(r.Head(), list))
		r.SeeWhatIsGiven()
		given := r.WhatADetectorGives()
		r.Letters("what a detector gives", given.Lead+given.Ways[0].Words+given.Ways[1].Words+given.Ways[2].Words)
		r.Fits("what a detector gives", r.p.Given(r.Head(), given))
		for i, row := range list.Rows {
			r.SeeDetectorAt(i)
			of := r.TheDetector()
			r.Letters(row.Name, row.Name+of.Key+strings.Join(of.Steps, "")+strings.Join(of.Told, "")+strings.Join(of.Also, ""))
			for _, f := range append(of.Facts, of.Figures...) {
				r.Letters(row.Name, f.Label+f.Value+f.Note)
			}
			r.Fits(row.Name, r.p.Detector(r.Head(), of, atlaskit.Coming[i%len(atlaskit.Coming)]))
		}
	})
}
