package app

import (
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

func (p drawn) CompareKinds(h worded.Head, of application.KindsCompared) atlas.Drawn {
	var ids []string
	for _, k := range of.Of {
		ids = append(ids, k.ID)
	}
	return p.Said(p.Painter.CompareKinds(h, of), "kinds beside: %s; %s", strings.Join(ids, " "), of.Asks)
}

func (p drawn) PickKinds(h worded.Head, of application.KindsToPick, page int) atlas.Drawn {
	return p.Said(p.Painter.PickKinds(h, of, page), "pick a kind, page %d: %s", page, of.Asks)
}

// FR-098: a display's page puts it beside another that is picked; one more can be added, one changed and
// one taken out; Back lets a question go; a tap with nothing asked opens the kind.
func TestComparingKinds(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Displays)
	r.Sees("kinds: Displays")
	r.toKind("oled")
	r.Does(paint.CompareKind, 0)
	r.Sees("pick a kind, page -1: Which kind stands beside OLED display?")
	r.Does(paint.BackToKinds, 0)
	r.Sees("kind: OLED display")
	r.Does(paint.CompareKind, 0)
	r.Sees("pick a kind, page -1")
	r.Does(atlas.Turn, 0)
	r.Sees("pick a kind, page 0")
	r.Does(paint.PickKind, 0)
	r.Sees("kinds beside: oled ")
	r.Does(paint.AddKind, 0)
	r.Sees("pick a kind, page -1")
	r.Does(atlas.Turn, 0)
	r.Sees("pick a kind, page 0")
	r.Does(paint.PickKind, 0)
	r.Sees("kinds beside: oled ")
	r.Box(paint.TapKind, 2)
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("kinds beside: oled ")

	r.Does(paint.TakeKindOut, 0)
	r.Sees("Which one goes?")
	r.Does(paint.BackToKinds, 0)
	r.Sees("kinds beside: oled ", "; ")
	r.Does(paint.TakeKindOut, 0)
	r.Sees("Which one goes?")
	r.Does(paint.TapKind, 0)
	if left := r.Sees("kinds beside: "); strings.Contains(left.Kind, "oled") {
		t.Errorf("the first is still there: %q", left.Kind)
	}

	r.Does(paint.ChangeKind, 0)
	r.Sees("Which one gives way?")
	r.Does(paint.TapKind, 1)
	r.Sees("pick a kind, page -1: Which kind takes the place of ")
	r.Does(atlas.Turn, 0)
	r.Sees("pick a kind, page 0")
	r.Does(paint.PickKind, 0)
	r.Sees("kinds beside: ")
	r.Does(paint.TapKind, 0)
	r.Sees("kind: ")
}

// FR-098: from the page of all the displays the first is asked for; Back with none leads there again.
func TestTheFirstKindIsPicked(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Displays)
	r.Sees("kinds: Displays")
	r.Does(paint.CompareKind, 0)
	r.Sees("pick a kind", "Which kind stands first?")
	r.Does(paint.BackToKinds, 0)
	r.Sees("kinds: Displays")
}
