package laboratory

// Dial is a quantity the reader sets, in whole steps of its smallest: the least and the most it
// may be, what it is at the first start, how far one tap goes and how many of the steps make one of
// the unit it is worked in.
type Dial struct {
	Least, First, Most, Tap int
	Per                     float64
}

// To is the nearest setting to v that the dial has: past a limit it is the limit (FR-072).
func (d Dial) To(v int) int { return min(max(v, d.Least), d.Most) }

// Has says that v is within the limits.
func (d Dial) Has(v int) bool { return d.To(v) == v }

// In is a setting in the unit it is worked in.
func (d Dial) In(v int) float64 { return float64(v) / d.Per }

// Go is the setting n taps on.
func (d Dial) Go(v, n int) int { return d.To(v + n*d.Tap) }

// The dials. The name of each has the step it counts in.
var (
	SeenNanometres = Dial{380, 500, 780, 5, 1e9}
	// AxisQuarters is the exponent of ten of a wavelength in metres, in quarters: -12 to 3.
	AxisQuarters = Dial{-48, -25, 12, 1, 4}

	TemperatureKelvin = Dial{300, 3000, 10000, 100, 1}
	LineNanometres    = Dial{100, 550, 10000, 10, 1e9}

	IndexThousandths = Dial{1000, 1000, 2500, 10, 1000}
	BeyondFirst      = 1500 // the index beyond the border at the first start
	ComesDegrees     = Dial{0, 30, 89, 1, 1}

	ChannelCode = Dial{0, 128, Full, 1, 1}
	FrameBits   = Dial{1, 8, Planes, 1, 1}

	IntensityCandela = Dial{10, 100, 1000, 10, 1}
	DistanceHalves   = Dial{1, 4, 20, 1, 2} // of a metre
	TiltDegrees      = Dial{0, 0, 90, 5, 1}

	AcrossPixels       = Dial{50, 1620, 8000, 10, 1}
	DownPixels         = Dial{10, 2160, 8000, 10, 1}
	DiagonalTenths     = Dial{10, 118, 1000, 1, 10} // of an inch
	AwayMillimetres    = Dial{100, 400, 10000, 50, 1e3}
	OpeningMillimetres = Dial{1, 3, 100, 1, 1e3}
	LensNanometres     = Dial{400, 550, 700, 10, 1e9}
	// PrismNanometres is within what the prism glasses were measured over; Glass.Offers holds one to
	// its own range.
	PrismNanometres = Dial{400, 590, 700, 10, 1e9}
)

// Water is a stop of its own among the indices, in thousandths (FR-076).
const Water = 1333

// NextIndex is the index one tap on, n being -1 or 1. The stops are the hundredths with water's
// between two of them.
func NextIndex(v, n int) int {
	d := IndexThousandths
	next := d.Go(v-v%d.Tap, n)
	if v%d.Tap != 0 && n < 0 {
		next = v - v%d.Tap
	}
	if v != Water && (v-Water)*(next-Water) < 0 {
		return Water
	}
	return next
}

// HasIndex says that an index is one of the stops.
func HasIndex(v int) bool {
	return v == Water || IndexThousandths.Has(v) && v%IndexThousandths.Tap == 0
}

// The settings of the experiments, each in the steps of its dial.
type (
	// PhotonSet has a place on the whole axis as well as one in what is seen; Coarse says which of
	// them is worked with.
	PhotonSet struct {
		Seen, Axis int
		Coarse     bool
	}
	BodySet struct{ Temperature, Line int }
	// BorderSet has the glass of the prism by its place in the list; Line is the wavelength read there.
	BorderSet struct{ From, Beyond, Angle, Glass, Line int }
	// MixingSet is Coarse where one tap goes CoarseTap codes on.
	MixingSet struct {
		First, Second Colour
		Coarse        bool
	}
	SurfaceSet struct{ Intensity, Distance, Tilt int }
	SizeSet    struct{ Across, Down, Diagonal, Away, Opening, Wavelength int }
)

// MatrixSet is what is drawn on the boards with where the frame is, the colour that is chosen and
// the glyph, 0 for none. Bits, Step and Value, which every lamp that is drawn has there, are of the
// page that goes row by row.
type MatrixSet struct {
	Large             bool
	Small, Wide       Picture
	Column, Row       int
	Colour            Colour
	Glyph, Bits, Step int
	Value             int
}

// The settings of the first start, which Reset gives back (FR-071).
var (
	FirstPhoton = PhotonSet{Seen: SeenNanometres.First, Axis: AxisQuarters.First}
	FirstBody   = BodySet{TemperatureKelvin.First, LineNanometres.First}
	FirstBorder = BorderSet{From: IndexThousandths.First, Beyond: BeyondFirst, Angle: ComesDegrees.First, Line: PrismNanometres.First}
	FirstMixing = MixingSet{First: Colour{Red: Full}, Second: Colour{Green: Full}}
	FirstMatrix = MatrixSet{
		Large: true, Small: Picture("").Place(SmallBoard, Glyphs[0], 1, 0, Colour{Full, Full, 0}), Wide: firstDrawing(),
		Colour: Colour{Red: Full}, Bits: FrameBits.First, Value: firstValue,
	}
	FirstSurface = SurfaceSet{IntensityCandela.First, DistanceHalves.First, TiltDegrees.First}
	FirstSize    = SizeSet{AcrossPixels.First, DownPixels.First, DiagonalTenths.First, AwayMillimetres.First, OpeningMillimetres.First, LensNanometres.First}
)

// firstValue is what every lamp that is drawn has at the first start of the page row by row.
const firstValue = 100

// The frames in a second that the page row by row takes for each board.
const (
	SmallRate = 200
	LargeRate = 300
)

// Board is the one shown; Drawn what is on it; Frame how it is lit.
func (s MatrixSet) Board() Board {
	if s.Large {
		return LargeBoard
	}
	return SmallBoard
}

func (s MatrixSet) Drawn() Picture {
	if s.Large {
		return s.Wide
	}
	return s.Small
}

func (s MatrixSet) Frame() Frame {
	if s.Large {
		return Frame{LargeBoard, s.Bits, LargeRate}
	}
	return Frame{SmallBoard, s.Bits, SmallRate}
}

// Draw is s with another picture on the board that is shown.
func (s MatrixSet) Draw(p Picture) MatrixSet {
	if s.Large {
		s.Wide = p
	} else {
		s.Small = p
	}
	return s
}

// firstDrawing is what the larger board shows at the first start.
func firstDrawing() (p Picture) {
	const row = 2
	for _, of := range []struct {
		glyph, column int
		in            Colour
	}{
		{3, 3, Colour{Full, Full, 0}}, {0, 14, Colour{Red: Full}}, {1, 21, Colour{Full, 128, 0}},
		{2, 28, Colour{Full, Full, 0}}, {5, 36, Colour{0, Full, Full}}, {8, 45, Colour{128, 0, Full}},
	} {
		p = p.Place(LargeBoard, Glyphs[of.glyph], of.column, row, of.in)
	}
	return p
}

// Holds says that every setting is within its limits. A set with nothing in it does not hold, bar
// one that mixes two colours with no light.
func (s PhotonSet) Holds() bool { return SeenNanometres.Has(s.Seen) && AxisQuarters.Has(s.Axis) }

func (s BodySet) Holds() bool {
	return TemperatureKelvin.Has(s.Temperature) && LineNanometres.Has(s.Line)
}

// Holds is told how many glasses there are.
func (s BorderSet) Holds(glasses int) bool {
	return HasIndex(s.From) && HasIndex(s.Beyond) && ComesDegrees.Has(s.Angle) && PrismNanometres.Has(s.Line) && s.Glass >= 0 && s.Glass < glasses
}

func (s MatrixSet) Holds() bool {
	return s.Small.Holds(SmallBoard) && s.Wide.Holds(LargeBoard) && s.Board().Has(s.Column, s.Row) && s.Glyph >= 0 && s.Glyph <= len(Glyphs) &&
		FrameBits.Has(s.Bits) && s.Step >= 0 && s.Step < s.Frame().Steps() && s.Value >= 0 && s.Value <= s.Frame().Highest()
}

func (s SurfaceSet) Holds() bool {
	return IntensityCandela.Has(s.Intensity) && DistanceHalves.Has(s.Distance) && TiltDegrees.Has(s.Tilt)
}

func (s SizeSet) Holds() bool {
	return AcrossPixels.Has(s.Across) && DownPixels.Has(s.Down) && DiagonalTenths.Has(s.Diagonal) && AwayMillimetres.Has(s.Away) &&
		OpeningMillimetres.Has(s.Opening) && LensNanometres.Has(s.Wavelength)
}
