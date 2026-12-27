package laboratory

import (
	"math"
	"testing"
)

// FR-081: the two boards, a picture on them lamp by lamp and the glyphs, whose edges off the board
// are left out.
func TestAPictureOnABoard(t *testing.T) {
	t.Parallel()
	if SmallBoard.Lamps() != 64 || LargeBoard.Lamps() != 583 {
		t.Errorf("%d and %d lamps", SmallBoard.Lamps(), LargeBoard.Lamps())
	}
	red, blue := Colour{Red: Full}, Colour{Blue: Full}
	p := Picture("").With(SmallBoard, 2, 1, red)
	if p.At(SmallBoard, 2, 1) != red || !p.At(SmallBoard, 1, 1).Dark() || !p.At(SmallBoard, 7, 7).Dark() || !p.At(SmallBoard, 8, 1).Dark() {
		t.Errorf("%q", p)
	}
	if got := p.With(SmallBoard, 2, 1, Colour{}); got != "" {
		t.Errorf("a board with every lamp dark is %q", got)
	}
	if got := p.With(SmallBoard, 0, 8, blue); got != p {
		t.Error("a lamp off the board is set")
	}
	if got := Picture("zzzzzz").At(SmallBoard, 0, 0); !got.Dark() {
		t.Errorf("no colour reads as %v", got)
	}
	placed := Picture("").Place(SmallBoard, Glyphs[0], 6, 0, blue)
	for row := range SmallBoard.Down {
		for column := range SmallBoard.Across {
			lit := column == 6 && row < 7 || column == 7 && row == 6
			if placed.At(SmallBoard, column, row).Dark() == lit {
				t.Errorf("lamp %d, %d of an L half off the board", column, row)
			}
		}
	}
	for _, g := range Glyphs {
		for _, line := range g.Rows {
			if len(line) != len(g.Rows[0]) {
				t.Errorf("%s is not even", g.Name)
			}
		}
		if len(g.Lit()) == 0 {
			t.Errorf("%s has no lamp", g.Name)
		}
	}
}

// FR-082: an ideal matrix row by row and bit by bit.
func TestAFrameRowByRow(t *testing.T) {
	t.Parallel()
	f := Frame{SmallBoard, 8, 200}
	close(t, "the turn of a row", f.Turn(), 625)
	close(t, "its shortest bit", f.Lit(0), 2.45098039215686274)
	close(t, "its longest bit", f.Lit(7), 313.72549019607843)
	close(t, "the mean of 100", f.Mean(100), 0.049019607843137254)
	if row, bit := f.Step(63); f.Steps() != 64 || row != 7 || bit != 7 || f.Duty() != .125 {
		t.Errorf("%d steps, the last %d, %d", f.Steps(), row, bit)
	}
	for bit, want := range []bool{false, false, true, false, false, true, true, false} {
		if f.On(100, bit) != want {
			t.Errorf("bit %d of 100", bit)
		}
	}
	four := Frame{SmallBoard, 4, 200}
	close(t, "of 4 bits the shortest", four.Lit(0), 41.666666666666666)
	close(t, "of 4 bits the mean of 10", four.Mean(10), 0.083333333333333333)
	wide := Frame{LargeBoard, 14, 300}
	close(t, "the turn of 11 rows", wide.Turn(), 303.0303030303030)
	close(t, "the shortest of 14 bits", wide.Lit(0), 0.018496630838715)
	if wide.Steps() != 154 {
		t.Errorf("%d steps", wide.Steps())
	}
}

// FR-083: what is counted from the published driver, clock by clock. The rates are the research's,
// told to the hundredth there.
func TestWhatIsCountedOfTheRealBoard(t *testing.T) {
	t.Parallel()
	c := Count()
	if c.Lit != 16425 || c.Most != 386265 {
		t.Fatalf("%+v", c)
	}
	for clocks, want := range map[int]float64{c.Least: 345.51, c.Most: 323.61} {
		if got := float64(Rate(clocks)); math.Abs(got-want) > .005 {
			t.Errorf("%v frames a second, not %v", got, want)
		}
	}
	if got := c.Share(); math.Abs(got-0.042523) > 5e-7 {
		t.Errorf("the share of one lamp is %v", got)
	}
	// 1 is lit 1 + 3 clocks and 2 is lit 2 + 3, yet 3 is lit 3 + 6 and 4 only 4 + 3.
	if Uneven() == 0 {
		t.Error("no step of the value gives less light")
	}
}

// FR-071, FR-072: a dial stops at its ends and the settings of the first start hold.
func TestTheSettings(t *testing.T) {
	t.Parallel()
	d := TemperatureKelvin
	if d.Go(d.Most, 1) != d.Most || d.Go(d.Least, -1) != d.Least || d.Go(3000, 2) != 3200 || d.In(3000) != 3000 || d.Has(d.Most+1) {
		t.Error("a dial goes past its ends")
	}
	for from, want := range map[int]int{1330: Water, Water: 1340, 1340: 1350, 2500: 2500} {
		if got := NextIndex(from, 1); got != want {
			t.Errorf("up from %d: %d, not %d", from, got, want)
		}
	}
	for from, want := range map[int]int{1340: Water, Water: 1330, 1330: 1320, 1000: 1000} {
		if got := NextIndex(from, -1); got != want {
			t.Errorf("down from %d: %d, not %d", from, got, want)
		}
	}
	const glasses = 3
	for what, holds := range map[string]bool{
		"photon": FirstPhoton.Holds(), "body": FirstBody.Holds(), "border": FirstBorder.Holds(glasses), "matrix": FirstMatrix.Holds(), "surface": FirstSurface.Holds(), "size": FirstSize.Holds(),
	} {
		if !holds {
			t.Errorf("the first settings of the %s do not hold", what)
		}
	}
	for what, holds := range map[string]bool{
		"photon": PhotonSet{}.Holds(), "body": BodySet{}.Holds(), "border": BorderSet{}.Holds(glasses), "matrix": MatrixSet{}.Holds(), "surface": SurfaceSet{}.Holds(), "size": SizeSet{}.Holds(),
		"a picture too large": MatrixSet{Small: FirstMatrix.Wide, Bits: 8}.Holds(), "an index between the stops": BorderSet{From: 1005, Beyond: 1500}.Holds(glasses),
	} {
		if holds {
			t.Errorf("no settings hold for the %s", what)
		}
	}
	small := MatrixSet{Bits: 4}
	if small.Board() != SmallBoard || small.Drawn() != "" || FirstMatrix.Board() != LargeBoard || FirstMatrix.Drawn() != FirstMatrix.Wide {
		t.Error("the wrong board is shown")
	}
	if got := small.Draw("ff0000"); got.Small != "ff0000" || got.Wide != "" {
		t.Errorf("%+v", got)
	}
	if got := FirstMatrix.Draw(""); got.Wide != "" || got.Frame().Second != LargeRate || small.Frame().Second != SmallRate {
		t.Errorf("%+v", got)
	}
}
