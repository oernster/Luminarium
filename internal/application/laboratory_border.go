package application

import (
	"fmt"
	"math"
	"strings"

	"luminarium/internal/domain/laboratory"
)

// BorderDrawing is light at a border at its true angles (FR-076). Goes is false where all of it is
// sent back; Edge is the critical angle, past which that is so, where HasEdge (FR-077).
type BorderDrawing struct {
	laboratory.Border
	Bent, Edge            laboratory.Degrees
	Goes, HasEdge         bool
	Above, Below          string // the materials
	Comes, On, Critical   string // the angles
	Nothing, Whole, Notes string // that no ray goes on, what that is called and what the chart shows
}

const straight = 90 // degrees: along the border

// bending is the angle of the light that goes on against that of the light that comes, up to the
// last that does. It is drawn closer where it is steepest, at its end.
func bending(from, beyond float64, last laboratory.Degrees) (out [][2]float64) {
	const many = 200
	for i := range many + 1 {
		comes := last * laboratory.Degrees(math.Sin(math.Pi/2*float64(i)/many))
		if bent, ok := (laboratory.Border{From: from, Beyond: beyond, Angle: comes}).Bent(); ok {
			out = append(out, [2]float64{float64(comes), float64(bent)})
		}
	}
	return out
}

// degrees is a scale from upright to flat.
func degrees() Scale {
	s := Scale{Most: straight}
	for _, v := range []float64{0, 30, 60, straight} {
		s.Marks = append(s.Marks, Mark{v, five(v) + "°"})
	}
	return s
}

func (d *Desk) borderPage(of *LaboratoryPage) {
	b := laboratory.Border{From: d.in(KnobAbove), Beyond: d.in(KnobBelow), Angle: laboratory.Degrees(d.in(KnobComes))}
	at := BorderDrawing{Border: b, Above: d.read(KnobAbove), Below: d.read(KnobBelow), Comes: d.read(KnobComes), Nothing: "no ray goes on", Whole: "total reflection"}
	at.Bent, at.Goes = b.Bent()
	at.Edge, at.HasEdge = b.Critical()
	last := laboratory.Degrees(straight)
	if at.HasEdge {
		last, at.Critical = at.Edge, angled(at.Edge)
	}
	of.Chart = Chart{Title: "Angle of C, against angle of A", X: degrees(), Y: degrees(), Curves: []Curve{
		{Points: bending(b.From, b.Beyond, last)}, {Points: [][2]float64{{0, 0}, {float64(last), float64(last)}}, Stroke: Faint},
	}}
	of.add("B, sent back", "", at.Comes)
	const alike = " The angles are drawn true. They are measured from the normal, which stands upright on the border."
	if at.Goes {
		at.On, at.Notes = angled(at.Bent), "Dashed: if light went straight on."+alike
		of.Chart.Points = []Point{{At: [2]float64{float64(b.Angle), float64(at.Bent)}, Says: at.On, Own: true}}
		of.add("C, goes on", "", at.On)
		of.add(turning(b.Angle, at.Bent))
		switch {
		case at.HasEdge:
			of.add("Critical angle", "", at.Critical)
		case b.From == b.Beyond:
			of.add("Critical angle", "both are alike", "none")
		default:
			of.add("Critical angle", "the index below is higher", "none")
		}
	} else {
		at.Notes = "Up to " + at.Critical + " a ray goes on; beyond it none does." + alike
		of.Chart.Points = []Point{{At: [2]float64{float64(b.Angle), 0}, Own: true}}
		of.add("C, goes on", "", "none")
		of.add("Critical angle", "", at.Critical)
	}
	of.Border = at
	of.Told = Explained{
		Formulas: []string{"n₁ sin θ₁ = n₂ sin θ₂", "θc = arcsin(n₂ / n₁)"},
		Letters:  "n₁ and n₂ index above and below, θ₁ and θ₂ angles of A and C to the normal, θc critical angle. It exists only when n₁ is higher.",
		Granted:  "A flat, smooth border and clear materials alike in all directions.",
		Leaves:   "How much light is sent back and how much goes on: the rays are drawn alike. Losses in the material.",
		Panel:    panel,
	}
}

// turning says how far light turns and which way.
func turning(comes, goes laboratory.Degrees) (label, note, value string) {
	label, note = "It turns", "towards the normal"
	switch by := float64(comes - goes); {
	case near(by, 0):
		return label, "it goes straight on", angled(0)
	case by < 0:
		note = "away from the normal"
	}
	return label, note, angled(laboratory.Degrees(math.Abs(float64(comes - goes))))
}

// PrismRay is a wavelength on its way through a prism.
type PrismRay struct {
	laboratory.Path
	Colour, Says string
}

// PrismSpread is how far a glass spreads the light, from the red of its fan to the violet.
type PrismSpread struct {
	Name, Kind, Says string
	Degrees          laboratory.Degrees
	On               bool
}

// PrismGlass is one to choose by its place in the list.
type PrismGlass struct {
	Name string
	At   int
	On   bool
}

// PrismDrawing is a prism of a named glass at its true angles with the fan of its colours larger
// beside it (FR-078). The rays go from red to violet; Own is the reader's.
type PrismDrawing struct {
	Glasses             []PrismGlass
	Name                string
	Comes               laboratory.Degrees
	Enters, Apex        string
	Rays                []PrismRay
	Own                 PrismRay
	Larger              int
	Leaves, Fan, Dashed string
	Spread              []PrismSpread
	SpreadName          string
}

// fanWide is how far the fan is drawn from red to violet at most, in degrees: a glass that spreads
// light further has a fan that is less enlarged.
const fanWide = 25

// through is the path of a wavelength in nanometres through a prism of g. Those of a fan all leave
// it, which packed holds them to.
func through(g laboratory.Glass, nm int) laboratory.Path {
	at, _ := g.Through(laboratory.Metres(nm)*laboratory.Nanometre, g.Enters)
	return at
}

func (d *Desk) prismPage(of *LaboratoryPage) {
	chosen := d.page.Laboratory.Border
	g := d.Glasses[chosen.Glass]
	at := PrismDrawing{Name: g.Name, Comes: g.Enters, Enters: "i " + angled(g.Enters), Apex: angled(laboratory.Apex)}
	for _, nm := range g.Colours {
		hue := d.Spectrum.Hue(laboratory.Metres(nm) * laboratory.Nanometre)
		at.Rays = append(at.Rays, PrismRay{through(g, nm), hue.Colour, fmt.Sprintf("%d %s", nm, hue.Name)})
	}
	at.Own = PrismRay{Path: through(g, chosen.Line), Says: d.read(KnobPrism)}
	red, violet := at.Rays[0], at.Rays[len(at.Rays)-1]
	at.Leaves = fmt.Sprintf("e is %s for red and %s for violet", angled(red.Leaves), angled(violet.Leaves))
	at.Larger = int(fanWide / (violet.Leaves - red.Leaves))
	at.Fan = fmt.Sprintf("The fan, %d times as wide", at.Larger)
	at.Dashed = "in nm; dashed: " + at.Own.Says + ", set below"
	at.SpreadName = fmt.Sprintf("Spread, %d to %d nm", g.Colours[0], g.Colours[len(g.Colours)-1])
	for _, i := range d.prisms() {
		other := d.Glasses[i]
		by := through(other, other.Colours[len(other.Colours)-1]).Turned - through(other, other.Colours[0]).Turned
		kind, _, _ := strings.Cut(other.Kind, ",") // what it holds is with its source
		at.Glasses = append(at.Glasses, PrismGlass{other.Name, i, i == chosen.Glass})
		at.Spread = append(at.Spread, PrismSpread{other.Name, kind, angled(by), by, i == chosen.Glass})
	}
	of.Prism = at
	of.add("Index at "+at.Own.Says, "", five(at.Own.Index))
	of.add("It leaves at", "from the normal", angled(at.Own.Leaves))
	of.add("It is turned by", "", angled(at.Own.Turned))
	of.Told = Explained{
		Formulas: []string{"sin i = n sin r", "r + s = A", "sin e = n sin s", "D = i + e − A"},
		Letters:  "i and r angles at the first border, s and e at the second, all from the normals; n index, A " + at.Apex + " between the faces, D the whole turn",
		Granted:  "A clear prism in air. The light comes in at " + angled(g.Enters) + ", where yellow is turned least.",
		Leaves:   "The light that every border sends back.",
		Panel:    panel,
	}
}
