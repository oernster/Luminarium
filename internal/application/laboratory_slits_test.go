package application_test

import (
	"math"
	"testing"

	. "luminarium/internal/application"
)

// FR-092: 0.1 mm and 500 nm have the first dark place at 0.28648 degrees; straight ahead is exactly 1.
// Two slits show what one alone would do as well.
func TestTheSlitsPages(t *testing.T) {
	t.Parallel()
	d := onPage(OneSlit, nil)
	d.results(t, "Straight ahead | 1", "First dark place | 0.28648°", "First line beside | at 0.40975° | 0.04719", "Far enough | much beyond a² / λ | 20 mm")
	one := d.TheLaboratory()
	same(t, "one curve", len(one.Chart.Curves), 1)
	same(t, "its red place", one.Chart.Points[0].Says, "0.28648°")
	same(t, "the angles", one.Chart.X.Marks[0].Says+" to "+one.Chart.X.Marks[4].Says, "−1° to 1°")
	same(t, "straight ahead is in the middle", one.Chart.X.Part(0), 0.5)
	same(t, "nothing drawn at the dark place", one.Chart.Points[0].At[1], 0)

	d = onPage(TwoSlits, nil)
	d.results(t, "Straight ahead | 1", "First dark place | 0.057296°", "Bright lines apart | 0.11459°", "One slit goes dark | 0.28648°")
	two := d.TheLaboratory()
	same(t, "one slit alone", two.Chart.Curves[0].Stroke, Faint)
	same(t, "told in words", len(two.Slits.Notes), 2)
	for i, p := range two.Chart.Curves[1].Points {
		if p[1] > two.Chart.Curves[0].Points[i][1]+1e-12 {
			t.Fatalf("two slits give more than one at %g°", p[0])
		}
	}
}

// FR-092: whatever is set, the chart reaches past the first dark place of one slit or leaves the lines of
// two far enough apart to be told; two slits never overlap.
func TestTheChartOfTheSlits(t *testing.T) {
	t.Parallel()
	for want, set := range map[string]func(at *LaboratoryAt){
		"0.1°": func(at *LaboratoryAt) { at.Slits.Width, at.Slits.Apart, at.Slits.Wavelength = 50, 50, 400 },
		"5°":   func(at *LaboratoryAt) { at.Slits.Width, at.Slits.Apart, at.Slits.Wavelength = 2, 10, 700 },
	} {
		same(t, "one slit reaches", onPage(OneSlit, set).TheLaboratory().Chart.X.Marks[4].Says, want)
	}
	fine := onPage(TwoSlits, func(at *LaboratoryAt) { at.Slits.Width, at.Slits.Apart = 2, 100 }).TheLaboratory()
	same(t, "many fine lines", fine.Chart.X.Marks[4].Says, "0.5°")
	for _, s := range fine.Slits.Shades {
		if s < 0 || s > 1 || math.IsNaN(s) {
			t.Fatalf("a shade of %g", s)
		}
	}
	d := onPage(TwoSlits, func(at *LaboratoryAt) { at.Slits.Width, at.Slits.Apart = 25, 25 })
	d.Change(KnobSlit, 1)
	same(t, "a wider slit moves the other away", d.knob(t, KnobApart).Value, "0.30 mm")
	same(t, "no nearer", d.knob(t, KnobApart).Less, false)
}

// FR-093: 60 degrees passes a quarter of polarised light and an eighth of the other; 90 passes none.
func TestThePolarisersPage(t *testing.T) {
	t.Parallel()
	d := onPage(Polarisers, nil)
	d.results(t, "Polarised light | the share that passes | 0.25", "Unpolarised light | after both | 0.125", "At 90° | crossed | none")
	of := d.TheLaboratory().Polarisers
	same(t, "both rows", of.One.Says+" and "+of.Both.Says, "0.25 and 0.125")
	d.Set(func(at *LaboratoryAt) { at.Turned.Turn = 90 })
	same(t, "crossed", d.said()[0], "Polarised light | the share that passes | none")
	d.Set(func(at *LaboratoryAt) { at.Turned.Turn = 0 })
	same(t, "along the lines", d.said()[0], "Polarised light | the share that passes | 1")
}

// FR-094: 1.48 in 1.46 in air takes light in up to 14.033 degrees; the ray drawn there is kept and the
// wider one is not, whatever is set.
func TestTheFibrePage(t *testing.T) {
	t.Parallel()
	d := onPage(Fibre, nil)
	d.results(t, "Widest angle taken in | 14.033°", "Numerical aperture | 0.24249", "Critical angle at the wall | 80.57°")
	of := d.TheLaboratory()
	same(t, "what is told", of.Fibre.Told, "A comes in at 14.033°, the widest that is kept in. B comes in at 30° and leaves through the wall.")
	for core := 1440; core <= 1600; core += 40 {
		for cladding := 1400; cladding < core; cladding += 20 {
			for _, outside := range []int{1000, 1400} {
				now := onPage(Fibre, func(at *LaboratoryAt) { at.Fibre.Core, at.Fibre.Cladding, at.Fibre.Outside = core, cladding, outside }).TheLaboratory()
				a, b := now.Fibre.Rays[0], now.Fibre.Rays[1]
				if !a.Kept || b.Kept || b.Comes <= a.Comes || b.Beyond <= 0 || now.Fibre.Not[0] != "" {
					t.Fatalf("%d in %d in %d: %+v and %+v", core, cladding, outside, a, b)
				}
				for _, p := range now.Chart.Curves[0].Points {
					if p[1] > now.Chart.Y.Most || p[0] < now.Chart.X.Least {
						t.Fatalf("%v is off the chart", p)
					}
				}
			}
		}
	}
}

// FR-095: equal indices show the words; so does a core below the cladding.
func TestNoFibre(t *testing.T) {
	t.Parallel()
	for _, core := range []int{1600, 1500} {
		d := onPage(Fibre, func(at *LaboratoryAt) { at.Fibre.Core, at.Fibre.Cladding = core, 1600 })
		d.results(t, "Widest angle taken in | none", "Numerical aperture | none", "Critical angle at the wall | none")
		of := d.TheLaboratory()
		same(t, "the words", of.Fibre.Not[0], "The light is not kept in")
		same(t, "one ray", len(of.Fibre.Rays) == 1 && !of.Fibre.Rays[0].Kept && of.Fibre.Rays[0].Beyond > 0, true)
		same(t, "no curve", len(of.Chart.Curves)+len(of.Chart.Points), 0)
	}
}
