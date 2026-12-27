package lasers

import (
	"testing"

	"luminarium/internal/domain/spectrum"
)

// FR-037: light outside 380 to 780 nm is called unseen on its page; a family with no figure is not.
func TestTheLineOnHarm(t *testing.T) {
	t.Parallel()
	at := func(m ...spectrum.Axis) []spectrum.Axis { return m }
	l := New([]Family{
		{ID: "ruby", Lies: at(spectrum.Axis{From: 694.3e-9, To: 694.3e-9})}, {ID: "co2", Lies: at(spectrum.Axis{From: 9.6e-6, To: 9.6e-6})},
		{ID: "wide", Lies: at(spectrum.Axis{From: 650e-9, To: 1300e-9})}, {ID: "diode"},
	}, []Talk{{ID: Safety}})
	for id, want := range map[string]string{"ruby": HarmSeen, "co2": HarmUnseen, "wide": HarmSeen, "diode": HarmSeen} {
		if got := l.One(id).Harm(); got != want {
			t.Errorf("%s: %s", id, got)
		}
	}
	if got := l.Within(spectrum.Seen); len(got) != 2 || got[0].ID != "ruby" || l.Talk.One(Safety) == nil {
		t.Errorf("%d families are seen", len(got))
	}
}
