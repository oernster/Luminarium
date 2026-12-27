// Package spectrum is the bands of light, seen and unseen: one axis for all of them, what each is
// and where the sources set its borders.
package spectrum

import (
	"math"

	"luminarium/internal/domain/laboratory"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// The ends of the axis. There is light beyond both: they are the drawing's, not the spectrum's
// (FR-030).
const (
	Shortest laboratory.Metres = 1e-12
	Longest  laboratory.Metres = 1e3
)

// Axis is a part of the spectrum whose places stand by the power of ten of the wavelength.
type Axis struct{ From, To laboratory.Metres }

// Whole is all that is drawn; Seen the part that an eye sees.
var (
	Whole = Axis{Shortest, Longest}
	Seen  = Axis{laboratory.ShortestSeen, laboratory.LongestSeen}
)

// Share is where along an axis a wavelength stands, 0 at its start and 1 at its end; one off the
// axis lies outside that.
func (a Axis) Share(at laboratory.Metres) float64 {
	return math.Log10(float64(at/a.From)) / math.Log10(float64(a.To/a.From))
}

// At is the wavelength a share of the way along; Holds says that one lies on the axis.
func (a Axis) At(share float64) laboratory.Metres {
	return a.From * laboratory.Metres(math.Pow(float64(a.To/a.From), share))
}

func (a Axis) Holds(at laboratory.Metres) bool { return at >= a.From && at <= a.To }

// Marked is what the axis is marked in.
type Marked int

// What it may be marked in (FR-031).
const (
	Wavelength Marked = iota
	Frequency
	Energy
	Marks // how many there are
)

// String is its name.
func (m Marked) String() string {
	return [Marks]string{"Wavelength", "Frequency", "Photon energy"}[m]
}

// Event is one of a band's first ones, as when somebody made it on purpose.
type Event struct {
	What, Year, Who string
	Words           cited.Words
}

// Band is one of them. Range is its borders as its own source prints them; the texts after it are
// what it is, what makes it, what detects it, what it is used for, how much of it the air lets
// through, what harm it may do and how it was found. People and Moments are the IDs of those that a
// reader is led to (FR-032).
type Band struct {
	ID, Name, Range                            string
	Is, Made, Detected, Used, Air, Harm, Found []cited.Words
	Firsts                                     []Event
	Article                                    string
	People, Moments                            []string
	Axis                                       Axis // where the app draws it, by the borders of the first source
}

// Border is what one source calls a band. An end that the source leaves open is 0.
type Border struct {
	Band, Given string
	Axis        Axis
}

// Borders are those of one source.
type Borders struct {
	ID, Name, Address string
	Of                []Border
}

// Hue is a part of what is seen under the name that people use for its colour; it holds its lower
// end and not its upper. Colour is the pure one of the panel, in six hexadecimal digits.
type Hue struct {
	Name, Colour string
	From, To     int // in nanometres
}

// List is the bands from the longest waves to the shortest, the borders by their source and the
// names of the colours from violet to red.
type List struct {
	*keyed.List[Band]
	Borders []Borders
	Hues    []Hue
}

// New is a list of these.
func New(bands []Band, borders []Borders, hues []Hue) *List {
	return &List{keyed.New(bands, func(b *Band) string { return b.ID }), borders, hues}
}

// Called is what one source calls a band.
type Called struct {
	By *Borders
	Border
}

// Of is what every source calls a band, in the order of the sources; one that does not name it is
// left out (FR-033).
func (l *List) Of(band string) (out []Called) {
	for i := range l.Borders {
		for _, b := range l.Borders[i].Of {
			if b.Band == band {
				out = append(out, Called{&l.Borders[i], b})
			}
		}
	}
	return out
}

// Hue is the name of the colour of a wavelength; nil where nobody sees it (FR-034).
func (l *List) Hue(at laboratory.Metres) *Hue {
	const hair = 1e-6 // of a nanometre: a wavelength in metres is not always held to the digit
	nm := float64(at / laboratory.Nanometre)
	for i, h := range l.Hues {
		last := i == len(l.Hues)-1
		if nm >= float64(h.From)-hair && (nm < float64(h.To)-hair || last && nm <= float64(h.To)+hair) {
			return &l.Hues[i]
		}
	}
	return nil
}
