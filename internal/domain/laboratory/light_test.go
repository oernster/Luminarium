package laboratory

import (
	"math"
	"testing"
)

// close holds a result to the figure of the research, to a share of it.
func close[T ~float64](t *testing.T, what string, got T, want float64) {
	t.Helper()
	const share = 1e-10
	if off := math.Abs(float64(got) - want); off > share*math.Abs(want) {
		t.Errorf("%s: %.17g, not %.17g", what, float64(got), want)
	}
}

// FR-073, C-10: frequency and energy follow from the wavelength, over the whole axis.
func TestOnePhoton(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		at                 Metres
		hertz, joules, evs float64 // 0 where the research gives no figure
	}{
		{500e-9, 599584916000000, 3.9728917142978574e-19, 2.4796839686640052},
		{380e-9, 788927521052631.57895, 0, 3.2627420640315858},
		{780e-9, 384349305128205.128, 0, 1.5895410055538495},
		{10e-12, 2.99792458e19, 0, 123984.19843320026},
		{1e3, 299792.458, 0, 1.2398419843320026e-9},
	} {
		p := Photon{c.at}
		close(t, "the frequency", p.Frequency(), c.hertz)
		close(t, "the energy in eV", p.InElectronVolts(), c.evs)
		if c.joules != 0 {
			close(t, "the energy", p.Energy(), c.joules)
		}
	}
	close(t, "the wavelength of 540 THz", OfFrequency(540e12), 555.17121851851852e-9)
}

// FR-074, FR-075: the curve of a glowing body, its peak, its power and the share that is seen; the
// ends of the reach give a figure, never an overflow.
func TestAGlowingBody(t *testing.T) {
	t.Parallel()
	cool, hot := Body{3000}, Body{6000}
	close(t, "the peak at 3000 K", cool.Peak(), 965.92398506172422e-9)
	close(t, "the peak at 6000 K", hot.Peak(), 482.96199253086211e-9)
	close(t, "the power at 3000 K", cool.Power(), 4593003.2795393879)
	close(t, "the power at 6000 K", hot.Power(), 73488052.472630206)
	close(t, "the curve at 500 nm", cool.Radiance(500e-9), 260268339554.05281)
	close(t, "the curve at 555 nm", cool.Radiance(555e-9), 399640249616.71311)
	close(t, "the curve at its peak", cool.Radiance(cool.Peak()), 995248946227.48145)
	close(t, "what is seen at 3000 K", cool.Visible(), 0.1266958323809263)
	close(t, "what is seen at 6000 K", hot.Visible(), 0.4747239438228615)
	close(t, "what is seen at 2700 K", Body{2700}.Visible(), 0.083652789243497118)
	close(t, "what is seen at 10000 K", Body{10000}.Visible(), 0.4045955314735442)
	close(t, "a cold body's ultraviolet", Body{100}.Radiance(200e-9)/1e-295, 1.3942740924807402)
	close(t, "a very hot body's radio", Body{1e6}.Radiance(1), 8.2781630873526915e-9)
}

// FR-076, FR-077: the law of refraction, the critical angle and what is sent back whole.
func TestABorder(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		from, beyond, angle, want float64
	}{
		{1, 1.5, 30, 19.471220634490691}, {1, 1.5, 45, 28.125505702055706}, {1.5, 1, 30, 48.590377890729141},
		{1.5, 1, 41.8, 88.850362277336174}, {1.333, 1, 48, 82.142881430430452}, {1.333, 1.5, 60, 50.318692454926907},
	} {
		got, ok := Border{c.from, c.beyond, Degrees(c.angle)}.Bent()
		if !ok {
			t.Errorf("%v: no light goes on", c)
		}
		close(t, "the angle beyond", got, c.want)
	}
	glass := Border{From: 1.5, Beyond: 1}
	edge, ok := glass.Critical()
	close(t, "the critical angle", edge, 41.810314895778598)
	glass.Angle = edge
	if at, goes := glass.Bent(); !ok || !goes || at != 90 {
		t.Errorf("at the critical angle: %v, %v", at, goes)
	}
	glass.Angle = 41.9
	if _, goes := glass.Bent(); goes {
		t.Error("light goes on past the critical angle")
	}
	water, _ := Border{From: 1.333, Beyond: 1}.Critical()
	close(t, "that of water", water, 48.606626391690273)
	if _, has := (Border{From: 1, Beyond: 1.5}).Critical(); has {
		t.Error("a critical angle from the lower index")
	}
}

// The two glasses the research works its prisms out with.
var (
	crown = Glass{Name: "N-BK7", B: [3]float64{1.03961212, 0.231792344, 1.01046945}, C: [3]float64{0.00600069867, 0.0200179144, 103.560653}, Least: .3, Most: 2.5}
	flint = Glass{Name: "N-SF11", B: [3]float64{1.73759695, 0.313747346, 1.89878101}, C: [3]float64{0.013188707, 0.0623068142, 155.23629}, Least: .37, Most: 2.5}
)

// FR-078, FR-079: a prism turns each wavelength by its own angle; outside the range its glass was
// measured over there is no figure.
func TestAPrism(t *testing.T) {
	t.Parallel()
	const near = 1e-11
	for _, c := range []struct {
		glass Glass
		want  float64
	}{{crown, 1.5168000345}, {flint, 1.78471994231}} {
		if n, ok := c.glass.Index(587.5618e-9); !ok || math.Abs(n-c.want) > near*10 {
			t.Errorf("%s: %.12g, %v", c.glass.Name, n, ok)
		}
	}
	red, ok := flint.Through(650e-9, 63.17)
	if !ok {
		t.Fatal("no red leaves the prism")
	}
	for what, c := range map[string][2]float64{
		"the index": {red.Index, 1.77663255351}, "inside": {float64(red.Inside), 30.1503103148}, "at the second side": {float64(red.Reaches), 29.8496896852},
		"it leaves": {float64(red.Leaves), 62.1626578223}, "the whole turn": {float64(red.Turned), 65.332657822299},
	} {
		if math.Abs(c[0]-c[1]) > near*10 {
			t.Errorf("%s: %.13g, not %.13g", what, c[0], c[1])
		}
	}
	green, _ := flint.Through(530e-9, 63.17)
	close(t, "the turn of 530 nm", green.Turned, 67.710997720981)
	if _, ok := flint.Through(300e-9, 63.17); ok {
		t.Error("a figure outside the range")
	}
	if _, ok := flint.Index(3e-6); ok {
		t.Error("a figure past the range")
	}
	if _, ok := flint.Through(650e-9, 0); ok {
		t.Error("light leaves where all of it is sent back")
	}
}

// FR-079: a glass offers no wavelength past either end of the range it was measured over.
func TestWhatAGlassOffers(t *testing.T) {
	t.Parallel()
	whole := Dial{Least: 100, First: 590, Most: 9000, Tap: 10, Per: 1e9}
	for _, g := range []Glass{crown, flint} {
		d := g.Offers(whole)
		for _, end := range []int{d.Least, d.Most} {
			if _, ok := g.Index(Metres(d.In(end))); !ok {
				t.Errorf("%s has no figure at %d nm, which it offers", g.Name, end)
			}
		}
		for _, past := range []int{d.Least - 1, d.Most + 1} {
			if _, ok := g.Index(Metres(d.In(past))); ok || d.Has(past) {
				t.Errorf("%s at %d nm", g.Name, past)
			}
		}
		if got := g.Offers(PrismNanometres); got != PrismNanometres {
			t.Errorf("%s offers %+v of what lies within its range", g.Name, got)
		}
	}
	if d := (Glass{Least: .45, Most: .65}).Offers(PrismNanometres); d.Least != 450 || d.Most != 650 || d.Go(650, 1) != 650 {
		t.Errorf("a narrow range offers %+v", d)
	}
	if crown.Shows() || !(Glass{Colours: []int{650}}).Shows() {
		t.Error("a fan of no colours is drawn")
	}
}

// FR-080, C-13: the curve of sRGB both ways and light added as light.
func TestThreeChannels(t *testing.T) {
	t.Parallel()
	for code, want := range map[uint8]float64{
		0: 0, 1: 0.00030352698354883749, 10: 0.0030352698354883749, 11: 0.0033465357638991585, 64: 0.051269458374043221, 127: 0.2122307574140551,
		128: 0.21586050011389916, 188: 0.50288645803256839, 254: 0.9911020971138297, 255: 1,
	} {
		close(t, "a share", Light(code), want)
	}
	for c := range Full + 1 {
		if got := Code(Light(uint8(c))); got != uint8(c) {
			t.Errorf("code %d comes back as %d", c, got)
		}
	}
	if Code(0.5) != 188 || Code(-1) != 0 || Code(2) != Full {
		t.Error("half the light or a share past the ends")
	}
	grey, clipped := Colour{128, 128, 128}.With(Colour{128, 128, 128})
	if (grey != Colour{176, 176, 176}) || clipped {
		t.Errorf("%v, %v", grey, clipped)
	}
	mixed, clipped := Colour{255, 128, 0}.With(Colour{0, 0, 255})
	if (mixed != Colour{255, 128, 255}) || clipped {
		t.Errorf("%v, %v", mixed, clipped)
	}
	if _, clipped := (Colour{Red: Full}).With(Colour{Red: 1}); !clipped {
		t.Error("more than all the light is not told")
	}
	if !(Colour{}).Dark() || (Colour{Blue: 1}).Dark() {
		t.Error("the wrong lamp is dark")
	}
}

// FR-084: a point of light over a surface; exactly none edge on.
func TestLightOnASurface(t *testing.T) {
	t.Parallel()
	for tilt, want := range map[Degrees]float64{0: 25, 45: 17.677669529663688, 60: 12.5} {
		close(t, "the light", Lamp{100, 2, tilt}.Falls(), want)
	}
	if got := (Lamp{100, 2, 90}).Falls(); got != 0 {
		t.Errorf("edge on: %v", got)
	}
}

// FR-085: how close the pixels are and how large one looks, beside what a round lens tells apart.
func TestTheSizeOfADisplay(t *testing.T) {
	t.Parallel()
	const minute = 60
	page := Panel{1620, 2160, 11.8}
	close(t, "pixels to the inch", page.PerInch(), 228.81355932203390)
	close(t, "their pitch", page.Pitch(), 0.11100740740740741e-3)
	close(t, "a desk display", Panel{1920, 1080, 24}.PerInch(), 91.787798753429096)
	close(t, "6 mm from 2 m", Seen(6*Millimetre, 2), 10.313232577435026*minute)
	close(t, "an opening of 3 mm", Apart(550*Nanometre, 3*Millimetre), 46.122078915723905)
	close(t, "one of 2.4 m", Apart(500*Nanometre, 2.4), 0.05241145287656361)
}
