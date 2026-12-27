package laboratory

import "testing"

// FR-072, FR-080: a tap changes one channel of a colour and leaves the others.
func TestAChannelIsTapped(t *testing.T) {
	t.Parallel()
	c := Colour{Red: 1, Green: 2, Blue: 3}
	for channel, want := range []Colour{{2, 2, 3}, {1, 3, 3}, {1, 2, 4}} {
		if got := c.Tapped(channel, 1, 1); got != want {
			t.Errorf("channel %d: %v, not %v", channel, got, want)
		}
	}
	if got := (Colour{Red: Full}).Tapped(0, 1, CoarseTap).Codes(); got != [3]uint8{Full, 0, 0} {
		t.Errorf("past the end: %v", got)
	}
}
