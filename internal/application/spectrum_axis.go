package application

import (
	"math"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/figures"

	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/spectrum"
)

// AxisMark is a place on an axis with what stands at it. Large is one of each thousandfold.
type AxisMark struct {
	At    laboratory.Metres
	Label string
	Large bool
}

// BandOnAxis is a band as it is drawn. Beside says that no table gives it borders, so it lies under
// the others, whose places it shares.
type BandOnAxis struct {
	Name, Short string
	Axis        spectrum.Axis
	Seen        bool // the one that eyes see, which is magnified
	Beside      bool
}

// SpectrumPage is the whole axis with one place on it (FR-030, FR-031, FR-034).
type SpectrumPage struct {
	Marked  spectrum.Marked
	Marks   []AxisMark
	Bands   []BandOnAxis // from the shortest waves to the longest
	Hues    []spectrum.Hue
	Borders []AxisMark // where the names of the colours change
	Place   laboratory.Metres
	Hue     *spectrum.Hue // nil where nobody sees it
	Named   string        // what the axis is marked in
	Value   string        // the place in that
	Facts   []atlas.Row   // the place in the others
	Words   string
	Panel   string
	Agreed  string // what a border is
	Magnify string // how many times the strip is enlarged
}

// What the page says in the app's own words.
const (
	NotAll        = "not all there is"
	MarkedIn      = "The axis is marked in"
	bordersAgreed = "The borders between the bands are a convention."
	unseenHue     = "none: not seen"
	markDigits    = 3 // of a mark
	resultDigits  = 5 // of a result (NFR-DIGITS-001)
	wholeWords    = 2 // sentences of the principle that the page has
	thePrinciple  = "spectrum"
)

// axisTold are the names of what the axis is marked in, as the place is told in them.
var axisTold = [spectrum.Marks]string{"Wavelength in vacuum", "Frequency", "Energy of one photon"}

// withPrefix is a figure under a thousand with the prefix that makes it one.
func withPrefix(v float64, unit string, digits int) string {
	const hair, threes, least, ten = 1e-9, 3, -4, 10
	prefixes := []string{"p", "n", "μ", "m", "", "k", "M", "G", "T", "P", "E"}
	step := int(math.Floor(math.Log10(v)/threes + hair))
	step = min(max(step, least), least+len(prefixes)-1)
	return figures.Plain(v/math.Pow(ten, float64(threes*step)), digits).String() + " " + prefixes[step-least] + unit
}

// markedIn is a wavelength as the axis is marked.
func markedIn(m spectrum.Marked, at laboratory.Metres, digits int) string {
	return withPrefix(m.Of(at), m.Unit(), digits)
}

// marksOf are the powers of ten of an axis with their labels.
func marksOf(a spectrum.Axis, m spectrum.Marked) (out []AxisMark) {
	for _, t := range a.Ticks(m) {
		out = append(out, AxisMark{At: t.At, Label: withPrefix(t.Value, m.Unit(), markDigits), Large: t.Large})
	}
	return out
}

// TheSpectrum is that page.
func (d *Desk) TheSpectrum() SpectrumPage {
	at := d.page.Spectrum
	place := at.place().Metres()
	of := SpectrumPage{
		Marked: at.Marked, Marks: marksOf(spectrum.Whole, at.Marked), Hues: d.Spectrum.Hues, Borders: d.hueBorders(at.Marked),
		Place: place, Hue: d.Spectrum.Hue(place), Named: axisTold[at.Marked], Value: markedIn(at.Marked, place, resultDigits), Panel: panel, Agreed: bordersAgreed,
		Magnify: "The visible part, magnified " + figures.Plain(1/seenShare(), 2).String() + " times",
	}
	for m := range spectrum.Marks {
		if m != at.Marked {
			of.Facts = append(of.Facts, atlas.Plain(axisTold[m], markedIn(m, place, resultDigits)))
		}
	}
	name := unseenHue
	if of.Hue != nil {
		name = of.Hue.Name
	}
	of.Facts = append(of.Facts, atlas.Plain("Name of the colour", name))
	for _, b := range d.shortestFirst() {
		of.Bands = append(of.Bands, d.onAxis(b))
	}
	if p := d.Science.One(thePrinciple); p != nil {
		of.Words = strings.Join(firstSentences(p.Words, wholeWords), " ")
	}
	return of
}

// firstSentences are the first sentences of some words.
func firstSentences(of []cited.Words, most int) (out []string) {
	for _, w := range of {
		out = append(out, w.Sentences...)
	}
	return out[:min(most, len(out))]
}

// seenShare is the part of the axis that eyes see.
func seenShare() float64 {
	return spectrum.Whole.Share(spectrum.Seen.To) - spectrum.Whole.Share(spectrum.Seen.From)
}

// hueBorders are where the names of the colours begin and end. Only the first and the last have
// the unit.
func (d *Desk) hueBorders(m spectrum.Marked) (out []AxisMark) {
	for i, h := range d.Spectrum.Hues {
		at := laboratory.Metres(h.From) * laboratory.Nanometre
		label := markedIn(m, at, markDigits)
		if i > 0 {
			label, _, _ = strings.Cut(label, " ")
		}
		out = append(out, AxisMark{At: at, Label: label})
	}
	if n := len(d.Spectrum.Hues); n > 0 {
		at := laboratory.Metres(d.Spectrum.Hues[n-1].To) * laboratory.Nanometre
		out = append(out, AxisMark{At: at, Label: markedIn(m, at, markDigits)})
	}
	return out
}

// onAxis is a band where the whole axis has it. What eyes see is drawn as wide as the names of the
// colours reach, so its neighbours begin and end there.
func (d *Desk) onAxis(b *spectrum.Band) BandOnAxis {
	short, _, _ := strings.Cut(b.Name, " waves")
	if len(short) < len("Terahertz") {
		short = b.Name
	}
	of := BandOnAxis{Name: b.Name, Short: short, Axis: b.Axis, Beside: len(d.Spectrum.Of(b.ID)) == 0}
	seen := spectrum.Seen
	switch {
	case b.Axis.From >= seen.From && b.Axis.To <= seen.To:
		of.Axis, of.Seen = seen, true
	case seen.Holds(b.Axis.From):
		of.Axis.From = seen.To
	case seen.Holds(b.Axis.To):
		of.Axis.To = seen.From
	}
	return of
}
