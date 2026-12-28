// Package speed times the pages; it holds no checks (TESTING.md says how to run
// it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"

	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/infrastructure/packed"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/paint"
	"luminarium/internal/ui/shot"
	"luminarium/testkit"
)

// page is one screen: how it is come to and how it is drawn.
type page struct {
	name string
	to   func()
	draw func(*paint.Painter) atlas.Drawn
}

var pictures = atlas.Pictures{Read: packed.Picture, Log: log.Default()}

// afresh is p with every photograph still to be read.
func afresh(p *paint.Painter) *paint.Painter { return p.Showing(pictures) }

// laboratory draws whichever of its pages shows.
func laboratory(d *application.Desk) func(*paint.Painter) atlas.Drawn {
	return func(p *paint.Painter) atlas.Drawn { return p.Laboratory(d.Head(), d.TheLaboratory()) }
}

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(testkit.Sources(), shot.Sample(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log.Default())
	pages := []page{
		{"front", func() {}, func(p *paint.Painter) atlas.Drawn { return p.Front(d.TheFront()) }},
		{"front, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Front(d.TheFront()) }},
		{"kinds", func() { d.Show(application.Light) }, func(p *paint.Painter) atlas.Drawn { return p.Kinds(d.Head(), d.TheKinds()) }},
		{"family", func() { d.SeeFamily("discharge-in-a-gas") }, func(p *paint.Painter) atlas.Drawn { return p.Family(d.Head(), d.TheFamily()) }},
		{"family, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Family(d.Head(), d.TheFamily()) }},
		{"kind", func() { d.SeeKind("oled") }, func(p *paint.Painter) atlas.Drawn { return p.Kind(d.Head(), d.TheKind(), 0, "") }},
		{"kind, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Kind(d.Head(), d.TheKind(), 0, "") }},
		{"mechanism", func() { d.SeeMechanism("active_matrix") }, func(p *paint.Painter) atlas.Drawn { return p.Mechanism(d.Head(), d.TheMechanism(), 0, "") }},
		{"kinds, the first time", func() { d.Show(application.Light) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Kinds(d.Head(), d.TheKinds()) }},
		{"pixels", func() { d.SeePixels() }, func(p *paint.Painter) atlas.Drawn { return p.Pixels(d.Head(), d.ThePixels()) }},
		{"spectrum", func() { d.Show(application.Spectrum) }, func(p *paint.Painter) atlas.Drawn { return p.Spectrum(d.Head(), d.TheSpectrum()) }},
		{"band", func() { d.SeeBand("x-rays") }, func(p *paint.Painter) atlas.Drawn { return p.Band(d.Head(), d.TheBand(), "") }},
		{"band, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Band(d.Head(), d.TheBand(), "") }},
		{"lasers", func() { d.Show(application.Lasers) }, func(p *paint.Painter) atlas.Drawn { return p.Lasers(d.Head(), d.TheLasers(), "") }},
		{"laser", func() { d.SeeLaser("ruby") }, func(p *paint.Painter) atlas.Drawn { return p.Lasers(d.Head(), d.TheLasers(), "") }},
		{"laser with its photograph, the first time", func() { d.SeeLaser("helium-neon") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Lasers(d.Head(), d.TheLasers(), "") }},
		{"collection", func() { d.Show(application.Collection) }, func(p *paint.Painter) atlas.Drawn { return p.Collection(d.Head(), d.TheCollection(), 0) }},
		{"choose", func() { d.StartChoosing() }, func(p *paint.Painter) atlas.Drawn { return p.Choose(d.Head(), d.TheChoices(), 0) }},
		{"collection, the first time", func() { d.Show(application.Collection) }, func(p *paint.Painter) atlas.Drawn {
			return afresh(p).Collection(d.Head(), d.TheCollection(), 0)
		}},
		{"object", func() { d.SeeObject("cleveland-museum-of-art-2017-13") }, func(p *paint.Painter) atlas.Drawn { return p.Object(d.Head(), d.TheObject()) }},
		{"compare, the first time", func() {
			for _, id := range []string{"cleveland-museum-of-art-1951-539", "the-metropolitan-museum-of-2002-391-1a-e", "national-museum-of-african-2017-111-5"} {
				d.SeeObject(id)
				d.StartCompare()
			}
		}, func(p *paint.Painter) atlas.Drawn {
			return afresh(p).Compare(d.Head(), d.TheCompare(application.NothingAsked))
		}},
		{"pick, the first time", func() { d.ObjectsBeside().PickFor(0) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Pick(d.Head(), d.ThePick(), 0) }},
		{"kinds side by side, the first time", func() {
			d.SeeKind("oled")
			d.CompareKinds()
			for _, id := range []string{"tn-lcd", "electrophoretic"} {
				d.KindsBeside().PickFor(application.MostBeside)
				d.KindsBeside().Picked(id)
			}
		}, func(p *paint.Painter) atlas.Drawn {
			return afresh(p).CompareKinds(d.Head(), d.TheKindsCompared(application.NothingAsked))
		}},
		{"kinds to pick from, the first time", func() { d.KindsBeside().PickFor(0) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).PickKinds(d.Head(), d.TheKindsToPick(), 3) }},
		{"story, the first time", func() { d.SeeStory("electric-lighting", 5) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).StoryStep(d.Head(), d.TheStory(), "") }},
		{"moment, the first time", func() { d.SeeMoment("first-ammonia-maser") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Moment(d.Head(), d.TheMoment(), "") }},
		{"person, the first time", func() { d.SeePerson("townes") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Person(d.Head(), d.ThePerson(), "") }},
		{"people, the first time", func() { d.Show(application.People) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).People(d.Head(), d.ThePeople(), 0) }},
		{"timeline", func() { d.Show(application.Timeline) }, func(p *paint.Painter) atlas.Drawn { return p.Timeline(d.Head(), d.TheTimeline(), 7) }},
		{"people", func() { d.Show(application.People) }, func(p *paint.Painter) atlas.Drawn { return p.People(d.Head(), d.ThePeople(), 0) }},
		{"science", func() { d.Show(application.Science) }, func(p *paint.Painter) atlas.Drawn { return p.Science(d.Head(), d.TheScience(), 0) }},
		{"principle", func() { d.SeePrinciple("total-internal-reflection") }, func(p *paint.Painter) atlas.Drawn { return p.Principle(d.Head(), d.ThePrinciple(), "") }},
		{"optics", func() { d.Show(application.Optics) }, func(p *paint.Painter) atlas.Drawn {
			all, chosen := d.TheOptics()
			return p.Optics(d.Head(), all, chosen, 0)
		}},
		{"optic", func() { d.SeeOpticAt(0) }, func(p *paint.Painter) atlas.Drawn { return p.Optic(d.Head(), d.TheOptic(), "") }},
		{"detectors", func() { d.Show(application.Detectors) }, func(p *paint.Painter) atlas.Drawn { return p.Detectors(d.Head(), d.TheDetectors()) }},
		{"detector", func() { d.SeeDetectorAt(0) }, func(p *paint.Painter) atlas.Drawn { return p.Detector(d.Head(), d.TheDetector(), "") }},
		{"what a detector gives", func() { d.SeeWhatIsGiven() }, func(p *paint.Painter) atlas.Drawn { return p.Given(d.Head(), d.WhatADetectorGives()) }},
		{"laboratory", func() { d.Show(application.Laboratory) }, laboratory(d)},
		{"photon", func() { d.SeeExperiment(application.OnePhoton) }, laboratory(d)},
		{"body", func() { d.SeeExperiment(application.GlowingBody) }, laboratory(d)},
		{"refraction", func() { d.SeeExperiment(application.Refraction) }, laboratory(d)},
		{"prism", func() { d.SeeExperiment(application.ThePrism) }, laboratory(d)},
		{"surface", func() { d.SeeExperiment(application.OnASurface) }, laboratory(d)},
		{"size", func() { d.SeeExperiment(application.DisplaySize) }, laboratory(d)},
		{"slits", func() { d.SeeExperiment(application.TwoSlits) }, laboratory(d)},
		{"polarisers", func() { d.SeeExperiment(application.Polarisers) }, laboratory(d)},
		{"fibre", func() { d.SeeExperiment(application.Fibre) }, laboratory(d)},
		{"matrix", func() { d.SeeExperiment(application.TheMatrix) }, func(p *paint.Painter) atlas.Drawn { return p.Matrix(d.Head(), d.ThisMatrix()) }},
		{"mixing", func() { d.SeeExperiment(application.Mixing) }, func(p *paint.Painter) atlas.Drawn { return p.Matrix(d.Head(), d.ThisMatrix()) }},
		{"rows", func() { d.SeeExperiment(application.RowByRow) }, func(p *paint.Painter) atlas.Drawn { return p.Matrix(d.Head(), d.ThisMatrix()) }},
		{"board", func() { d.SeeExperiment(application.RealBoard) }, func(p *paint.Painter) atlas.Drawn { return p.Matrix(d.Head(), d.ThisMatrix()) }},
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	for _, page := range pages {
		page.to()
		for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
			p := paint.New(g, fonts, screens.About{}).Showing(pictures)
			b.Run(fmt.Sprintf("%s/%s", page.name, g.Layout), func(b *testing.B) {
				for b.Loop() {
					if err := qtfb.Pack(surface, page.draw(p).Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
