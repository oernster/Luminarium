package laboratory

// The dials of a band gap, which counts in hundredths of an electronvolt: one goes a little way at a
// tap, the other ten times as far.
var (
	GapHundredths = Dial{50, 200, 600, 5, 100}
	GapCoarse     = coarser(GapHundredths, 50)
)

// coarser is a dial of the same quantity that goes further at a tap.
func coarser(d Dial, tap int) Dial {
	d.Tap = tap
	return d
}

// LEDSet is the gap that the reader set.
type LEDSet struct{ Gap int }

// FirstLED is that of the first start.
var FirstLED = LEDSet{GapHundredths.First}

// Holds says that the gap is within its limits.
func (s LEDSet) Holds() bool { return GapHundredths.Has(s.Gap) }

// AcrossGap is the photon that carries off all the energy of a band gap: h c / E (FR-096).
func AcrossGap(gap ElectronVolts) Photon {
	return Photon{Metres(planck * lightSpeed / (float64(gap) * charge))}
}
