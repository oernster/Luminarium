package application_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	. "luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
)

func gapOf(hundredths int) func(*LaboratoryAt) {
	return func(at *LaboratoryAt) { at.LED.Gap = hundredths }
}

// FR-096: a band gap gives its wavelength with the part of the spectrum and a colour only where eyes
// see one; the page says how a real LED differs.
func TestTheColourOfAnLED(t *testing.T) {
	t.Parallel()
	d := onPage(LEDColour, nil)
	d.results(t, "Wavelength | 619.92 nm", "Frequency | 4.836 × 10¹⁴ Hz", "Part of the spectrum | visible", "Name of the colour | orange")
	of := d.TheLaboratory()
	same(t, "what the eye sees", of.LED.Sees, "The eye sees orange.")
	for _, words := range []string{"a little off", "gives a band"} {
		same(t, words, strings.Contains(of.Told.Leaves, words), true)
	}
	same(t, "a gap alone", strings.HasPrefix(of.Remark, "A gap alone does not make a material shine"), true)
	for hundredths, want := range map[int]string{50: "Infrared: the eye sees no colour.", 600: "Ultraviolet: the eye sees no colour."} {
		unseen := onPage(LEDColour, gapOf(hundredths))
		of := unseen.TheLaboratory()
		same(t, "no colour", of.LED.Hue == nil, true)
		same(t, "in words", of.LED.Sees, want)
		same(t, "in the results", strings.Join(unseen.said()[2:], "; "), "Part of the spectrum | "+strings.ToLower(strings.TrimSuffix(want, ": the eye sees no colour."))+"; Name of the colour | none")
	}
	d.SeeOnward()
	same(t, "how one works", d.Head().Title, "LED junction")
}

// FR-096, NFR-ACCURATE-001: each real material has its gap as printed with the light that goes with it.
func TestTheGapsOfRealMaterials(t *testing.T) {
	t.Parallel()
	of := onPage(LEDColour, nil).TheLaboratory().LED
	var said []string
	for _, m := range of.Materials {
		said = append(said, m.Name+", "+m.Gap+", "+m.Kind+", "+m.Gives)
		gap, err := strconv.ParseFloat(m.Gap, 64)
		same(t, m.Name+" has a gap", err == nil && gap > 0, true)
	}
	same(t, "the materials", strings.Join(said, "; "), "Gallium nitride, 3.4, direct, 365 nm, ultraviolet; Gallium phosphide, 2.24, indirect, 554 nm, green; Gallium arsenide, 1.424, direct, 871 nm, infrared; Silicon, 1.14, indirect, 1,088 nm, infrared")
	for hundredths := laboratory.GapHundredths.Least; hundredths <= laboratory.GapHundredths.Most; hundredths++ {
		if at := onPage(LEDColour, gapOf(hundredths)).TheLaboratory().LED.At; at < of.Axis.From || at > of.Axis.To {
			t.Errorf("the light of %d hundredths of an electronvolt is off the axis", hundredths)
		}
	}
}

// FR-097: a length and a group index give how far apart the modes lie; nothing on the page says how
// one is built.
func TestTheModesOfAResonator(t *testing.T) {
	t.Parallel()
	d := onPage(Modes, nil)
	d.results(t, "Mode to mode | 499.65 MHz", "Once there and back | 2.0014 ns")
	waves := func(d desk) string {
		var said []string
		for _, w := range d.TheLaboratory().Resonator.Waves {
			said = append(said, w.Name+", "+w.Long+", "+w.Frequency+", "+w.Spacings)
		}
		return strings.Join(said, "; ")
	}
	same(t, "two waves in it", waves(d), "Green light, 500 nm, 599.58 THz, 1,200,000; Microwaves, 1 cm, 29.979 GHz, 60")
	short := onPage(Modes, func(at *LaboratoryAt) { at.Modes = laboratory.ResonatorSet{Length: 1, Group: 35} })
	short.results(t, "Mode to mode | 42.827 GHz", "Once there and back | 23.349 ps")
	same(t, "in a short one", waves(short), "Green light, 500 nm, 599.58 THz, 14,000; Microwaves, 1 cm, 29.979 GHz, 0.7")
	built := regexp.MustCompile(`(?i)mirror|watt|power`)
	for _, at := range []desk{d, short} {
		of := at.TheLaboratory()
		words := []string{of.Remark, of.Told.Letters, of.Told.Granted, of.Told.Leaves, of.Onward, of.Resonator.Brief, of.Resonator.Across}
		for _, r := range of.Rows {
			words = append(words, r.Label, r.Value)
		}
		same(t, "no way to build one", built.FindString(strings.Join(words, " ")), "")
		for _, m := range of.Resonator.Modes {
			same(t, "each mode is on the scale", m >= 0 && m <= of.Resonator.Scale.Most, true)
		}
	}
	d.SeeOnward()
	same(t, "where the rule holds", d.Head().Title, "Masers and lasers")
	d.SeeExperiment(OnePhoton)
	before := d.Page()
	d.SeeOnward()
	same(t, "an experiment that leads to no other subject", d.Page(), before)
}

// FR-097: at every length and index the scale holds the first modes and is marked in round steps.
func TestEveryResonatorHasItsScale(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, length := range []int{1, 2, 3, 7, 10, 50, 99, 100, 101, 300, 999, 1000} {
		for group := laboratory.GroupTenths.Least; group <= laboratory.GroupTenths.Most; group++ {
			d.SeeExperiment(Modes)
			d.Set(func(at *LaboratoryAt) { at.Modes = laboratory.ResonatorSet{Length: length, Group: group} })
			of := d.TheLaboratory().Resonator
			if len(of.Modes) < 3 || len(of.Scale.Marks) < 3 || of.Modes[len(of.Modes)-1] > of.Scale.Most {
				t.Errorf("%d mm, %d tenths: %d modes and %d marks", length, group, len(of.Modes), len(of.Scale.Marks))
			}
		}
	}
}
