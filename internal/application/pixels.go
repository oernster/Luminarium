package application

import (
	"fmt"

	"remarkablepro-common/application/credits"

	"luminarium/internal/domain/pixels"
)

// pixelsTopic is the desk as the page of the layouts of pixels uses it.
type pixelsTopic struct{ kindsTopic }

const pixelsHeading = "Layouts of pixels"

func (t pixelsTopic) Heading() string { return pixelsHeading }
func (t pixelsTopic) Basis() string   { return schematic }

// Called has the layout in it where one was chosen, so that two bookmarks can be told apart.
func (t pixelsTopic) Called() string {
	return pixelsHeading + ": " + t.pixelsLayout().Name
}

func (t pixelsTopic) Credits() string {
	return "Words: " + credits.Line(t.pixelsLayout().Words) + ". Drawings: Luminarium."
}

// Enter and Lead go to the displays.
func (t pixelsTopic) Enter() { t.at().View = AllFamilies }
func (t pixelsTopic) Lead()  { t.Enter() }

// Step goes to the layout before or after, round from the last to the first.
func (t pixelsTopic) Step(n int) { t.at().Layout = t.Pixels.Beside(t.pixelsLayout().ID, n) }

// pixelsLayout is the one showing, the first where none was chosen.
func (d *Desk) pixelsLayout() *pixels.Layout {
	return &d.Pixels.All()[max(0, d.Pixels.Place(d.page.Displays.Layout))]
}

// ShowLayout shows one by its place.
func (d *Desk) ShowLayout(i int) { d.page.Displays.Layout = d.Pixels.All()[i].ID }

// pixelsTold are the sentences shown of a layout where not all are, in the order of the drawing: the
// first of them leans on one that stands elsewhere in its article.
var pixelsTold = map[string][]int{"woled": {3, 1, 2}}

// PixelsPage is the layouts of pixels (FR-028). At is the one showing, Told what is said of it.
// Chosen says what of the drawing no source gives; Outline has a place for how many pixels of the
// tablet the white outline is wide.
type PixelsPage struct {
	All                           []pixels.Layout
	At                            int
	Place                         string
	Told                          []string
	Chosen, Outline, Panel, Heads string
}

// ThePixels is that page.
func (d *Desk) ThePixels() PixelsPage {
	l, all := d.pixelsLayout(), d.Pixels.All()
	at := d.Pixels.Place(l.ID)
	of := PixelsPage{
		All: all, At: at, Place: fmt.Sprintf("Layout %d of %d", at+1, len(all)), Told: laserSentences(l.Words),
		Heads: "Chosen here", Chosen: l.Chosen + ".", Outline: "The white outline is as wide as %d pixels of this tablet.", Panel: panel,
	}
	if places, some := pixelsTold[l.ID]; some {
		of.Told = laserPicked(of.Told, places)
	}
	if l.OutlinesOne() {
		of.Outline = "The white outline is one pixel, magnified: it is as wide as %d pixels of this tablet."
	}
	return of
}
