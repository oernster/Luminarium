package laboratory

// The dials of a resonator: its length a millimetre at a tap or a hundred; its group index.
var (
	LengthMillimetres = Dial{1, 300, 1000, 1, 1e3}
	LengthCoarse      = coarser(LengthMillimetres, 100)
	GroupTenths       = Dial{10, 10, 40, 1, 10}
)

// ResonatorSet is what the reader set.
type ResonatorSet struct{ Length, Group int }

// FirstResonator is that of the first start.
var FirstResonator = ResonatorSet{LengthMillimetres.First, GroupTenths.First}

// Holds says that every setting is within its limits.
func (s ResonatorSet) Holds() bool {
	return LengthMillimetres.Has(s.Length) && GroupTenths.Has(s.Group)
}

// Resonator is two flat ideal ends with one material between them, of which Group is the group
// index (FR-097).
type Resonator struct {
	Length Metres
	Group  float64
}

// path is the way there and back as light in empty space would go it in the same time.
func (r Resonator) path() float64 { return 2 * r.Group * float64(r.Length) }

// Spacing is how far one mode lies from the next: c / (2 n L).
func (r Resonator) Spacing() Hertz { return Hertz(lightSpeed / r.path()) }

// ThereAndBack is how long light takes from one end to the other and back.
func (r Resonator) ThereAndBack() Seconds { return Seconds(r.path() / lightSpeed) }

// Spacings is how many times the spacing goes into the frequency of a wave.
func (r Resonator) Spacings(p Photon) float64 { return float64(p.Frequency() / r.Spacing()) }
