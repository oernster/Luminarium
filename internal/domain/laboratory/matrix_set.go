package laboratory

import "encoding/hex"

// How far one tap goes: a code of the mixture by one or by CoarseTap of them, a channel of the next
// lamp by MatrixTap, so that each pure hue of the panel is a few taps away.
const (
	CoarseTap = 16
	MatrixTap = 64
)

// NextCode is the code one tap on, n being -1 or 1: the next that is a whole number of taps, else
// the end of the channel.
func NextCode(code uint8, n, tap int) uint8 {
	v := int(code)
	if n < 0 {
		return uint8(ChannelCode.To((v+tap-1)/tap*tap - tap))
	}
	return uint8(ChannelCode.To(v/tap*tap + tap))
}

// Tap is how far one goes in a mixture.
func (s MixingSet) Tap() int {
	if s.Coarse {
		return CoarseTap
	}
	return ChannelCode.Tap
}

// ValueTap is how far one tap changes the value of the lamps in so many bits. It is no power of two
// where it is more than 1, so that the lowest bit changes too.
func ValueTap(bits int) int {
	const parts = 5 // 32 of them make the whole range
	if bits <= parts {
		return 1
	}
	return 1<<(bits-parts) + 1
}

// hues are the pure ones of the panel with white.
var hues = []Colour{
	{Full, 0, 0}, {Full, 128, 0}, {Full, Full, 0}, {0, Full, 0}, {0, Full, Full}, {0, 0, Full}, {128, 0, Full}, {Full, Full, Full},
}

// Hue is the pure hue of the panel nearest to a colour in six hexadecimal digits. How strong the
// colour is does not count: it is first taken up until one of its channels is full. That of a dark
// one is black.
func (c Colour) Hue() string {
	most := int(max(c.Red, c.Green, c.Blue))
	if most == 0 {
		return dark
	}
	square := func(a, b uint8) int {
		by := int(a)*Full/most - int(b)
		return by * by
	}
	var near Colour
	least := -1
	for _, h := range hues {
		if far := square(c.Red, h.Red) + square(c.Green, h.Green) + square(c.Blue, h.Blue); least < 0 || far < least {
			near, least = h, far
		}
	}
	return hex.EncodeToString([]byte{near.Red, near.Green, near.Blue})
}

// Lit is how many lamps of a board give light.
func (p Picture) Lit(b Board) (n int) {
	for row := range b.Down {
		for column := range b.Across {
			if !p.At(b, column, row).Dark() {
				n++
			}
		}
	}
	return n
}

// held is s with the frame, the value and the step within the board and the bits it has.
func (s MatrixSet) held() MatrixSet {
	b, f := s.Board(), s.Frame()
	s.Column, s.Row = min(max(s.Column, 0), b.Across-1), min(max(s.Row, 0), b.Down-1)
	s.Value = min(max(s.Value, 0), f.Highest())
	s.Step = min(max(s.Step, 0), f.Steps()-1)
	return s
}

// Sized is s with the larger board or the smaller; Deep with so many bits, at the same row. What is
// past the end of either stands on its end (FR-072).
func (s MatrixSet) Sized(large bool) MatrixSet {
	s.Large = large
	return s.held()
}

func (s MatrixSet) Deep(bits int) MatrixSet {
	row, bit := s.Frame().Step(s.Step)
	s.Bits = FrameBits.To(bits)
	s.Step = row*s.Bits + min(bit, s.Bits-1)
	return s.held()
}

// Framed is s with the frame round a lamp, the nearest one for a place off the board.
func (s MatrixSet) Framed(column, row int) MatrixSet {
	s.Column, s.Row = column, row
	return s.held()
}

// Stepped is s so many steps on in the frame, Valued so many taps on in the value; both stop at the
// ends.
func (s MatrixSet) Stepped(n int) MatrixSet {
	s.Step += n
	return s.held()
}

func (s MatrixSet) Valued(n int) MatrixSet {
	s.Value += n * ValueTap(s.Bits)
	return s.held()
}

// Put is s with the framed lamp set to the chosen colour. Where a glyph is chosen it is drawn there
// instead and let go, so that the next tap sets a lamp again (FR-081).
func (s MatrixSet) Put() MatrixSet {
	if s.Glyph == 0 {
		return s.Draw(s.Drawn().With(s.Board(), s.Column, s.Row, s.Colour))
	}
	s = s.Draw(s.Drawn().Place(s.Board(), Glyphs[s.Glyph-1], s.Column, s.Row, s.Colour))
	s.Glyph = 0
	return s
}

// Redrawn is s with the drawing, the frame, the colour and the glyph of the first start; Restarted
// with the board, the bits, the value and the step of it. Each leaves the other's (FR-071).
func (s MatrixSet) Redrawn() MatrixSet {
	first := FirstMatrix
	first.Bits, first.Value, first.Step = s.Bits, s.Value, s.Step
	return first.held()
}

func (s MatrixSet) Restarted() MatrixSet {
	s.Large, s.Bits, s.Value, s.Step = FirstMatrix.Large, FirstMatrix.Bits, FirstMatrix.Value, FirstMatrix.Step
	return s.held()
}

// Codes are those of a colour's three channels in their order; Tapped is it with one of them n taps
// on, n being -1 or 1.
func (c Colour) Codes() [3]uint8 { return [3]uint8{c.Red, c.Green, c.Blue} }

func (c Colour) Tapped(channel, n, tap int) Colour {
	codes := c.Codes()
	codes[channel] = NextCode(codes[channel], n, tap)
	return Colour{codes[0], codes[1], codes[2]}
}
