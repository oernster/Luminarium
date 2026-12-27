package laboratory

import (
	"math"
	"testing"
)

// FR-072, FR-080: a tap goes to the next code that is a whole number of taps and stops at the ends.
func TestATapOnAChannel(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		from   uint8
		n, tap int
		want   uint8
	}{
		{127, 1, 1, 128}, {128, -1, 1, 127}, {0, -1, 1, 0}, {255, 1, 1, 255},
		{128, 1, CoarseTap, 144}, {130, -1, CoarseTap, 128}, {240, 1, CoarseTap, 255}, {255, -1, CoarseTap, 240}, {0, -1, CoarseTap, 0},
		{0, 1, MatrixTap, 64}, {192, 1, MatrixTap, 255}, {255, -1, MatrixTap, 192}, {128, -1, MatrixTap, 64},
	} {
		if got := NextCode(c.from, c.n, c.tap); got != c.want {
			t.Errorf("%d by %d of %d: %d, not %d", c.from, c.n, c.tap, got, c.want)
		}
	}
	if (MixingSet{}).Tap() != 1 || (MixingSet{Coarse: true}).Tap() != CoarseTap {
		t.Error("a mixture has the wrong tap")
	}
}

// FR-081: a lamp is drawn in the pure hue nearest to its three numbers, however weak it is.
func TestTheHueOfALamp(t *testing.T) {
	t.Parallel()
	for of, want := range map[Colour]string{
		{}: "000000", {Red: 1}: "ff0000", {255, 128, 0}: "ff8000", {255, 200, 0}: "ffff00", {0, 192, 0}: "00ff00", {0, 64, 64}: "00ffff",
		{0, 0, 255}: "0000ff", {128, 0, 255}: "8000ff", {64, 64, 64}: "ffffff", {128, 64, 0}: "ff8000",
	} {
		if got := of.Hue(); got != want {
			t.Errorf("%v is %s, not %s", of, got, want)
		}
	}
	if n := FirstMatrix.Wide.Lit(LargeBoard); n != 98 {
		t.Errorf("%d lamps of the first drawing are lit", n)
	}
}

// FR-081: the frame stays on the board, the button sets its lamp and a glyph is placed once.
func TestSettingALamp(t *testing.T) {
	t.Parallel()
	s := FirstMatrix.Framed(-3, 99)
	if s.Column != 0 || s.Row != Rows-1 {
		t.Errorf("the frame is at %d, %d", s.Column, s.Row)
	}
	s.Colour = Colour{Blue: Full}
	if s = s.Put(); s.Drawn().At(LargeBoard, 0, Rows-1) != s.Colour {
		t.Error("the lamp is not set")
	}
	s = s.Framed(20, 0)
	before := s.Drawn().Lit(LargeBoard)
	s.Glyph = 1
	s = s.Put()
	if s.Glyph != 0 || s.Drawn().At(LargeBoard, 20, 6) != s.Colour || s.Drawn().Lit(LargeBoard) <= before {
		t.Errorf("no glyph is placed: %d", s.Glyph)
	}
}

// FR-072, FR-082: another board or other bits keep the row and the bit where they have them; every
// setting stays within its limits, whatever the reader taps.
func TestTheSettingsOfTheFrameHold(t *testing.T) {
	t.Parallel()
	s := FirstMatrix.Framed(Columns-1, Rows-1)
	s.Step = s.Frame().Steps() - 1
	if s = s.Sized(false); s.Column != 7 || s.Row != 7 || s.Step != 63 || !s.Holds() {
		t.Errorf("on the smaller board: %d, %d, step %d", s.Column, s.Row, s.Step)
	}
	s.Step = 53
	if row, bit := s.Deep(9).Frame().Step(s.Deep(9).Step); row != 6 || bit != 5 {
		t.Errorf("in 9 bits: row %d, bit %d", row, bit)
	}
	if few := s.Deep(0); few.Bits != 1 || few.Value != 1 || few.Step != 6 || !few.Holds() {
		t.Errorf("in as few bits as there may be: %+v", few)
	}
	if s.Stepped(99).Step != 63 || s.Stepped(-99).Step != 0 || s.Stepped(1).Step != 54 {
		t.Error("a step leaves the frame")
	}
	for bits, tap := range map[int]int{1: 1, 5: 1, 6: 3, 8: 9, 14: 513} {
		if ValueTap(bits) != tap {
			t.Errorf("a tap of %d in %d bits", ValueTap(bits), bits)
		}
	}
	if up, down := s.Valued(1), s.Valued(-99); up.Value != 109 || down.Value != 0 || s.Valued(99).Value != 255 {
		t.Errorf("the value goes to %d and to %d", up.Value, down.Value)
	}
	s.Value = 256
	if s.Holds() {
		t.Error("a value past its bits holds")
	}
}

// FR-071: Reset gives a page the settings of the first start and leaves those of the other page.
func TestResettingOneOfTheTwo(t *testing.T) {
	t.Parallel()
	mine := MatrixSet{Small: "ff0000", Colour: Colour{Blue: 9}, Glyph: 2, Bits: 3, Value: 6, Step: 4}
	if got := mine.Redrawn(); got.Wide != FirstMatrix.Wide || got.Small != FirstMatrix.Small || got.Glyph != 0 || !got.Large || got.Bits != 3 || got.Value != 6 || got.Step != 4 {
		t.Errorf("%+v", got)
	}
	if got := mine.Restarted(); got.Small != "ff0000" || got.Glyph != 2 || !got.Large || got.Bits != 8 || got.Value != FirstMatrix.Value || got.Step != 0 {
		t.Errorf("%+v", got)
	}
}

// FR-083: the turn of one row clock by clock, as the research counted it.
func TestTheTurnOfARow(t *testing.T) {
	t.Parallel()
	turn := FullTurn()
	if turn.All() != 35115 || turn.All()*Rows != Count().Most || turn.Lit[13] != 8195 || Pushed != 159 || HighestValue != 16383 {
		t.Errorf("%+v is %d clocks", turn, turn.All())
	}
	if got := turn.Dim(); math.Abs(got-.53225) > 5e-6 {
		t.Errorf("it is dark for %v", got)
	}
	for clocks, want := range map[int]float64{Count().Most: 388.33, Count().Least: 414.62} {
		if got := float64(RateAt(clocks, FasterClock)); math.Abs(got-want) > .005 {
			t.Errorf("%v frames a second, not %v", got, want)
		}
	}
}
