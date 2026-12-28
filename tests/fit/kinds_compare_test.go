package fit

import (
	"fmt"
	"slices"
	"testing"

	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/domain/kinds"
)

// FR-098: every display holds its words beside the two that say most, whichever place it has; two hold
// theirs, with a question and without.
func TestKindsSideBySideFit(t *testing.T) {
	parted(t, kindParts, func(r rig, part int) {
		all := r.Kinds.In(kinds.Displays)
		said := map[string]int{}
		for _, k := range all {
			r.SeeKind(k.ID)
			r.KindsBeside().Picked(k.ID)
			page := r.TheKindsCompared(application.NothingAsked)
			i := slices.IndexFunc(page.Of, func(o application.BesideKind) bool { return o.ID == k.ID })
			for _, row := range page.Rows[0] {
				said[k.ID] += len(row.Cells[i])
			}
		}
		long := slices.Clone(all)
		slices.SortStableFunc(long, func(a, b *kinds.Kind) int { return said[b.ID] - said[a.ID] })
		fits := func(what string) {
			for a := application.NothingAsked; a <= application.WhichGoes; a++ {
				page := r.TheKindsCompared(a)
				d := r.p.CompareKinds(r.Head(), page)
				r.Fits(what, d)
				r.clear(what, d)
				r.Letters(what, fmt.Sprint(page.Of, page.Rows)+r.Head().Credit)
			}
		}
		for i, k := range all {
			if i%kindParts != part {
				continue
			}
			beside := slices.DeleteFunc(slices.Clone(long[:application.MostBeside]), func(l *kinds.Kind) bool { return l.ID == k.ID })
			for r.Page().Displays.Beside[0] != "" {
				r.KindsBeside().TakeOut(0)
			}
			for _, id := range []string{beside[0].ID, k.ID, beside[1].ID} {
				r.KindsBeside().PickFor(application.MostBeside)
				r.KindsBeside().Picked(id)
				if r.Page().Displays.View == application.SideBySideKinds {
					fits("beside " + k.ID)
				}
			}
		}
	})
}

// FR-098: every page of the displays to pick from holds its cards, whatever is asked.
func TestPickKindsFits(t *testing.T) {
	parted(t, kindParts, func(r rig, part int) {
		for i, k := range r.Kinds.In(kinds.Displays) {
			if i%kindParts != part {
				continue
			}
			r.SeeKind(k.ID)
			r.KindsBeside().Picked(k.ID)
			for place := range application.MostBeside {
				r.KindsBeside().PickFor(place)
				r.EachPage("beside "+k.ID, func(page int) atlas.Drawn { return r.p.PickKinds(r.Head(), r.TheKindsToPick(), page) })
			}
		}
	})
}
