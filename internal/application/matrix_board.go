package application

import (
	"fmt"

	"luminarium/internal/domain/laboratory"
)

// MatrixRate is a refresh rate with where it comes from.
type MatrixRate struct{ Head, Rate, Words string }

// MatrixFact is one of the board's: Counted from its code, else read in it.
type MatrixFact struct {
	Counted bool
	Words   string
}

// Mark is the word for which of the two a fact is.
func (f MatrixFact) Mark() string {
	if f.Counted {
		return "Counted"
	}
	return "Read"
}

// MatrixBoard is what the driver of one board on sale does (FR-083): the maker's rate beside the one
// counted, the clocks of the turn of a row, Dark before each bit and Lit for each, then the facts.
// Short is Turn where there is less room; so are the second of each of DarkKey and of LitKey.
type MatrixBoard struct {
	Name, Which     string
	Rates           [2]MatrixRate
	Turn, Short     string
	Dark            int
	Lit             []int
	DarkKey, LitKey [2]string
	Facts           []MatrixFact
	Marks, Leaves   string
}

func matrixBoardOf() MatrixBoard {
	turn, clocks := laboratory.FullTurn(), laboratory.Count()
	number := func(n int) string { return matrixWorth(float64(n)) }
	between := func(clock int) string {
		return fmt.Sprintf("%s to %s", matrixWorth(float64(laboratory.RateAt(clocks.Most, clock))), matrixWorth(float64(laboratory.RateAt(clocks.Least, clock))))
	}
	const million = 1_000_000
	last, highest := laboratory.Planes-1, number(laboratory.HighestValue)
	dim, bright := matrixShare(turn.Dim()), matrixShare(1-turn.Dim())
	return MatrixBoard{
		Name:  "Galactic Unicorn, made by Pimoroni",
		Which: "The first version, with a Pico W: PIM631. This is not the ideal matrix. No board was measured for this page.",
		Rates: [2]MatrixRate{
			{"The maker states", "around 300 a second", "Pictures a second at 14 bits, measured by the maker. Its shop page now tells of the newer version, with a Pico 2 W."},
			{"Counted from the code", between(laboratory.Clock) + " a second", fmt.Sprintf(
				"From all lamps lit to all dark, for this version at %d MHz. At %d MHz, the usual clock of the newer one: %s.",
				laboratory.Clock/million, laboratory.FasterClock/million, between(laboratory.FasterClock))},
		},
		Turn: fmt.Sprintf("The turn of one row, all lamps lit: %s clocks", number(turn.All())), Short: fmt.Sprintf("One row's turn, all lamps lit: %s clocks", number(turn.All())),
		Dark: turn.Dark, Lit: turn.Lit[:],
		DarkKey: [2]string{"dark while bits are pushed in, " + dim, "dark: bits pushed in, " + dim},
		LitKey:  [2]string{fmt.Sprintf("lit, %s: bit 0 the shortest, bit %d the longest", bright, last), fmt.Sprintf("lit, %s: bit 0 to bit %d", bright, last)},
		Facts: []MatrixFact{
			{false, fmt.Sprintf("%d rows of %d lamps, one row lit at a time.", laboratory.Rows, laboratory.Columns)},
			{false, fmt.Sprintf("%d bits for each colour: every bit of a row, then the next row.", laboratory.Planes)},
			{false, fmt.Sprintf("Bit 0 is lit for 1 tick, bit 1 for 2, bit 2 for 4 and so on to %s.", number(1<<last))},
			{false, fmt.Sprintf("The lamps are dark while %d bits are pushed in one by one.", laboratory.Pushed)},
			{false, fmt.Sprintf("A table turns 8 bits into %d: code %d gives %s of %s.", laboratory.Planes, laboratory.MiddleCode, number(laboratory.MiddleGives), highest)},
			{true, fmt.Sprintf("Each bit is lit for %d clocks more than its ticks.", laboratory.Over)},
			{true, fmt.Sprintf("A lamp gives at most %s of steady light. The ideal matrix gives %s.", matrixShare(clocks.Share()), matrixShare(laboratory.Frame{Board: laboratory.LargeBoard}.Duty()))},
			{true, fmt.Sprintf("Because of those %d clocks, %s of %s steps up make a lamp no brighter.", laboratory.Over, number(laboratory.Uneven()), highest)},
		},
		Marks:  "Read: in the published code. Counted: from its steps, one clock to a step.",
		Leaves: "Left out: how bright a lamp is, its colours, its current and which clock a board on sale runs at.",
	}
}
