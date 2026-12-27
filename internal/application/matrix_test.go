package application_test

import (
	"strings"
	"testing"

	. "luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
)

// FR-071, FR-086: each page with a result has its formula, what it takes for granted and what it leaves
// out; the words over it say that it was worked out.
func TestTheMatrixPagesSayWhatTheyRestOn(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, v := range MatrixViews {
		d.SeeExperiment(v)
		of, h := d.ThisMatrix(), d.Head()
		same(t, "its view", of.View, v)
		same(t, "on them", d.OnTheMatrix(), true)
		same(t, "its credit", h.Credit != "", true)
		d.Keep()
		rows, _ := d.Bookmarks()
		same(t, "its bookmark", rows[0].Name, h.Title)
		if v == RealBoard {
			same(t, "the board's word", h.Kind, "Sources")
			same(t, "it leaves out", of.Board.Leaves != "", true)
			continue
		}
		same(t, "its word", h.Kind, "Worked out")
		same(t, "a formula", len(of.Told.Formulas) > 0 && of.Told.Granted != "" && of.Told.Leaves != "" && of.Told.Panel != "", true)
	}
	d.First()
	same(t, "they lead to all the experiments", d.Page().Laboratory.View, AllExperiments)
	same(t, "off them", d.OnTheMatrix(), false)
}

// FR-080: code 188 is half the light and code 128 is 21.586% of it; two colours are added as light.
func TestMixing(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(Mixing)
	of := d.ThisMatrix().Mixed
	same(t, "half the light", of.Marks[1].Words, "188: half the light")
	same(t, "the code", of.Marks[1].Code, 188)
	same(t, "the middle code", of.Marks[0].Words, "21.586%")
	same(t, "the curve", len(of.Curve), laboratory.Full+1)
	d.Set(func(at *LaboratoryAt) {
		at.Mixing = laboratory.MixingSet{First: laboratory.Colour{Red: 188, Green: 128}, Second: laboratory.Colour{Red: 188, Blue: 255}}
	})
	of = d.ThisMatrix().Mixed
	same(t, "two halves are all of it", of.Colours[2][0].Code.Value, "255")
	same(t, "and more", of.Cut, [3]bool{true, false, false})
	same(t, "green alone", of.Colours[2][1].Share, "21.586%")

	first := of.Colours[0][1].Code
	same(t, "the limits are beside it", first.Under, "0 to 255")
	d.MatrixMix(false, 1, 1)
	same(t, "one tap", d.ThisMatrix().Mixed.Colours[0][1].Code.Value, "129")
	d.MatrixTapBy(true)
	d.MatrixMix(true, 1, 1)
	same(t, "a longer one", d.ThisMatrix().Mixed.Colours[1][1].Code.Value, "16")
	d.MatrixMix(true, 2, 1)
	blue := d.ThisMatrix().Mixed.Colours[1][2].Code
	same(t, "it stays at the limit", blue.Value, "255")
	same(t, "and says so", blue.More, false)
	d.ResetMatrix()
	same(t, "after Reset", d.Page().Laboratory.Mixing, laboratory.FirstMixing)
}

// FR-081: 583 lamps; a tap frames a lamp and sets it, the arrows go from lamp to lamp, the button sets
// the framed one; a glyph goes where it is put; all of it is there after a restart.
func TestTheMatrix(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(TheMatrix)
	grid := func() MatrixGrid { return d.ThisMatrix().Grid }
	at := func(column, row int) string { return grid().Lamps[row*grid().Across+column] }
	same(t, "the lamps", len(grid().Lamps), 583)
	same(t, "said", grid().Facts[0].Value, "583")
	d.ClearGrid()
	same(t, "all dark", grid().Facts[1].Value, "0")
	d.TapLamp(52, 10)
	same(t, "the lamp tapped", at(52, 10) != "", true)
	same(t, "it is framed", grid().Facts[2].Value, "column 53, row 11")
	d.MoveFrame(1, 1)
	same(t, "the frame stays on the board", grid().Column == 52 && grid().Row == 10, true)
	d.MoveFrame(-1, -1)
	same(t, "moving sets nothing", at(51, 9), "")
	d.SetLamp()
	same(t, "the button sets it", at(51, 9), at(52, 10))
	same(t, "two are lit", grid().Facts[1].Value, "2")

	for channel := range MatrixChannels {
		for range 4 {
			d.ColourNext(channel, -1)
		}
	}
	d.ColourNext(2, 1)
	d.SetLamp()
	same(t, "the next colour", grid().Facts[3].Value, "0, 0, 64")
	same(t, "in the panel's pure hue", at(51, 9), "0000ff")

	d.PickGlyph(3)
	same(t, "the glyph chosen", grid().Glyph, 3)
	d.PickGlyph(3)
	same(t, "let go", grid().Glyph, -1)
	d.ClearGrid()
	d.PickGlyph(0)
	d.TapLamp(20, 5)
	same(t, "a glyph lights more than one", grid().Facts[1].Value != "1" && grid().Facts[1].Value != "0", true)
	same(t, "and is let go", grid().Glyph, -1)
	again := reopened(d.own)
	again.SeeExperiment(TheMatrix)
	same(t, "after a restart", strings.Join(again.ThisMatrix().Grid.Lamps, ","), strings.Join(grid().Lamps, ","))

	large := strings.Join(grid().Lamps, ",")
	d.SizeGrid(false)
	same(t, "the smaller board", grid().Facts[0].Value, "64")
	d.SizeGrid(true)
	same(t, "each has its own drawing", strings.Join(grid().Lamps, ","), large)
	d.ResetMatrix()
	same(t, "after Reset", d.Page().Laboratory.Matrix.Large, laboratory.FirstMatrix.Large)
	same(t, "the first drawing", grid().Facts[1].Value, "98")
}

// FR-082: one step a tap through 8 rows of 8 bits; the duty is 1/8; each setting stops at its limits.
func TestRowByRow(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(RowByRow)
	turns := func() MatrixTurns { return d.ThisMatrix().Turns }
	d.SizeGrid(false)
	of := turns()
	same(t, "the step", of.Step, "Step 1 of 64")
	same(t, "there is none before", of.Less, false)
	same(t, "where", of.Here, "row 1, bit 0")
	same(t, "the duty", of.Facts[0].Value, "1/8 = 12.5%")
	same(t, "bit 0 of 100", of.Lit, false)
	same(t, "said", of.Facts[1].Label, "Bit 0 is dark")
	d.StepFrame(2)
	same(t, "two on", turns().Here, "row 1, bit 2")
	same(t, "bit 2 of 100", turns().Facts[1].Label, "Bit 2 is lit")
	same(t, "the value from its bits", turns().Sum, "4 + 32 + 64 = 100")
	d.StepFrame(100)
	same(t, "the last step", turns().Step, "Step 64 of 64")
	same(t, "there is none after", turns().More, false)
	d.ValueLamps(-100)
	same(t, "no light", turns().Facts[3].Value, "0%")
	same(t, "no bits to add", turns().Sum, "together 0")
	d.ValueLamps(100)
	same(t, "the highest value", turns().Value.Value, "255")
	same(t, "all of its row's time", turns().Facts[3].Value, "12.5%")
	d.DeepenFrame(100)
	same(t, "the most bits", turns().Bits.Value, "14")
	same(t, "no more", turns().Bits.More, false)
	d.DeepenFrame(-100)
	same(t, "the fewest", turns().Bits.Value, "1")
	same(t, "no fewer", turns().Bits.Less, false)
	d.ResetMatrix()
	same(t, "after Reset", d.Page().Laboratory.Matrix, laboratory.FirstMatrix)
}

// FR-083: the maker's rate stands beside the one counted; every fact is marked as read or as counted, the
// version is named and none was measured; there is nothing to reset.
func TestTheRealBoard(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeExperiment(RealBoard)
	of := d.ThisMatrix().Board
	same(t, "the maker's rate", of.Rates[0].Rate, "around 300 a second")
	same(t, "the counted one", of.Rates[1].Rate, "323.61 to 345.51 a second")
	same(t, "the version", strings.Contains(of.Which, "PIM631") && strings.Contains(of.Which, "No board was measured"), true)
	marks := map[string]int{}
	for _, f := range of.Facts {
		marks[f.Mark()]++
	}
	same(t, "read", marks["Read"], 5)
	same(t, "counted", marks["Counted"], 3)
	before := d.Page()
	d.ResetMatrix()
	same(t, "nothing to reset", d.Page(), before)
}
