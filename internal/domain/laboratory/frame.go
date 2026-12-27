package laboratory

import "math/bits"

// Frame is one picture of an ideal matrix, whose rows are lit in turn and each bit by bit, the
// higher the longer. No time is lost between them (FR-082).
type Frame struct {
	Board
	Bits   int // bit planes for each row
	Second int // frames in a second, assumed
}

// Steps is how many there are in a frame; Step the row and the bit of one, both from 0, the lowest
// bit first.
func (f Frame) Steps() int { return f.Down * f.Bits }

func (f Frame) Step(n int) (row, bit int) { return n / f.Bits, n % f.Bits }

// Duty is the share of the time a row is lit.
func (f Frame) Duty() float64 { return 1 / float64(f.Down) }

// Highest is the largest value a lamp can be given.
func (f Frame) Highest() int { return 1<<f.Bits - 1 }

// Turn is how long one row has; Lit how long a bit of it is lit.
func (f Frame) Turn() Microseconds {
	const second = 1e6
	return Microseconds(second / float64(f.Second) / float64(f.Down))
}

func (f Frame) Lit(bit int) Microseconds {
	parts := 1 << bit
	return f.Turn() * Microseconds(parts) / Microseconds(f.Highest())
}

// On says that a lamp of a value is lit in a bit.
func (f Frame) On(value, bit int) bool { return value>>bit&1 == 1 }

// Mean is the light of a value over a whole frame, as a share of a lamp lit all the time.
func (f Frame) Mean(value int) float64 { return f.Duty() * float64(value) / float64(f.Highest()) }

// What is read in the driver Pimoroni publishes for its Galactic Unicorn (FR-083). No board was
// measured.
const (
	Columns = 53
	Rows    = 11
	Planes  = 14
	// Clock is the one assumed of its chip, in hertz.
	Clock = 125_000_000
)

// The clocks of the driver's program, counted step by step: to push the three bits of a lamp and go
// round takes 22 and one more for each bit that is 1. The rest of a plane is 2 to begin, 1 to drop
// the spare bytes, 6 to take the bits over and 1 to end; it is lit for its ticks and 3 more.
const (
	push = 22 * Columns
	ones = 3 * Columns
	rest = 2 + 1 + 6 + 1
	over = 3
)

// Counted is what follows from the program for one frame.
type Counted struct {
	Least, Most int // clocks a frame takes, every lamp dark and every lamp full
	Lit         int // clocks one lamp at full is lit in a frame
}

// Count goes through one frame of the program.
func Count() (of Counted) {
	lit := 0
	for plane := range Planes {
		lit += 1<<plane + over
	}
	dark := Planes * (push + rest)
	return Counted{Least: Rows * (dark + lit), Most: Rows * (dark + Planes*ones + lit), Lit: lit}
}

// Rate is how many frames of so many clocks go into a second at Clock.
func Rate(clocks int) Hertz { return Hertz(float64(Clock) / float64(clocks)) }

// Share is the most light one lamp can give, as a share of one lit all the time.
func (c Counted) Share() float64 { return float64(c.Lit) / float64(c.Most) }

// Uneven is how many steps of the 14 bit value give no more light than the one before: the 3
// clocks more that each plane is lit weigh most in the lowest ones.
func Uneven() (n int) {
	lit := func(value int) int { return value + over*bits.OnesCount(uint(value)) }
	for v := range 1<<Planes - 1 {
		if lit(v+1) <= lit(v) {
			n++
		}
	}
	return n
}
