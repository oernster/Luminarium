package application_test

import (
	"slices"
	"strings"
	"testing"

	. "luminarium/internal/application"
	"luminarium/internal/domain/kinds"
)

// column is what the page of kinds side by side says of the one in a place, each cell after its row.
func column(of KindsCompared, i int) string {
	var said []string
	for _, r := range of.Rows[0] {
		said = append(said, r.Name+": "+r.Cells[i])
	}
	return strings.Join(said, "\n")
}

// FR-098: three kinds of display stand in rows of one order; a figure has its conditions and a kind
// with none says "not known".
func TestKindsSideBySide(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeKind("oled")
	d.CompareKinds()
	same(t, "alone it asks for another", d.Head().Title, "Pick a kind")
	pick := d.TheKindsToPick()
	same(t, "the question", pick.Asks, "Which kind stands beside OLED display?")
	same(t, "it opens at its family", pick.Groups[pick.Near].Name, "Light-emitting diodes, 3")
	d.KindsBeside().Picked("tn-lcd")
	same(t, "two", d.Head().Title, "Side by side")
	page := d.TheKindsCompared(NothingAsked)
	same(t, "one more has room, none can go", page.More && !page.Fewer && page.Asks == "", true)
	d.KindsBeside().PickFor(MostBeside)
	same(t, "the question for one more", d.TheKindsToPick().Asks, "Which kind stands beside OLED display and Twisted nematic display?")
	d.KindsBeside().Picked("electrophoretic")
	page = d.TheKindsCompared(WhichChanges)
	same(t, "three", len(page.Of) == MostBeside && !page.More && page.Fewer, true)
	same(t, "the first", column(page, 0), `Picture: gives light itself
Light from: the films themselves
Driven by: a direct current through thin organic films
First known: 1987
Pixels: Diamond, PenTile RGBG, First PenTile, White OLED
Luminance: highest: 190 to 540 cd/m²; 42 ENERGY STAR OLED monitors
Life: blue: around 14,000 hours to half brightness, as of 2008
Light lost: blue 12%, red 7%, green 8% after 1,000 hours; a television, 2008`)
	same(t, "one with no figure", strings.Count(column(page, 2), NotKnown), 3)
	same(t, "drawn, not photographed", page.Of[0].Drawn != nil && page.Of[0].Photo == "", true)
	same(t, "its credit", d.Head().Credit, "Words and figures: Wikipedia, CC BY-SA 4.0; ENERGY STAR, public domain. Drawings: schematic.")
	same(t, "a notebook of one of them", d.Head().Notes, "")
	same(t, "its name", called(d), "Side by side: OLED display, Twisted nematic display and Electrophoretic paper")
	before := d.Page()
	d.Move(1)
	same(t, "the arrows change nothing", d.Page(), before)

	d.KindsBeside().PickFor(1)
	pick = d.TheKindsToPick()
	same(t, "the place is named", pick.Asks, "Which kind takes the place of Twisted nematic display?")
	same(t, "its family", pick.Groups[pick.Near].Name, "Liquid crystal, 7")
	same(t, "its credit", d.Head().Credit, "Kinds: Wikipedia, CC BY-SA 4.0. Each photograph is credited on its kind's page. Drawings: schematic.")
	d.First()
	same(t, "back", d.Page().Displays.View, SideBySideKinds)
	d.First()
	same(t, "to all of them", d.Page().Displays.View, AllFamilies)
	d.CompareKinds()
	same(t, "those chosen are still there", d.Page().Displays.View, SideBySideKinds)
	d.KindsBeside().TakeOut(0)
	d.KindsBeside().TakeOut(0)
	same(t, "one alone is on its own page", d.Head().Title, "Electrophoretic paper")
}

// FR-098: from the page of all the displays the first is asked for, then the second; going back with
// none leads to that page.
func TestTheFirstKindIsAskedFor(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Displays)
	d.CompareKinds()
	pick := d.TheKindsToPick()
	same(t, "the question", pick.Asks, "Which kind stands first?")
	seen, i := 0, 0
	for _, g := range pick.Groups {
		for _, k := range g.Of {
			same(t, "its ID by its place", pick.ID(i), k.ID)
			seen, i = seen+1, i+1
		}
	}
	same(t, "every display", seen, len(d.Kinds.In(kinds.Displays)))
	d.KindsBeside().Back()
	same(t, "back with none", d.Page().Displays.View, AllFamilies)
	d.CompareKinds()
	d.KindsBeside().Picked("imod")
	same(t, "then the second", d.TheKindsToPick().Asks, "Which kind stands beside Interferometric modulator display?")
	d.KindsBeside().Picked("split-flap")
	page := d.TheKindsCompared(NothingAsked)
	same(t, "a photograph of its family is not of it", page.Of[0].Photo == "" && page.Of[0].Drawn == nil, true)
	same(t, "one that is not drawn has its photograph", page.Of[1].Photo != "" && page.Of[1].Drawn == nil, true)
	same(t, "the credit", d.Head().Credit, "Words and figures: Wikipedia, CC BY-SA 4.0. Each photograph is credited on its kind's page.")
}

// FR-098, FR-025: every figure of a display stands in the comparison with its conditions, those of a
// life by the colour of its phosphor among them.
func TestEveryFigureHasItsConditions(t *testing.T) {
	t.Parallel()
	d := opened()
	compared := map[string]string{"luminance": "Luminance", "life": "Life", "loss of luminance": "Light lost"}
	figures := 0
	for _, k := range d.Kinds.In(kinds.Displays) {
		d.SeeKind(k.ID)
		d.KindsBeside().Picked(k.ID)
		page := d.TheKindsCompared(NothingAsked)
		i := slices.IndexFunc(page.Of, func(o BesideKind) bool { return o.ID == k.ID })
		said := map[string]string{}
		for _, r := range page.Rows[0] {
			said[r.Name] = r.Cells[i]
			same(t, k.ID+" in the row "+r.Name, r.Cells[i] != "", true)
		}
		has := map[string]bool{}
		for _, id := range k.Figures {
			f := d.Science.Figures.One(id)
			row, ok := compared[f.Quantity]
			same(t, k.ID+" has a row for "+f.Quantity, ok, true)
			figures, has[row] = figures+1, true
			first, _, _ := strings.Cut(f.Value, ",")
			same(t, id+" as printed", strings.Contains(said[row], first), true)
			same(t, id+" with its conditions", len(said[row]) > len(first)+len(f.Unit)+len(" "), true)
		}
		for _, row := range compared {
			same(t, k.ID+": "+row, said[row] == NotKnown, !has[row])
		}
	}
	same(t, "all of them", figures, 9)
	d.KindsBeside().Picked("vfd")
	page := d.TheKindsCompared(NothingAsked)
	same(t, "a life by its phosphor", strings.Contains(column(page, len(page.Of)-1), "Life: 1,500 hours for a vivid red VFD to 30,000, by colour of the phosphor\n"), true)
}

// FR-007, FR-098: a kept page of kinds side by side has those that are still displays here.
func TestKindsSideBySideKept(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		beside     [MostBeside]string
		view, want KindsView
	}{
		{[MostBeside]string{"oled", "oled", "crt"}, SideBySideKinds, SideBySideKinds},
		{[MostBeside]string{"oled", "tungsten"}, SideBySideKinds, OneKind},
		{[MostBeside]string{"none"}, SideBySideKinds, AllFamilies},
		{[MostBeside]string{"none"}, PickKind, PickKind},
	} {
		d := opened(Page{Subject: Displays, Displays: KindsAt{View: c.view, Beside: c.beside}})
		d.Return(0)
		same(t, "the page", d.Page().Displays.View, c.want)
	}
	d := opened(Page{Subject: Light, Light: KindsAt{View: SideBySideKinds, Beside: [MostBeside]string{"oled", "crt"}}})
	d.Return(0)
	same(t, "never the light sources", d.Page().Light.View, AllFamilies)
}
