package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"

	"luminarium/internal/domain/laboratory"
)

// MatrixBoards are the names of the two boards, the smaller first.
var MatrixBoards = [2]string{matrixSized(laboratory.SmallBoard), matrixSized(laboratory.LargeBoard)}

func matrixSized(b laboratory.Board) string { return fmt.Sprintf("%d × %d", b.Across, b.Down) }

// MatrixGrid is a board with what is drawn on it. Lamps are row by row, each the hue it is drawn in,
// empty for a dark one; Column and Row are the framed one from 0. Glyph is the chosen one from 0, -1
// for none.
type MatrixGrid struct {
	Across, Down int
	Large        bool
	Lamps        []string
	Column, Row  int
	Next         [3]MatrixChannel
	Glyphs       []laboratory.Glyph
	Glyph        int
	Facts        []atlas.Row
}

// matrixLamps are the hues of what is drawn. Where lit is not empty it stands for each that gives light.
func matrixLamps(s laboratory.MatrixSet, lit string) (out []string) {
	b := s.Board()
	for row := range b.Down {
		for column := range b.Across {
			of, hue := s.Drawn().At(b, column, row), ""
			if !of.Dark() {
				if hue = lit; lit == "" {
					hue = of.Hue()
				}
			}
			out = append(out, hue)
		}
	}
	return out
}

func matrixGridOf(s laboratory.MatrixSet) MatrixGrid {
	b, framed := s.Board(), s.Drawn().At(s.Board(), s.Column, s.Row).Codes()
	return MatrixGrid{
		Across: b.Across, Down: b.Down, Large: s.Large, Lamps: matrixLamps(s, ""), Column: s.Column, Row: s.Row,
		Next: matrixChannels(s.Colour), Glyphs: laboratory.Glyphs[:], Glyph: s.Glyph - 1,
		Facts: []atlas.Row{
			{Label: "Lamps in this grid", Note: fmt.Sprintf("%d rows of %d", b.Down, b.Across), Value: matrixWorth(float64(b.Across * b.Down))},
			{Label: "Lamps lit", Value: matrixWorth(float64(s.Drawn().Lit(b)))},
			{Label: "The framed lamp", Value: fmt.Sprintf("column %d, row %d", s.Column+1, s.Row+1)},
			{Label: "Its red, green and blue", Value: fmt.Sprintf("%d, %d, %d", framed[0], framed[1], framed[2])},
		},
	}
}

// onMatrix changes what the two pages with a board share.
func (d *Desk) onMatrix(change func(laboratory.MatrixSet) laboratory.MatrixSet) {
	d.Set(func(at *LaboratoryAt) { at.Matrix = change(at.Matrix) })
}

// TapLamp frames a lamp, counted from 0, then sets it or draws the chosen glyph there. MoveFrame goes
// from lamp to lamp; SetLamp does to the framed one what a tap does (FR-081).
func (d *Desk) TapLamp(column, row int) {
	d.onMatrix(func(s laboratory.MatrixSet) laboratory.MatrixSet { return s.Framed(column, row).Put() })
}

func (d *Desk) MoveFrame(right, down int) {
	d.onMatrix(func(s laboratory.MatrixSet) laboratory.MatrixSet { return s.Framed(s.Column+right, s.Row+down) })
}

func (d *Desk) SetLamp() { d.onMatrix(laboratory.MatrixSet.Put) }

// ColourNext takes a channel of the next lamp n taps on. PickGlyph chooses the glyph of a button; the
// chosen one again lets it go. ClearGrid leaves every lamp of the board dark. SizeGrid shows the
// larger board or the smaller, each with its own drawing.
func (d *Desk) ColourNext(channel, n int) {
	d.onMatrix(func(s laboratory.MatrixSet) laboratory.MatrixSet {
		s.Colour = s.Colour.Tapped(channel, n, laboratory.MatrixTap)
		return s
	})
}

func (d *Desk) PickGlyph(i int) {
	d.onMatrix(func(s laboratory.MatrixSet) laboratory.MatrixSet {
		if s.Glyph == i+1 {
			i = -1
		}
		s.Glyph = i + 1
		return s
	})
}

func (d *Desk) ClearGrid() {
	d.onMatrix(func(s laboratory.MatrixSet) laboratory.MatrixSet { return s.Draw("") })
}

func (d *Desk) SizeGrid(large bool) {
	d.onMatrix(func(s laboratory.MatrixSet) laboratory.MatrixSet { return s.Sized(large) })
}

// MatrixBit is one of a value: Parts is how long it lasts in the parts of the turn of a row.
type MatrixBit struct {
	Name  string
	Parts int
	On    bool
}

// MatrixTurns is one step of a frame (FR-082). Row and Bit are from 0; Lit says that the lamps drawn
// in that row give light at this step. Sum is the value as its bits make it up; Total is what it
// comes to, for where that does not fit.
type MatrixTurns struct {
	Across, Down          int
	Large                 bool
	Lamps                 []string
	Row, Bit              int
	Lit                   bool
	Step, Here            string
	Less, More            bool
	Bits, Value           atlas.Stepper
	Facts                 []atlas.Row
	Turn, Whole           string // over the turn of the row and over the frame
	Of                    []MatrixBit
	Sum, Total, Each, Own string
}

// matrixYellow is the colour of a lamp that is lit on this page: it is told by the form too.
const matrixYellow = "ffff00"

func matrixTurnsOf(s laboratory.MatrixSet) MatrixTurns {
	f := s.Frame()
	row, bit := f.Step(s.Step)
	of := MatrixTurns{
		Across: f.Across, Down: f.Down, Large: s.Large, Lamps: matrixLamps(s, matrixYellow), Row: row, Bit: bit, Lit: f.On(s.Value, bit),
		Step: fmt.Sprintf("Step %d of %d", s.Step+1, f.Steps()), Here: fmt.Sprintf("row %d, bit %d", row+1, bit), Less: s.Step > 0, More: s.Step < f.Steps()-1,
		Bits: atlas.Stepper{
			Label: "Bits", Value: matrixWorth(float64(s.Bits)), Under: fmt.Sprintf("%d to %d", laboratory.FrameBits.Least, laboratory.FrameBits.Most),
			Less: s.Bits > laboratory.FrameBits.Least, More: s.Bits < laboratory.FrameBits.Most,
		},
		Value: atlas.Stepper{Label: "Value of the lamps", Value: matrixWorth(float64(s.Value)), Under: "0 to " + matrixWorth(float64(f.Highest())), Less: s.Value > 0, More: s.Value < f.Highest()},
		Turn:  fmt.Sprintf("The turn of row %d: the value %s in %s, each as wide as it lasts", row+1, matrixWorth(float64(s.Value)), atlas.HowMany(s.Bits, "bit")),
		Whole: fmt.Sprintf("The frame: %d turns of %s", f.Down, atlas.HowMany(s.Bits, "step")),
		Total: "together " + matrixWorth(float64(s.Value)), Each: "Each tap shows one step.", Own: "Nothing moves by itself.",
	}
	var on []string
	for b := range s.Bits {
		if f.On(s.Value, b) {
			on = append(on, matrixWorth(float64(int(1)<<b)))
		}
		of.Of = append(of.Of, MatrixBit{Name: fmt.Sprintf("bit %d", b), Parts: 1 << b, On: f.On(s.Value, b)})
	}
	if of.Sum = of.Total; len(on) > 1 {
		of.Sum = strings.Join(on, " + ") + " = " + matrixWorth(float64(s.Value))
	}
	state := "is lit"
	if !of.Lit {
		state = "is dark"
	}
	of.Facts = []atlas.Row{
		{Label: "Duty", Note: "share of the time a row is lit", Value: fmt.Sprintf("1/%d = %s", f.Down, matrixShare(f.Duty()))},
		{Label: fmt.Sprintf("Bit %d %s", bit, state), Note: fmt.Sprintf("%s of %s of the turn", matrixWorth(float64(of.Of[bit].Parts)), atlas.HowMany(f.Highest(), "part")), Value: matrixWorth(float64(f.Lit(bit))) + " µs"},
		{Label: "Turn of one row", Note: fmt.Sprintf("at %d frames a second", f.Second), Value: matrixWorth(float64(f.Turn())) + " µs"},
		{Label: "Mean light of a lamp", Note: "of its full light", Value: matrixShare(f.Mean(s.Value))},
	}
	return of
}

// StepFrame goes n steps through the frame; DeepenFrame gives the lamps n bits more; ValueLamps takes
// their value n taps on. Each stops at its limits (FR-072).
func (d *Desk) StepFrame(n int) {
	d.onMatrix(func(s laboratory.MatrixSet) laboratory.MatrixSet { return s.Stepped(n) })
}

func (d *Desk) DeepenFrame(n int) {
	d.onMatrix(func(s laboratory.MatrixSet) laboratory.MatrixSet { return s.Deep(s.Bits + n) })
}

func (d *Desk) ValueLamps(n int) {
	d.onMatrix(func(s laboratory.MatrixSet) laboratory.MatrixSet { return s.Valued(n) })
}
