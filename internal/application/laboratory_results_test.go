package application_test

import (
	"math"
	"strings"
	"testing"

	. "luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
)

// FR-073, FR-074, NFR-DIGITS-001: a photon of 500 nm, its place on the axis and those beside it;
// where nobody sees it there is no colour.
func TestThePhotonPage(t *testing.T) {
	t.Parallel()
	d := onPage(OnePhoton, nil)
	d.results(t, "Frequency | 5.9958 × 10¹⁴ Hz", "Energy of one photon | 3.9729 × 10⁻¹⁹ J", "The same energy | in electronvolts | 2.4797 eV", "Name of the colour | from 497 to 571 nm | green")
	of := d.TheLaboratory().Photon
	var names []string
	for i, b := range of.Bands {
		names = append(names, b.Name)
		if i > 0 {
			same(t, "no gap before "+b.Name, b.Axis.From, of.Bands[i-1].Axis.To)
		}
	}
	same(t, "the bands", strings.Join(names, ", "), "Gamma rays, X-rays, Ultraviolet, , Infrared, Microwaves, Radio waves")
	same(t, "seen", of.Seen, true)
	same(t, "the others", len(of.Others), 3)
	same(t, "one of X-rays", of.Others[0], OtherPhoton{"10 pm", "X-rays", "2.9979 × 10¹⁹ Hz", "1.2398 × 10⁵ eV"})
	same(t, "one of radio", of.Others[2].Band, "Radio waves")

	d.Change(KnobAxis, 1)
	same(t, "the stop after 500 nm", d.knob(t, KnobAxis).Value, "562.34 nm")
	same(t, "the visible part stays as it was", d.knob(t, KnobSeen).Value, "500 nm")
	d.Change(KnobAxis, 1)
	d.Change(KnobAxis, 1)
	same(t, "unseen", d.TheLaboratory().Photon.Seen, false)
	same(t, "no colour", d.said()[3], "Name of the colour | nobody sees it | none")
	d.Change(KnobSeen, 1)
	same(t, "back in the visible part", d.TheLaboratory().Photon.Says, "505 nm")
	d.Change(KnobAxis, -1)
	same(t, "the stop before it", d.TheLaboratory().Photon.Says, "316.23 nm")
	for coarse, want := range map[int]string{-48: "1 pm", -24: "1 µm", -12: "1 mm", 0: "1 m", 12: "1 km"} {
		d.Set(func(at *LaboratoryAt) { at.Photon.Axis, at.Photon.Coarse = coarse, true })
		same(t, "the unit of a wavelength", d.TheLaboratory().Photon.Says, want)
	}
}

// FR-075: a glowing body of 3,000 K; the smallest results keep their power of ten and are never 0.
func TestTheBodyPage(t *testing.T) {
	t.Parallel()
	d := onPage(GlowingBody, nil)
	d.results(t, "The curve peaks | at 965.92 nm", "Power given off | by a square metre | 4.593 MW", "Of that, visible | 380 to 780 nm | 12.67%", "At 550 nm | W for each m², sr and nm | 386.54")
	of := d.TheLaboratory()
	var named []string
	for _, c := range of.Chart.Curves {
		named = append(named, c.Name)
	}
	same(t, "the curves", strings.Join(named, ", "), "3,000 K, 2,500 K, 2,000 K")
	same(t, "told apart by their strokes", of.Chart.Curves[0].Stroke == Solid && of.Chart.Curves[1].Stroke == Dashed && of.Chart.Curves[2].Stroke == Dotted, true)
	same(t, "the unit of the chart", strings.HasPrefix(of.Chart.Title, "Watts"), true)

	set := func(kelvin, line int) func(*LaboratoryAt) {
		return func(at *LaboratoryAt) { at.Body = laboratory.BodySet{Temperature: kelvin, Line: line} }
	}
	cold := onPage(GlowingBody, set(300, 550))
	same(t, "a room's warmth", cold.said()[1], "Power given off | by a square metre | 459.3 W")
	same(t, "never 0", cold.said()[2], "Of that, visible | 380 to 780 nm | 7.4485 × 10⁻²¹%")
	same(t, "nor here", onPage(GlowingBody, set(1000, 100)).said()[3], "At 100 nm | W for each m², sr and nm | 3.8962 × 10⁻⁵³")
	same(t, "kilowatts", onPage(GlowingBody, set(1000, 550)).said()[1], "Power given off | by a square metre | 56.704 kW")
	same(t, "a chart in kilowatts", strings.HasPrefix(onPage(GlowingBody, set(10000, 550)).TheLaboratory().Chart.Title, "Kilowatts"), true)

	for kelvin := laboratory.TemperatureKelvin.Least; kelvin <= laboratory.TemperatureKelvin.Most; kelvin += laboratory.TemperatureKelvin.Tap {
		of := onPage(GlowingBody, set(kelvin, 10000)).TheLaboratory()
		if peak := of.Body.Peak.At; peak[0] > of.Chart.X.Most || peak[1] > of.Chart.Y.Most || of.Body.Line.At[0] > of.Chart.X.Most {
			t.Errorf("%d K: the peak at %v or the line at %v is off the chart", kelvin, peak, of.Body.Line.At)
		}
	}
}

// FR-076, FR-077: light at a border: towards the normal, away from it, straight on and not at all.
func TestTheBorderPage(t *testing.T) {
	t.Parallel()
	border := func(from, beyond, angle int) desk {
		return onPage(Refraction, func(at *LaboratoryAt) { at.Border.From, at.Border.Beyond, at.Border.Angle = from, beyond, angle })
	}
	d := border(1000, 1500, 30)
	d.results(t, "B, sent back | 30°", "C, goes on | 19.471°", "It turns | towards the normal | 10.529°", "Critical angle | the index below is higher | none")
	same(t, "the ray", d.TheLaboratory().Border.Goes, true)
	border(1500, 1000, 30).results(t, "B, sent back | 30°", "C, goes on | 48.59°", "It turns | away from the normal | 18.59°", "Critical angle | 41.81°")
	border(1500, 1500, 30).results(t, "B, sent back | 30°", "C, goes on | 30°", "It turns | it goes straight on | 0°", "Critical angle | both are alike | none")

	past := border(1500, 1000, 45)
	past.results(t, "B, sent back | 45°", "C, goes on | none", "Critical angle | 41.81°")
	of := past.TheLaboratory()
	same(t, "it goes nowhere", of.Border.Goes, false)
	same(t, "what that is called", of.Border.Whole, "total reflection")
	line := of.Chart.Curves[0].Points
	same(t, "the curve ends at the critical angle", math.Abs(line[len(line)-1][0]-41.8103) < 1e-3, true)

	d.Change(KnobBelow, -1)
	same(t, "a hundredth less", d.knob(t, KnobBelow).Value, "1.49")
	d.Set(func(at *LaboratoryAt) { at.Border.Beyond = 1330 })
	d.Change(KnobBelow, 1)
	same(t, "water has a stop of its own", d.knob(t, KnobBelow).Value, "1.333, water")
}

// FR-078, FR-079: the prism of each glass spreads light as far as the research has it; a glass with
// no colours is not to be chosen and a wavelength stays within what the glass was measured over.
func TestThePrismPage(t *testing.T) {
	t.Parallel()
	d := onPage(ThePrism, nil)
	d.results(t, "Index at 590 nm | 1.5167", "It leaves at | from the normal | 49.318°", "It is turned by | 38.638°")
	of := d.TheLaboratory().Prism
	same(t, "the angles", of.Leaves, "e is 49.127° for red and 50.355° for violet")
	var spreads, rays []string
	for _, s := range of.Spread {
		spreads = append(spreads, s.Name+", "+s.Kind+": "+s.Says)
	}
	for _, r := range of.Rays {
		rays = append(rays, r.Says)
	}
	same(t, "the glasses", strings.Join(spreads, "; "), "N-BK7, crown glass: 1.228°; F2, flint: 3.0715°; N-SF11, dense flint: 8.0106°")
	same(t, "the rays", strings.Join(rays, ", "), "650 red, 600 orange, 578 yellow, 530 green, 490 blue-green, 470 blue, 420 violet")

	for _, g := range of.Glasses {
		d.ChooseGlass(g.At)
		now := d.TheLaboratory().Prism
		same(t, "the glass", now.Name, g.Name)
		same(t, "its fan is said to be larger", strings.Contains(now.Fan, "times as wide") && now.Larger > 1, true)
	}
	before := d.Page()
	for i, g := range d.Glasses {
		if !g.Shows() {
			d.ChooseGlass(i)
		}
	}
	d.ChooseGlass(-1)
	d.ChooseGlass(len(d.Glasses))
	same(t, "none of them is taken", d.Page(), before)
}

// FR-084: light on a surface falls with the square of the distance and with the tilt.
func TestTheSurfacePage(t *testing.T) {
	t.Parallel()
	tilted := func(tilt int) desk { return onPage(OnASurface, func(at *LaboratoryAt) { at.Surface.Tilt = tilt }) }
	d := tilted(60)
	d.results(t, "Light on the surface | 12.5 lx", "If it faced the lamp | 25 lx", "Twice as far away | at this tilt | 3.125 lx")
	same(t, "two curves", len(d.TheLaboratory().Chart.Curves), 2)
	same(t, "one tilt drawn", d.TheLaboratory().Surface.Tilted, "60°")
	facing := tilted(0).TheLaboratory().Chart
	same(t, "one curve where the two are the same", len(facing.Curves) == 1 && len(facing.Points) == 1 && facing.Curves[0].Stroke == Solid, true)
	same(t, "nothing on its edge", tilted(90).said()[0], "Light on the surface | 0 lx")
}

// FR-085: the pixels of a display and what they take up at a distance; a large angle is in degrees.
func TestTheSizePage(t *testing.T) {
	t.Parallel()
	d := onPage(DisplaySize, nil)
	d.results(t, "Pixels to the inch | 228.81", "From pixel to pixel | 0.11101 mm", "Angle of one pixel | at 400 mm | 57.242″", "Smallest angle | an ideal lens tells apart | 46.122″")
	of := d.TheLaboratory().Size
	same(t, "its sides", of.Broad+" × "+of.High, "179.83 mm × 239.78 mm")
	coarse := onPage(DisplaySize, func(at *LaboratoryAt) {
		at.Size.Across, at.Size.Down, at.Size.Diagonal, at.Size.Away = 50, 10, 1000, 100
	})
	same(t, "in degrees", coarse.TheLaboratory().Size.Angle, "27.972°")
	same(t, "so is the chart", strings.HasSuffix(coarse.TheLaboratory().Chart.Y.Marks[1].Says, "°"), true)
}
