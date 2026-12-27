package fit

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/theme"
)

// FR-030, FR-031, FR-034: the axis holds its words however it is marked, at every step of the
// visible part and at places over all of it.
func TestSpectrumFits(t *testing.T) {
	parted(t, 3, func(r rig, part int) {
		m := spectrum.Marked(part)
		r.Show(application.Spectrum)
		r.Mark(m)
		shown := func() {
			of := r.TheSpectrum()
			r.Letters("the axis", of.Words+of.Named+of.Value+of.Agreed+of.Panel)
			r.Fits("the axis at "+of.Value, r.p.Spectrum(r.Head(), of))
		}
		const steps = 24
		for _, axis := range []spectrum.Axis{spectrum.Seen, spectrum.Whole} {
			for i := range steps + 1 {
				r.GoTo(axis.At(float64(i) / steps))
				shown()
			}
		}
	})
}

// FR-032, FR-033: every band holds its words, whether its article is there or not.
func TestTheBandsFit(t *testing.T) {
	over(t, func(r rig) {
		for i, b := range r.Desk.Spectrum.All() {
			r.SeeBand(b.ID)
			of := r.TheBand()
			r.Letters(b.Name, of.Is+of.Found+of.Harm+of.Limits+strings.Join(of.Also, ""))
			for _, s := range of.Borders.Of {
				r.Letters(b.Name, s.Source+s.Given)
			}
			r.Fits(b.Name, r.p.Band(r.Head(), of, atlaskit.Coming[i%len(atlaskit.Coming)]))
			r.Fits(b.Name, r.p.Band(r.Head(), of, ""))
		}
	})
}

// FR-032: a band with a portrait shows it; one that nobody is named for shows no box for one.
func TestNoEmptyPictureBox(t *testing.T) {
	over(t, func(r rig) {
		for _, b := range r.Desk.Spectrum.All() {
			r.SeeBand(b.ID)
			of := r.TheBand()
			d, box := r.p.Band(r.Head(), of, ""), r.p.Geometry().Spectrum.Band.Portrait
			if of.Face != nil && boxIsBlank(d, box) {
				t.Errorf("%s: the box for %s is empty", b.Name, of.Face.Name)
			}
			r.Fonts.Again(d.Frame)
		}
	})
}

// boxIsBlank reports whether nothing but white is in a box of a page.
func boxIsBlank(d atlas.Drawn, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if d.Frame.RGBAAt(x, y) != theme.White {
				return false
			}
		}
	}
	return true
}
