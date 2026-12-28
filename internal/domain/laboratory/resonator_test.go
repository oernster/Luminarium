package laboratory

import (
	"math"
	"testing"
)

// FR-096: the research's cases, in nanometres to the digits it gives.
func TestTheLightOfABandGap(t *testing.T) {
	t.Parallel()
	const half = .00501 // of the last digit
	for gap, want := range map[ElectronVolts]float64{
		.5: 2479.68, 1: 1239.84, 1.42: 873.13, 1.6: 774.90, 2: 619.92, 2.25: 551.04, 2.5: 495.94, 2.76: 449.22, 3.1: 399.95, 3.4: 364.66, 6: 206.64,
	} {
		p := AcrossGap(gap)
		if got := float64(p.Wavelength / Nanometre); math.Abs(got-want) > half {
			t.Errorf("a gap of %v eV gives %v nm, not %v", gap, got, want)
		}
		close(t, "its photon carries the gap", float64(p.InElectronVolts()), float64(gap))
	}
}

// FR-097: the research's cases, in hertz.
func TestTheModesOfAResonator(t *testing.T) {
	t.Parallel()
	const share = 1e-7
	for of, want := range map[Resonator]float64{
		{1, 1}: 149896229, {.3, 1}: 499654096.67, {1e-3, 1}: 149.896229e9, {1e-3, 3.5}: 42.827494e9, {5e-3, 1}: 29.9792458e9,
	} {
		if got := float64(of.Spacing()); math.Abs(got/want-1) > share {
			t.Errorf("%v has its modes %v Hz apart, not %v", of, got, want)
		}
		close(t, "there and back is one turn of the spacing", float64(of.ThereAndBack())*float64(of.Spacing()), 1)
	}
	green := Photon{500 * Nanometre}
	close(t, "green light in 0.3 m", Resonator{.3, 1}.Spacings(green), 1.2e6)
}

// FR-072: the dials of one quantity share its limits; a setting past one does not hold.
func TestTheDialsOfTheGapAndOfTheResonator(t *testing.T) {
	t.Parallel()
	for _, of := range [][2]Dial{{GapHundredths, GapCoarse}, {LengthMillimetres, LengthCoarse}} {
		little, much := of[0], of[1]
		if little.Tap >= much.Tap {
			t.Errorf("%v goes no less far than %v", little, much)
		}
		if much.Tap = little.Tap; much != little {
			t.Errorf("%v and %v differ in more than a tap", little, much)
		}
	}
	if !FirstLED.Holds() || !FirstResonator.Holds() {
		t.Error("the first settings do not hold")
	}
	for _, holds := range []bool{LEDSet{}.Holds(), LEDSet{605}.Holds(), ResonatorSet{}.Holds(), ResonatorSet{300, 41}.Holds(), ResonatorSet{1001, 10}.Holds()} {
		if holds {
			t.Error("a setting past its limit holds")
		}
	}
}
