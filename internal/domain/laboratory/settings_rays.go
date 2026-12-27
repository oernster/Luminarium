package laboratory

// The dials of the slits, the polarisers and the fibre. Lengths of slits count in hundredths of a
// millimetre, which are 1e-5 m each.
var (
	SlitHundredths  = Dial{2, 10, 50, 1, 1e5}
	ApartHundredths = Dial{10, 25, 100, 5, 1e5}
	SlitNanometres  = Dial{400, 500, 700, 10, 1e9}

	TurnDegrees = Dial{0, 60, 180, 5, 1}

	CoreThousandths     = Dial{1440, 1480, 1600, 5, 1000}
	CladdingThousandths = Dial{1400, 1460, 1600, 5, 1000}
	OutsideThousandths  = Dial{1000, 1000, 1400, 5, 1000}
)

// ApartFrom is the dial of the distance between two slits of a width: they do not overlap.
func ApartFrom(width int) Dial {
	d := ApartHundredths
	d.Least = max(d.Least, (width+d.Tap-1)/d.Tap*d.Tap)
	return d
}

type (
	// SlitSet is of one slit and of two: the distance between their middles is kept on the page of
	// one as well.
	SlitSet struct{ Width, Apart, Wavelength int }
	// PolariserSet has Set where it is one at all: no turn is a setting too.
	PolariserSet struct {
		Turn int
		Set  bool
	}
	FibreSet struct{ Core, Cladding, Outside int }
)

// Their settings of the first start.
var (
	FirstSlits     = SlitSet{SlitHundredths.First, ApartHundredths.First, SlitNanometres.First}
	FirstPolariser = PolariserSet{TurnDegrees.First, true}
	FirstFibre     = FibreSet{CoreThousandths.First, CladdingThousandths.First, OutsideThousandths.First}
)

// Holds says that every setting is within its limits.
func (s SlitSet) Holds() bool {
	return SlitHundredths.Has(s.Width) && ApartFrom(s.Width).Has(s.Apart) && SlitNanometres.Has(s.Wavelength)
}

func (s PolariserSet) Holds() bool { return s.Set && TurnDegrees.Has(s.Turn) }

func (s FibreSet) Holds() bool {
	return CoreThousandths.Has(s.Core) && CladdingThousandths.Has(s.Cladding) && OutsideThousandths.Has(s.Outside)
}
