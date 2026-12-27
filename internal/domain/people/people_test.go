package people

import "testing"

// FR-053: the people stand apart from the houses.
func TestThePeople(t *testing.T) {
	t.Parallel()
	l := New([]Person{{ID: "swan"}, {ID: "ediswan", House: true}})
	if got := l.Houses(true); len(got) != 1 || got[0].ID != "ediswan" || len(l.Houses(false)) != 1 {
		t.Errorf("%d houses", len(got))
	}
}

// A photograph's key tells what it is of from an object, whose key is its ID.
func TestTheKeyOfAPhotograph(t *testing.T) {
	t.Parallel()
	if got := (&Person{ID: "a"}).Photograph(); got != "portrait-a" {
		t.Errorf("%q", got)
	}
}
