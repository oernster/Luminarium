package application

import (
	"cmp"

	"luminarium/internal/domain/laboratory"
)

// LaboratoryView is a page of this subject. What is kept has its number, so a new one goes at the end.
type LaboratoryView int

const (
	AllExperiments LaboratoryView = iota
	OnePhoton
	GlowingBody
	Refraction
	ThePrism
	Mixing
	TheMatrix
	RowByRow
	RealBoard
	OnASurface
	DisplaySize
	OneSlit
	TwoSlits
	Polarisers
	Fibre
	LEDColour
	Modes
	laboratoryViews
)

// LaboratoryAt is where the reader is among the experiments, with the settings of each.
type LaboratoryAt struct {
	View    LaboratoryView
	Photon  laboratory.PhotonSet
	Body    laboratory.BodySet
	Border  laboratory.BorderSet // with the glass of the prism
	Mixing  laboratory.MixingSet
	Matrix  laboratory.MatrixSet
	Surface laboratory.SurfaceSet
	Size    laboratory.SizeSet
	Slits   laboratory.SlitSet
	Turned  laboratory.PolariserSet
	Fibre   laboratory.FibreSet
	LED     laboratory.LEDSet
	Modes   laboratory.ResonatorSet
}

// mended is at with the first settings in the place of a set that is past a limit or of a glass that
// no prism is drawn of.
func (at LaboratoryAt) mended(glasses []laboratory.Glass) LaboratoryAt {
	if !at.Photon.Holds() {
		at.Photon = laboratory.FirstPhoton
	}
	if !at.Body.Holds() {
		at.Body = laboratory.FirstBody
	}
	if b := at.Border; !b.Holds(len(glasses)) || !glasses[b.Glass].Shows() || !glasses[b.Glass].Offers(laboratory.PrismNanometres).Has(b.Line) {
		at.Border = laboratory.FirstBorder
	}
	// Two colours with no light can be mixed; nothing at all set is no such mixture.
	if at.Mixing == (laboratory.MixingSet{}) {
		at.Mixing = laboratory.FirstMixing
	}
	if !at.Matrix.Holds() {
		at.Matrix = laboratory.FirstMatrix
	}
	if !at.Surface.Holds() {
		at.Surface = laboratory.FirstSurface
	}
	if !at.Size.Holds() {
		at.Size = laboratory.FirstSize
	}
	if !at.Slits.Holds() {
		at.Slits = laboratory.FirstSlits
	}
	if !at.Turned.Holds() {
		at.Turned = laboratory.FirstPolariser
	}
	if !at.Fibre.Holds() {
		at.Fibre = laboratory.FirstFibre
	}
	if !at.LED.Holds() {
		at.LED = laboratory.FirstLED
	}
	if !at.Modes.Holds() {
		at.Modes = laboratory.FirstResonator
	}
	if at.View < 0 || at.View >= laboratoryViews {
		at.View = AllExperiments
	}
	return at
}

// with is at gone to the page from is on with the settings of that experiment alone (FR-009). A page
// that a search found has none: it shows the experiment as it was left.
func (at LaboratoryAt) with(from LaboratoryAt) LaboratoryAt {
	at.View = from.View
	switch from.View {
	case OnePhoton:
		at.Photon = cmp.Or(from.Photon, at.Photon)
	case GlowingBody:
		at.Body = cmp.Or(from.Body, at.Body)
	case Refraction, ThePrism:
		at.Border = cmp.Or(from.Border, at.Border)
	case Mixing:
		at.Mixing = cmp.Or(from.Mixing, at.Mixing)
	case TheMatrix, RowByRow:
		at.Matrix = cmp.Or(from.Matrix, at.Matrix)
	case OnASurface:
		at.Surface = cmp.Or(from.Surface, at.Surface)
	case DisplaySize:
		at.Size = cmp.Or(from.Size, at.Size)
	case OneSlit, TwoSlits:
		at.Slits = cmp.Or(from.Slits, at.Slits)
	case Polarisers:
		at.Turned = cmp.Or(from.Turned, at.Turned)
	case Fibre:
		at.Fibre = cmp.Or(from.Fibre, at.Fibre)
	case LEDColour:
		at.LED = cmp.Or(from.LED, at.LED)
	case Modes:
		at.Modes = cmp.Or(from.Modes, at.Modes)
	}
	return at
}

// takeUp puts the experiments back as they were left when the app was closed.
func (d *Desk) takeUp() {
	kept, err := d.own.Experiments.Read()
	if err != nil {
		d.log.Printf("the experiments: %v", err)
	}
	kept.View = AllExperiments
	d.page.Laboratory = kept.mended(d.Glasses)
}

// Set changes the settings of the experiments and keeps them; every step, tap and Reset of an
// experiment goes through it. One that cannot be kept is logged and stands until the app is
// closed.
func (d *Desk) Set(change func(*LaboratoryAt)) {
	was := d.page.Laboratory
	change(&d.page.Laboratory)
	d.keepIf(was)
}

// keepIf keeps the experiments where they are not as they were.
func (d *Desk) keepIf(was LaboratoryAt) {
	now := d.page.Laboratory
	if now == was {
		return
	}
	if err := d.own.Experiments.Write(now); err != nil {
		d.log.Printf("keeping the experiments: %v", err)
	}
}

// Return shows a bookmark; the settings that one of an experiment has are kept as any others.
func (d *Desk) Return(i int) {
	was := d.page.Laboratory
	d.Desk.Return(i)
	d.keepIf(was)
}
