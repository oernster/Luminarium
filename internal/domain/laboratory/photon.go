// Package laboratory is the sums of the experiments: photons, a glowing body, a border and a prism,
// light in three channels, an ideal matrix with what is counted of a real one, light on a surface,
// the size of a display, slits, polarisers, a fibre, a band gap and a resonator. Every quantity is held in the unit its type names (C-10).
package laboratory

// The units.
type (
	Metres        float64
	Hertz         float64
	Joules        float64
	ElectronVolts float64
	Kelvin        float64
	Degrees       float64
	ArcSeconds    float64
	Candela       float64
	Lux           float64
	Inches        float64
	Microseconds  float64
	Seconds       float64
	// WattsPerSquare is of a square metre.
	WattsPerSquare float64
	// Radiance is in watts of a square metre into a steradian for each metre of wavelength.
	Radiance float64
)

// How many of a smaller unit make one of a larger.
const (
	Nanometre  Metres = 1e-9
	Micrometre Metres = 1e-6
	Millimetre Metres = 1e-3
)

// The constants that are exact by the definition of the units: CODATA 2022.
const (
	lightSpeed = 299792458       // in metres a second
	planck     = 6.62607015e-34  // in joule seconds
	charge     = 1.602176634e-19 // in coulombs
	boltzmann  = 1.380649e-23    // in joules for each kelvin
)

// Photon is one of a wavelength in empty space (FR-073).
type Photon struct{ Wavelength Metres }

// Frequency is c / λ.
func (p Photon) Frequency() Hertz { return Hertz(lightSpeed / float64(p.Wavelength)) }

// Energy is h c / λ; InElectronVolts the same by the charge of one electron.
func (p Photon) Energy() Joules { return Joules(planck * lightSpeed / float64(p.Wavelength)) }

func (p Photon) InElectronVolts() ElectronVolts { return ElectronVolts(float64(p.Energy()) / charge) }

// OfFrequency is the wavelength in empty space that goes with a frequency.
func OfFrequency(f Hertz) Metres { return Metres(lightSpeed / float64(f)) }
