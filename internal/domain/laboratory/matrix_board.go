package laboratory

// What else is read of the board of the last page (FR-083): how many bits are pushed in for one
// plane of a row, the clocks a plane is lit for beside its ticks and what the driver's table makes of
// the code in the middle. FasterClock is the usual one of the chip on the newer version.
const (
	Pushed      = 3 * Columns
	Over        = over
	MiddleCode  = 128
	MiddleGives = 3596
	FasterClock = 150_000_000
)

// HighestValue is the largest that a lamp of the board can be given.
const HighestValue = 1<<Planes - 1

// RowTurn is what one row of the board takes in clocks with every lamp lit: Dark before each plane,
// Lit for each of them.
type RowTurn struct {
	Dark int
	Lit  [Planes]int
}

// FullTurn goes through the program for one row.
func FullTurn() (of RowTurn) {
	of.Dark = push + ones + rest
	for plane := range of.Lit {
		of.Lit[plane] = 1<<plane + over
	}
	return of
}

// All is how many clocks it is; Dim the share of them that the row is dark for.
func (t RowTurn) All() int {
	n := Planes * t.Dark
	for _, lit := range t.Lit {
		n += lit
	}
	return n
}

func (t RowTurn) Dim() float64 { return float64(Planes*t.Dark) / float64(t.All()) }

// RateAt is Rate at another clock.
func RateAt(clocks, clock int) Hertz { return Hertz(float64(clock) / float64(clocks)) }
