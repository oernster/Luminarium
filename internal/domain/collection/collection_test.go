package collection

import "testing"

// FR-022, FR-040, FR-053: objects are found by their kind, their maker and their century; the year
// 1900 is of the 20th.
func TestTheCollection(t *testing.T) {
	t.Parallel()
	l := New([]Family{{ID: "filaments"}}, []Object{
		{ID: "lamp", Kind: "oil-lamp", Year: -200, Dated: true}, {ID: "bulb", Kind: "carbon-filament", Year: 1900, Dated: true, Makers: []string{"edison"}}, {ID: "other"},
	})
	if got := l.OfKind("oil-lamp"); len(got) != 1 || got[0].ID != "lamp" {
		t.Errorf("%d oil lamps", len(got))
	}
	if got := l.By("edison"); len(got) != 1 || got[0].ID != "bulb" {
		t.Errorf("%d by Edison", len(got))
	}
	for id, want := range map[string]string{"lamp": "BC", "bulb": "20th", "other": Undated} {
		if got := l.Objects.One(id).Century(); got != want {
			t.Errorf("%s is of the %s", id, got)
		}
	}
	if l.Families.One("filaments") == nil {
		t.Error("a family is lost")
	}
}
