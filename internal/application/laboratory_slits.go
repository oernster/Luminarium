package application

import (
	"math"

	"luminarium/internal/domain/laboratory"
)

// SlitsDrawing is light at a wall with one slit or two and what lands on the screen (FR-092).
type SlitsDrawing struct {
	Two                    bool
	Shades                 []float64 // the light along the screen from one end of the chart to the other
	Comes, Wall, Far, Told string
	Dark                   string   // where the first dark place is
	Notes                  []string // what the chart's dashed curve and its red place are
}

// PolarisersDrawing is polarised light at one polariser and light of no direction at two (FR-093).
type PolarisersDrawing struct {
	Turn          laboratory.Degrees
	Turned        string
	One, Both     Passing
	Upright, Note string
	// How much light arrives and what the first of two polarisers leaves of it.
	Arrives, Halved string
}

// Passing is a row of that drawing: its name and how much light there is on its way, from 1.
type Passing struct {
	Name  string
	Halve bool // the first polariser of two halves it
	Share float64
	Says  string
}

// The ends a chart of the slits may have, in degrees to each side of straight ahead.
var slitReaches = []float64{0.1, 0.2, 0.5, 1, 2, 5}

// slitReach is how far a chart goes: past the first dark place of one slit where that leaves the lines
// of two far enough apart to be told.
func slitReach(s laboratory.Slits) float64 {
	const past, lines = 2, 25
	reach := slitReaches[0]
	for _, r := range slitReaches[1:] {
		if reach >= past*float64(s.SlitDark()) || s.Apart > 0 && r > lines*float64(s.Between()) {
			break
		}
		reach = r
	}
	return reach
}

// shadesOf are the light at so many places from one end of a chart to the other, each in the middle of its
// part.
func shadesOf(s laboratory.Slits, reach float64, many int) (out []float64) {
	for i := range many {
		out = append(out, s.Share(laboratory.Degrees(reach*((2*float64(i)+1)/float64(many)-1))))
	}
	return out
}

// behindSlits is the curve of the light against the angle.
func behindSlits(s laboratory.Slits, reach float64) (out [][2]float64) {
	const each = 800 // points to each side: a line of two slits has enough of them
	for i := -each; i <= each; i++ {
		at := reach * float64(i) / each
		out = append(out, [2]float64{at, s.Share(laboratory.Degrees(at))})
	}
	return out
}

// wholeShare is a scale from no light to all of it.
func wholeShare() Scale {
	return Scale{Most: 1, Marks: []Mark{{0, "0"}, {1. / 2, "0.5"}, {1, "1"}}}
}

func (d *Desk) slitsPage(of *LaboratoryPage, two bool) {
	const shades = 500
	s := laboratory.Slits{Width: laboratory.Metres(d.in(KnobSlit)), Wavelength: laboratory.Metres(d.in(KnobSlitLight))}
	one := s
	if two {
		s.Apart = laboratory.Metres(d.in(KnobApart))
	}
	reach, dark := slitReach(s), s.Dark()
	of.Slits = SlitsDrawing{Two: two, Shades: shadesOf(s, reach, shades), Comes: "light in step", Wall: "one slit", Far: "far screen", Told: "On the screen: shades drawn stronger than they are", Dark: angled(dark)}
	x := Scale{Least: -reach, Most: reach}
	for _, part := range []float64{-1, -1. / 2, 0, 1. / 2, 1} {
		x.Marks = append(x.Marks, Mark{part * reach, five(part*reach) + "°"})
	}
	of.Chart = Chart{Across: "angle from straight on", X: x, Y: wholeShare()}
	if float64(dark) <= reach {
		of.Chart.Points = []Point{{At: [2]float64{float64(dark), 0}, Own: true}}
	}
	of.add("Straight ahead", "", five(s.Share(0)))
	of.add("First dark place", "", angled(dark))
	of.Told = Explained{Panel: panel, Leaves: "Light close behind the slit, slits hardly wider than the wavelength, how much light there is in all."}
	if two {
		of.Slits.Wall = "two slits"
		of.Slits.Notes = []string{"Dashed: one slit alone.", "Red: first dark place, " + angled(dark)}
		of.Chart.Curves = []Curve{{Points: behindSlits(one, reach), Stroke: Faint}, {Points: behindSlits(s, reach)}}
		of.add("Bright lines apart", "", angled(s.Between()))
		of.add("One slit goes dark", "", angled(s.SlitDark()))
		of.Told.Formulas = []string{"I = I₀ (sin β / β)² cos² δ", "β = π a sin θ / λ", "δ = π d sin θ / λ"}
		of.Told.Letters = "I light at angle θ, I₀ light straight ahead, a slit width, d between the middles, λ wavelength."
		of.Told.Granted = "Two equal slits, one wavelength, light in step across both and a screen far away."
		return
	}
	of.Chart.Curves = []Curve{{Points: behindSlits(s, reach)}}
	if len(of.Chart.Points) > 0 {
		of.Chart.Points[0].Says = angled(dark)
	}
	beside, share := s.Beside()
	of.add("First line beside", "at "+angled(beside), five(share))
	of.add("Far enough", "much beyond a² / λ", length(s.Far()))
	of.Told.Formulas = []string{"I = I₀ (sin β / β)²", "β = π a sin θ / λ"}
	of.Told.Letters = "I light at angle θ, I₀ light straight ahead, a slit width, λ wavelength."
	of.Told.Granted = "One wavelength, light in step across the slit and a screen far away."
}

// orNone is a share of the light; the word where there is none.
func orNone(share float64) string {
	if share == 0 {
		return "none"
	}
	return amount(share)
}

func (d *Desk) polarisersPage(of *LaboratoryPage) {
	const crossed = 90
	turn := laboratory.Degrees(d.in(KnobTurn))
	one, both := laboratory.Passes(turn), laboratory.PassesBoth(turn)
	of.Polarisers = PolarisersDrawing{
		Turn: turn, Turned: "turned " + d.read(KnobTurn), Upright: "upright", Arrives: amount(1), Halved: amount(1. / 2), Note: "Red dot: polarised light. White dot, dashed: unpolarised light through both.",
		One: Passing{Name: "Polarised light, one polariser", Share: one, Says: orNone(one)}, Both: Passing{Name: "Unpolarised light, two polarisers", Halve: true, Share: both, Says: orNone(both)},
	}
	of.add("Polarised light", "the share that passes", orNone(one))
	of.add("Unpolarised light", "after both", orNone(both))
	of.add("At "+whole(crossed)+"°", "crossed", orNone(laboratory.Passes(crossed)))
	x := Scale{Most: 2 * crossed}
	for v := 0; v <= 2*crossed; v += crossed / 2 {
		x.Marks = append(x.Marks, Mark{float64(v), whole(v) + "°"})
	}
	curve := func(share func(laboratory.Degrees) float64) (out [][2]float64) {
		for v := range int(x.Most) + 1 {
			out = append(out, [2]float64{float64(v), share(laboratory.Degrees(v))})
		}
		return out
	}
	of.Chart = Chart{
		Title: "The share that passes, against the angle", X: x, Y: wholeShare(),
		Curves: []Curve{{Points: curve(laboratory.Passes)}, {Points: curve(laboratory.PassesBoth), Stroke: Dashed}},
		Points: []Point{{At: [2]float64{float64(turn), one}, Own: true}, {At: [2]float64{float64(turn), both}}},
	}
	of.Told = Explained{
		Formulas: []string{"I = I₀ cos² θ"},
		Letters:  "I light that passes, I₀ polarised light that arrives, θ angle between its vibration and the lines.",
		Granted:  "Ideal polarisers: no loss along the lines, nothing across them. The first one passes half of unpolarised light, however it is turned.",
		Leaves:   "Real sheets lose some light and leak a little.",
		Panel:    panel,
	}
}

// FibreRay is light that comes to the end of a fibre at an angle to its middle line, that goes on Inside
// it; where the wall does not keep it, it goes Beyond it. Both are measured from the middle line.
type FibreRay struct {
	Comes, Inside, Beyond laboratory.Degrees
	Kept                  bool
	Tag                   string
}

// FibreDrawing is the end of a fibre with its rays at their true angles (FR-094). Where nothing is kept
// in, Not says so and what to do (FR-095).
type FibreDrawing struct {
	Rays                    []FibreRay
	Told                    string
	Outside, Core, Cladding string
	Not                     [2]string
	Hatched                 float64 // the index of the core up to which nothing is kept in
	Note                    string
}

// ray is one that comes to the fibre at an angle.
func ray(f laboratory.Fibre, comes laboratory.Degrees, tag string, kept bool) FibreRay {
	wall, inside := f.Wall(comes)
	of := FibreRay{Comes: comes, Inside: inside, Kept: kept, Tag: tag}
	if goes, ok := wall.Bent(); ok {
		of.Beyond = straight - goes
	}
	return of
}

// lost is the angle of a ray that is drawn as one that the wall does not keep: a wide one where the
// fibre keeps those near its middle line.
func lost(widest laboratory.Degrees, keeps bool) laboratory.Degrees {
	const near, wide, wider = 14, 30, 12 // degrees
	if !keeps {
		return near
	}
	return max(wide, laboratory.Degrees(math.Round(float64(min(widest+wider, (widest+straight)/2)))))
}

func (d *Desk) fibrePage(of *LaboratoryPage) {
	const (
		up, usual = 5, 40.0 // steps of the scale at most; how far it goes where no core keeps light in
		many      = 200
	)
	f := laboratory.Fibre{Core: d.in(KnobCore), Cladding: d.in(KnobCladding), Outside: d.in(KnobOutside)}
	widest, keeps := f.Widest()
	out := lost(widest, keeps)
	at := FibreDrawing{
		Outside: "outside " + d.read(KnobOutside), Core: "core " + d.read(KnobCore), Cladding: "cladding " + d.read(KnobCladding), Hatched: f.Cladding,
		Note: "Hatched: the core is not above the cladding's " + d.read(KnobCladding) + ", so nothing is kept in.",
	}
	least, most := laboratory.CoreThousandths.In(laboratory.CoreThousandths.Least), laboratory.CoreThousandths.In(laboratory.CoreThousandths.Most)
	last, any := laboratory.Fibre{Core: most, Cladding: f.Cladding, Outside: f.Outside}.Widest()
	if !any {
		last = usual
	}
	of.Chart = Chart{Title: "Widest angle, against the index of the core", X: Scale{Least: least, Most: most}, Y: scaled(float64(last), up, "°")}
	for _, v := range []float64{least, (least + most) / 2, most} {
		of.Chart.X.Marks = append(of.Chart.X.Marks, Mark{v, five(v)})
	}
	if any {
		// It is drawn closer where it is steepest, at its start.
		var line [][2]float64
		from := max(least, f.Cladding)
		for i := range many + 1 {
			core := from + (most-from)*math.Pow(float64(i)/many, 2)
			a, _ := laboratory.Fibre{Core: core, Cladding: f.Cladding, Outside: f.Outside}.Widest()
			line = append(line, [2]float64{core, float64(a)})
		}
		of.Chart.Curves = []Curve{{Points: line}}
	}
	const taken, aperture, wall, none = "Widest angle taken in", "Numerical aperture", "Critical angle at the wall", "none"
	if keeps {
		na, _ := f.Aperture()
		side, _ := f.Wall(widest)
		critical, _ := side.Critical()
		at.Rays = []FibreRay{ray(f, widest, "A", true), ray(f, out, "B", false)}
		at.Told = "A comes in at " + angled(widest) + ", the widest that is kept in. B comes in at " + angled(out) + " and leaves through the wall."
		of.Chart.Points = []Point{{At: [2]float64{f.Core, float64(widest)}, Says: angled(widest), Own: true}}
		of.add(taken, "", angled(widest))
		of.add(aperture, "", five(na))
		of.add(wall, "", angled(critical))
	} else {
		at.Rays = []FibreRay{ray(f, out, "B", false)}
		at.Told = "B comes in at " + angled(out) + ". At the wall nothing turns it back, so it goes on into the cladding."
		at.Not = [...]string{"The light is not kept in", "The core's index has to be above the cladding's. Raise the core or lower the cladding."}
		for _, name := range []string{taken, aperture, wall} {
			of.add(name, "", none)
		}
	}
	of.Fibre = at
	of.Told = Explained{
		Formulas: []string{"sin θ = √(n₁² − n₂²) / n₀"},
		Letters:  "θ widest angle to the middle line, n₁ index of the core, n₂ of the cladding, n₀ outside. The root is the numerical aperture.",
		Granted:  "One index all through the core, rays that cross the middle line, a core many wavelengths wide.",
		Leaves:   "Fibres so thin that rays are the wrong picture. Losses and bends.",
		Panel:    panel,
	}
}
