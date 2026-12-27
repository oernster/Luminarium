package application

import (
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"luminarium/internal/domain/laboratory"
)

// ofTheMatrix reports whether a page of the laboratory is one of the four that belong together:
// mixing, the matrix, row by row and the real board.
func (v LaboratoryView) ofTheMatrix() bool { return slices.Contains(MatrixViews, v) }

// MatrixViews are the four in the order of their buttons.
var MatrixViews = []LaboratoryView{Mixing, TheMatrix, RowByRow, RealBoard}

// OnTheMatrix reports whether such a page is showing.
func (d *Desk) OnTheMatrix() bool {
	return d.page.Subject == Laboratory && d.page.Laboratory.View.ofTheMatrix()
}

// matrixTopic is the desk as those pages use it.
type matrixTopic struct{ laboratoryTopic }

// matrixHeads are the titles of the four; matrixCredits who made what they show.
var (
	matrixHeads = map[LaboratoryView]string{
		Mixing: "Mixing light", TheMatrix: "The matrix", RowByRow: "Row by row", RealBoard: "A real board",
	}
	matrixCredits = map[LaboratoryView]string{
		Mixing: "Formula: W3C, CSS Color Module Level 4, sample code, W3C Software License.", TheMatrix: "An ideal matrix, drawn for Luminarium.",
		RowByRow: "An ideal matrix, counted by Luminarium. It is not a board on sale.", RealBoard: "Code: pimoroni-pico, © 2021 Pimoroni Ltd, MIT. The maker: shop.pimoroni.com. Clocks: pico-sdk.",
	}
)

func (t matrixTopic) Heading() string { return matrixHeads[t.page.Laboratory.View] }
func (t matrixTopic) Called() string  { return t.Heading() }
func (t matrixTopic) Credits() string { return matrixCredits[t.page.Laboratory.View] }

// Basis tells the board, whose facts are read in its driver, from what is worked out (FR-083).
func (t matrixTopic) Basis() string {
	if t.page.Laboratory.View == RealBoard {
		return sourced
	}
	return worked
}

// Enter and Lead go to the page of all the experiments.
func (t matrixTopic) Enter() { t.page.Laboratory.View = AllExperiments }
func (t matrixTopic) Lead()  { t.Enter() }

// MatrixTold is what stands beside a result: its formulas with what their letters are, what it takes
// for granted and what it leaves out (FR-071, FR-086). Panel says what no page can show; it stands
// in the credit where one line holds both, else with what is left out.
type MatrixTold struct {
	Formulas                        []string
	Letters, Granted, Leaves, Panel string
}

// MatrixPage is one of the four. Only what is of View is filled in.
type MatrixPage struct {
	View  LaboratoryView
	Mixed MatrixMixing
	Grid  MatrixGrid
	Turns MatrixTurns
	Board MatrixBoard
	Told  MatrixTold
}

// ThisMatrix is the one showing.
func (d *Desk) ThisMatrix() MatrixPage {
	at := d.page.Laboratory
	of := MatrixPage{View: at.View}
	switch at.View {
	case Mixing:
		of.Mixed, of.Told = matrixMixed(at.Mixing), MatrixTold{
			Formulas: []string{"L = v / 12.92 up to v = 0.04045", "above it L = ((v + 0.055) / 1.055)²·⁴"},
			Letters:  "v code / 255, L share of the channel's full light",
			Granted:  "The codes of sRGB. Light is added as light: the shares are summed, not the codes. More than all the light is cut to 255.",
			Leaves:   "The colour of any real lamp.", Panel: panel,
		}
	case TheMatrix:
		of.Grid, of.Told = matrixGridOf(at.Matrix), MatrixTold{
			Formulas: []string{"lamps = rows × columns"},
			Granted:  "Every lamp is alike. Each is drawn in the panel's pure hue nearest to its three numbers.",
			Leaves:   "The light of a real board.", Panel: panel,
		}
	case RowByRow:
		of.Turns, of.Told = matrixTurnsOf(at.Matrix), MatrixTold{
			Formulas: []string{"duty = 1 / rows", "mean = duty × value / (2ⁿ − 1)"},
			Letters:  "n number of bits; bit b lasts 2ᵇ parts of the turn",
			Granted:  "No time is lost in switching. A lamp is fully on or fully off. The value is an amount of light, not a code of Mixing.",
			Leaves:   "The current a lamp needs, its true light and what a board on sale does.", Panel: panel,
		}
	default:
		of.Board = matrixBoardOf()
	}
	return of
}

// matrixWorth is a result to five digits at most, rounded once from all of them, with no nought at the
// end of a fraction (FR-071).
func matrixWorth(v float64) string {
	const all, digits = 12, 5
	return figures.Plain(figures.Near(v, all).Round(digits).Float(), digits).String()
}

const matrixHundred = 100

// matrixShare is a part of a whole as a percentage.
func matrixShare(part float64) string { return matrixWorth(part*matrixHundred) + "%" }

// MatrixChannels are the names of the three.
var MatrixChannels = [3]string{"Red", "Green", "Blue"}

// matrixLimits stand under every channel (FR-072).
const matrixLimits = "0 to 255"

// MatrixChannel is one channel of a colour: its code between the arrows that change it and the share
// of the light that code stands for, which Share writes out.
type MatrixChannel struct {
	Code  atlas.Stepper
	Light float64
	Share string
}

// matrixChannels are the three of a colour.
func matrixChannels(of laboratory.Colour) (out [3]MatrixChannel) {
	shares := of.Shares()
	for i, code := range of.Codes() {
		out[i] = MatrixChannel{Light: shares[i], Share: matrixShare(shares[i]), Code: atlas.Stepper{
			Label: MatrixChannels[i], Value: matrixWorth(float64(code)), Under: matrixLimits, Less: code > 0, More: code < laboratory.Full,
		}}
	}
	return out
}

// MatrixMark is a place on the curve with its words.
type MatrixMark struct {
	Code  int
	Light float64
	Words string
}

// MatrixMixing is two colours added as light. Cut says that a channel of the sum needs more than all
// of its light; Coarse that one tap goes further. Curve is the light of every code.
type MatrixMixing struct {
	Colours [3][3]MatrixChannel // the first, the second and both together
	Cut     [3]bool
	Coarse  bool
	Curve   []float64
	Marks   []MatrixMark
}

// MatrixTaps are how far one tap may go.
var MatrixTaps = [2]int{1, laboratory.CoarseTap}

func matrixMixed(s laboratory.MixingSet) MatrixMixing {
	sum, _ := s.First.With(s.Second)
	of := MatrixMixing{Colours: [3][3]MatrixChannel{matrixChannels(s.First), matrixChannels(s.Second), matrixChannels(sum)}, Coarse: s.Coarse}
	for i := range of.Cut {
		of.Cut[i] = of.Colours[0][i].Light+of.Colours[1][i].Light > 1
	}
	for code := range laboratory.Full + 1 {
		of.Curve = append(of.Curve, laboratory.Light(uint8(code)))
	}
	middle, half := laboratory.Light(laboratory.MiddleCode), laboratory.Code(matrixHalf)
	of.Marks = []MatrixMark{
		{laboratory.MiddleCode, middle, matrixShare(middle)}, {int(half), laboratory.Light(half), matrixWorth(float64(half)) + ": half the light"},
	}
	return of
}

const matrixHalf = 0.5

// MatrixMix takes a channel of the first colour or of the second n taps on; MatrixTapBy makes one tap go
// further or not.
func (d *Desk) MatrixMix(second bool, channel, n int) {
	d.Set(func(at *LaboratoryAt) {
		of := &at.Mixing.First
		if second {
			of = &at.Mixing.Second
		}
		*of = of.Tapped(channel, n, at.Mixing.Tap())
	})
}

func (d *Desk) MatrixTapBy(coarse bool) { d.Set(func(at *LaboratoryAt) { at.Mixing.Coarse = coarse }) }

// ResetMatrix gives the page showing the settings of the first start. The matrix and row by row
// share the board; either leaves what is of the other alone.
func (d *Desk) ResetMatrix() {
	d.Set(func(at *LaboratoryAt) {
		switch at.View {
		case Mixing:
			at.Mixing = laboratory.FirstMixing
		case TheMatrix:
			at.Matrix = at.Matrix.Redrawn()
		case RowByRow:
			at.Matrix = at.Matrix.Restarted()
		}
	})
}
