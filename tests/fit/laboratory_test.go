package fit

import (
	"fmt"
	"testing"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
)

// labParts is how many share the work of each layout.
const labParts = 4

// shows holds the page showing to its words, its places and the letters of the font.
func (r rig) shows(what string) {
	r.Helper()
	of := r.TheLaboratory()
	for _, v := range of.Settings {
		what += ", " + v.Value
		r.Letters(what, v.Label+v.Value+v.Under)
	}
	for _, v := range of.Rows {
		r.Letters(what, v.Label+v.Note+v.Value)
	}
	r.Fits(what, r.p.Laboratory(r.Head(), of))
}

// FR-001, FR-070: the page of the experiments holds a card for each.
func TestLaboratoryFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Laboratory)
		r.shows("laboratory")
	})
}

// labViews are the experiments that are this part's, by their page.
var labViews = []application.LaboratoryView{application.OnePhoton, application.GlowingBody, application.Refraction, application.ThePrism, application.OnASurface, application.DisplaySize, application.OneSlit, application.TwoSlits, application.Polarisers, application.Fibre, application.LEDColour, application.Modes}

// FR-071, FR-072: each experiment holds its words, its drawing and its chart at every step of every
// setting that has no more than some hundreds, at some of the others' and at both their limits.
func TestEveryStepOfTheExperimentsFits(t *testing.T) {
	const most, some = 100, 25 // steps of a knob that are all drawn; about how many of one with more are
	parted(t, labParts, func(r rig, part int) {
		n := 0
		first := r.Page().Laboratory
		for _, v := range labViews {
			r.SeeExperiment(v)
			for _, k := range r.TheLaboratory().Settings {
				if n++; n%labParts != part {
					continue
				}
				r.Set(func(at *application.LaboratoryAt) { *at = first; at.View = v })
				for r.setting(k.Knob).Less {
					r.Change(k.Knob, -1)
				}
				steps := 0
				for ; r.setting(k.Knob).More; steps++ {
					r.Change(k.Knob, 1)
				}
				every := 1
				if steps > most {
					every = steps / some
				}
				for i := 0; i <= steps; i++ {
					if i%every == 0 || i == steps {
						r.shows(v.String())
					}
					r.Change(k.Knob, -1)
				}
			}
		}
	})
}

func (r rig) setting(k application.Knob) application.Setting {
	for _, v := range r.TheLaboratory().Settings {
		if v.Knob == k {
			return v
		}
	}
	r.Fatalf("no knob %d on the page", k)
	return application.Setting{}
}

// FR-072, FR-075, FR-079: the limits of all the settings of an experiment together, with every glass
// for the prism.
func TestTheLimitsOfTheExperimentsFit(t *testing.T) {
	parted(t, labParts, func(r rig, part int) {
		n := 0
		each := func(view application.LaboratoryView, set func(at *application.LaboratoryAt)) {
			if n++; n%labParts == part {
				r.SeeExperiment(view)
				r.Set(set)
				r.shows(view.String())
			}
		}
		ends := func(d laboratory.Dial) []int { return []int{d.Least, d.First, d.Most} }
		for _, kelvin := range ends(laboratory.TemperatureKelvin) {
			for _, line := range ends(laboratory.LineNanometres) {
				each(application.GlowingBody, func(at *application.LaboratoryAt) { at.Body = laboratory.BodySet{Temperature: kelvin, Line: line} })
			}
		}
		for _, from := range []int{1000, 1010, laboratory.Water, 1500, 2490, 2500} {
			for _, beyond := range []int{1000, 1010, laboratory.Water, 1500, 2490, 2500} {
				for _, angle := range []int{0, 1, 7, 23, 24, 45, 60, 75, 82, 89} {
					each(application.Refraction, func(at *application.LaboratoryAt) {
						at.Border.From, at.Border.Beyond, at.Border.Angle = from, beyond, angle
					})
				}
			}
		}
		for i, g := range r.Glasses {
			if g.Shows() {
				for _, line := range ends(laboratory.PrismNanometres) {
					each(application.ThePrism, func(at *application.LaboratoryAt) { at.Border.Glass, at.Border.Line = i, line })
				}
			}
		}
		for _, cd := range ends(laboratory.IntensityCandela) {
			for _, far := range ends(laboratory.DistanceHalves) {
				for _, tilt := range []int{0, 5, 45, 85, 90} {
					each(application.OnASurface, func(at *application.LaboratoryAt) {
						at.Surface = laboratory.SurfaceSet{Intensity: cd, Distance: far, Tilt: tilt}
					})
				}
			}
		}
		of := laboratory.FirstSize
		for _, of.Across = range ends(laboratory.AcrossPixels) {
			for _, of.Down = range ends(laboratory.DownPixels) {
				for _, of.Diagonal = range ends(laboratory.DiagonalTenths) {
					for _, of.Away = range ends(laboratory.AwayMillimetres) {
						each(application.DisplaySize, func(at *application.LaboratoryAt) { at.Size = of })
					}
				}
			}
		}
		for _, of.Opening = range ends(laboratory.OpeningMillimetres) {
			for _, of.Wavelength = range ends(laboratory.LensNanometres) {
				each(application.DisplaySize, func(at *application.LaboratoryAt) { at.Size = of })
			}
		}
		for _, length := range ends(laboratory.LengthMillimetres) {
			for _, group := range ends(laboratory.GroupTenths) {
				each(application.Modes, func(at *application.LaboratoryAt) {
					at.Modes = laboratory.ResonatorSet{Length: length, Group: group}
				})
			}
		}
		if n == 0 {
			t.Error(fmt.Sprint("nothing is drawn in part ", part))
		}
	})
}
