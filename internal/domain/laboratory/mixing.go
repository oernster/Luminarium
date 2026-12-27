package laboratory

import "math"

// Full is the highest code of a channel.
const Full = 255

// Colour is a code for each of red, green and blue.
type Colour struct{ Red, Green, Blue uint8 }

// The curve of sRGB: a straight part near black, then a power.
const (
	straightTo, straightBy = 0.04045, 12.92
	bentFrom               = 0.0031308 // where the straight part ends, as a share of the light
	aside, scale, power    = 0.055, 1.055, 2.4
)

// Light is the share of a channel's full light that a code stands for (FR-080).
func Light(code uint8) float64 {
	v := float64(code) / Full
	if v <= straightTo {
		return v / straightBy
	}
	return math.Pow((v+aside)/scale, power)
}

// Code is the nearest code for a share of the light, which is held between none and all.
func Code(light float64) uint8 {
	light = math.Min(math.Max(light, 0), 1)
	v := straightBy * light
	if light > bentFrom {
		v = scale*math.Pow(light, 1/power) - aside
	}
	return uint8(math.Floor(v*Full + 0.5))
}

// Shares are those of a colour's three channels.
func (c Colour) Shares() [3]float64 {
	return [3]float64{Light(c.Red), Light(c.Green), Light(c.Blue)}
}

// With is two colours added as light: the shares are added, not the codes. Clipped says that a
// channel would need more than all of its light.
func (c Colour) With(other Colour) (sum Colour, clipped bool) {
	a, b := c.Shares(), other.Shares()
	var codes [3]uint8
	for i := range a {
		light := a[i] + b[i]
		clipped = clipped || light > 1
		codes[i] = Code(light)
	}
	return Colour{codes[0], codes[1], codes[2]}, clipped
}

// Dark says that a lamp of this colour gives no light.
func (c Colour) Dark() bool { return c == Colour{} }
