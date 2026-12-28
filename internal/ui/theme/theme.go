// Package theme is where the app's colours live: the shared module's pure hues and greys, since a
// muted shade reads as grey on the panel (NFR-COLOUR-001). Each thing coloured is named beside its
// colour. None is told by its colour alone (NFR-COLOUR-004).
package theme

import (
	"image/color"
	"math"

	shared "remarkablepro-common/ui/theme"
)

// The page's ground and its ink.
var (
	White = shared.White
	Black = shared.Black
	Grey  = shared.Grey
)

// Dated is a moment on the line of time.
var Dated = shared.Red

// Listed is what a page lists or tells of among others: it has a number or a thick edge too.
var Listed = shared.Yellow

// Glass is what light goes on into; the three rays at its border are the one that comes, the one
// sent back and the one that goes on.
var (
	Glass  = shared.Cyan
	Comes  = shared.Yellow
	Back   = shared.Orange
	GoesOn = shared.Red
)

// Photon is light on its way as the drawing of a principle has it; Atom is what sends it out.
var (
	Photon = shared.Red
	Atom   = shared.Orange
)

// Violet to Red are light of those hues in the small drawings, from the shortest waves to the longest.
var (
	Violet    = shared.Purple
	Blue      = shared.Blue
	BlueGreen = shared.Cyan
	Green     = shared.Green
	Yellow    = shared.Yellow
	Orange    = shared.Orange
	Red       = shared.Red
)

// LightHues are those hues in their order.
var LightHues = []color.RGBA{Violet, Blue, BlueGreen, Green, Yellow, Orange, Red}

// FalseColours stand for ranges of a reading, the lowest first.
var FalseColours = []color.RGBA{Violet, Blue, Green, Yellow, Red}

// Extent is how far a source has a band reach; Rule a thin line between things.
var (
	Extent = shared.Orange
	Rule   = shared.Line
)

// In the laboratory, where Rule is a line of a scale or what is not lit: Own is the reader's own place on a
// chart, Read what is read off it, Wave light on a card, Pixel one of a display and Lamp what
// shines. Lamps are those of a small board.
var (
	Own   = shared.Red
	Read  = shared.Yellow
	Wave  = shared.Blue
	Pixel = shared.Red
	Lamp  = shared.Yellow
	Lamps = []color.RGBA{shared.Red, shared.Green, shared.Cyan}
)

// Conduction and Valence are the bands of a semiconductor; Standing the waves in a resonator, each
// named beside it; Apart the two modes that a distance is shown between and Others the rest.
var (
	Conduction = shared.Cyan
	Valence    = shared.Line
	Standing   = []color.RGBA{shared.Red, shared.Yellow, shared.Blue}
	Apart      = shared.Red
	Others     = shared.Blue
)

// Shade is a grey for a share of the light: nought is black and one is white.
func Shade(share float64) color.RGBA {
	const brightest = 255
	v := uint8(math.Round(brightest * share))
	return color.RGBA{v, v, v, brightest}
}

// Named is the colour that a drawing or the spectrum gives by its six digits in the data; On is
// black or white, whichever reads best on a colour.
var (
	Named = shared.Named
	On    = shared.On
)
