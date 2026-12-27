package laboratory

import "math"

const half = 180 // degrees in half a turn

func (d Degrees) radians() float64      { return float64(d) * math.Pi / half }
func inDegrees(radians float64) Degrees { return Degrees(radians * half / math.Pi) }

// Border is a flat one between two clear materials, each by its refractive index. Angle is that of
// the light that comes in, from the normal (FR-076). The light sent back has the same.
type Border struct {
	From, Beyond float64
	Angle        Degrees
}

// Bent is the angle of the light that goes on, from the normal: n₁ sin θ₁ = n₂ sin θ₂. It is false
// where all the light is sent back (FR-077).
func (b Border) Bent() (Degrees, bool) {
	// At the critical angle itself the sine can come out a hair above 1; that is still light that
	// goes along the border.
	const hair = 1e-12
	s := b.From * math.Sin(b.Angle.radians()) / b.Beyond
	if s > 1+hair {
		return 0, false
	}
	return inDegrees(math.Asin(math.Min(s, 1))), true
}

// Critical is the angle past which no light goes on: arcsin(n₂ / n₁). It is false where the light
// comes from the lower index, which has none.
func (b Border) Critical() (Degrees, bool) {
	if b.From <= b.Beyond {
		return 0, false
	}
	return inDegrees(math.Asin(b.Beyond / b.From)), true
}

// Glass is one by the formula its index was measured with: n² = 1 + Σ B L² / (L² - C), L being the
// wavelength in micrometres. Least and Most are the ends of the range it was measured over, in the
// same unit. Colours are the wavelengths its prism shows, in nanometres, from red to violet; Enters
// is the angle at which light enters the prism of the drawings.
type Glass struct {
	Name, Kind  string
	B, C        [3]float64
	Least, Most float64
	Enters      Degrees
	Colours     []int
	Source      string
	Address     string
}

// Index is that of the glass at a wavelength; false outside the range it was measured over
// (FR-079).
func (g Glass) Index(at Metres) (float64, bool) {
	// The ends belong to the range, however the machine holds a wavelength.
	const hair = 1e-9
	l := float64(at / Micrometre)
	if l < g.Least-hair || l > g.Most+hair {
		return 0, false
	}
	n := 1.0
	for i, b := range g.B {
		n += b * l * l / (l*l - g.C[i])
	}
	return math.Sqrt(n), true
}

// Shows says that a prism of the glass is drawn: it has the colours of a fan.
func (g Glass) Shows() bool { return len(g.Colours) > 0 }

// Offers is a dial of wavelengths with none outside the range the glass was measured over
// (FR-079).
func (g Glass) Offers(d Dial) Dial {
	const hair = 1e-6 // of a step
	each := d.Per * float64(Micrometre)
	d.Least = max(d.Least, int(math.Ceil(g.Least*each-hair)))
	d.Most = min(d.Most, int(math.Floor(g.Most*each+hair)))
	return d
}

// Apex is the angle at the top of the prism, whose other two are the same.
const Apex Degrees = 60

// Path is that of one wavelength through the prism in air: every angle is from the normal of its
// side. Turned is how far the light is turned in all.
type Path struct {
	Index                   float64
	Inside, Reaches, Leaves Degrees
	Turned                  Degrees
}

// Through is the path of a wavelength that comes to the first side at an angle; false where the
// glass was not measured or no light leaves by the other side (FR-078, FR-079).
func (g Glass) Through(at Metres, comes Degrees) (Path, bool) {
	n, ok := g.Index(at)
	if !ok {
		return Path{}, false
	}
	inside, _ := Border{From: 1, Beyond: n, Angle: comes}.Bent()
	reaches := Apex - inside
	leaves, ok := Border{From: n, Beyond: 1, Angle: reaches}.Bent()
	if !ok {
		return Path{}, false
	}
	return Path{Index: n, Inside: inside, Reaches: reaches, Leaves: leaves, Turned: comes + leaves - Apex}, true
}
