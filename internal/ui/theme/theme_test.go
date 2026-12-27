package theme

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
)

// NFR-COLOUR-001: a share of the light is a grey, from black to white.
func TestShade(t *testing.T) {
	t.Parallel()
	const half = 128
	for share, want := range map[float64]color.RGBA{0: Black, .5: {half, half, half, 255}, 1: White} {
		if got := Shade(share); got != want {
			t.Errorf("%v is %v, not %v", share, got, want)
		}
	}
}

// NFR-COLOUR-001: whatever the app draws is black, white, a grey or one of the seven pure hues; no
// two parts of one drawing that lie side by side share one.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	pure := []string{"ff0000", "ff8000", "ffff00", "00ff00", "00ffff", "0000ff", "8000ff"}
	for what, of := range map[string][]color.RGBA{
		"the page": {White, Black, Grey}, "a line of time": {White, Black, Dated}, "a border": {White, Black, Glass, Comes, Back, GoesOn},
		"a photon and an atom": {White, Black, Photon, Atom},
		"light by its waves":   append([]color.RGBA{White, Black, Grey}, LightHues...), "false colours": append([]color.RGBA{White, Black}, FalseColours...), "how far a source reaches": {White, Black, Rule, Extent},
	} {
		var seen []string
		for _, c := range of {
			n := fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
			if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, n) || slices.Contains(seen, n) {
				t.Errorf("%s: %s is no pure hue of its own", what, n)
			}
			seen = append(seen, n)
		}
	}
}
