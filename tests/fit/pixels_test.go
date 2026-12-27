package fit

import "testing"

// FR-028, FR-029: the page of every layout of pixels holds its words.
func TestPixelsFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeePixels()
		for i, l := range r.ThePixels().All {
			r.ShowLayout(i)
			of := r.ThePixels()
			for _, words := range append(of.Told, of.Chosen, of.Outline, of.Panel) {
				r.Letters(l.ID, words)
			}
			r.Fits(l.ID, r.p.Pixels(r.Head(), of))
		}
	})
}
