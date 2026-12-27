package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"

	. "luminarium/internal/application"
)

// FR-028, FR-029: the eight layouts, each with its words, what of its drawing was chosen here and that
// the panel shows neither the colour nor the brightness; the arrows go round.
func TestTheLayoutsOfPixels(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePixels()
	const layouts = 8
	of := d.ThePixels()
	same(t, "how many", len(of.All), layouts)
	same(t, "the first", of.Place, "Layout 1 of 8")
	for i, l := range of.All {
		d.ShowLayout(i)
		of = d.ThePixels()
		same(t, "the one shown", of.At, i)
		same(t, "its name for a bookmark", d.Keep() != "" && d.kept.State.Bookmarks[0].Displays.Layout == l.ID, true)
		same(t, l.ID+" tells something", len(of.Told) > 0 && of.Chosen != ".", true)
		same(t, "the outline", strings.Contains(of.Outline, "is one pixel") == l.OutlinesOne(), true)
		same(t, "the panel", of.Panel, "This panel shows neither the true colour nor the brightness of light.")
		for _, s := range of.Told {
			same(t, "a whole sentence of its source", slices.ContainsFunc(l.Words, func(w cited.Words) bool { return slices.Contains(w.Sentences, s) }), true)
		}
	}
	d.Move(1)
	same(t, "after the last", d.ThePixels().At, 0)
	d.Move(-1)
	same(t, "before the first", d.ThePixels().At, layouts-1)
	same(t, "no article", d.Article(), "")
	rows, _ := d.Bookmarks()
	same(t, "a bookmark's name", strings.HasPrefix(rows[0].Name, "Layouts of pixels: "), true)
	d.Contents()
	d.SeePixels()
	d.First()
	same(t, "it leads to the displays", d.Page().Displays.View, AllFamilies)
}

// FR-006: a layout that is no longer there gives the first.
func TestAKeptLayoutThatIsGone(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Displays, Displays: KindsAt{View: PixelLayouts, Layout: "none"}})
	d.Return(0)
	same(t, "the layout", d.Page().Displays.Layout, "")
	same(t, "the one shown", d.ThePixels().At, 0)
}
