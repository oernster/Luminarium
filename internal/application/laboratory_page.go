package application

import (
	"fmt"
	"math"
	"slices"

	"remarkablepro-common/application/atlas"

	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/spectrum"
)

// experiment is one of those that are listed: the page it opens on, the name that a principle gives
// it and what it answers.
type experiment struct {
	id   string
	view LaboratoryView
	asks string
}

// experiments are they in the order they are listed (FR-070).
var experiments = []experiment{
	{"photon", OnePhoton, "What does one photon carry?"},
	{"body", GlowingBody, "What does a hot black body give off?"},
	{"refraction", Refraction, "How far does light turn at a border?"},
	{"matrix", TheMatrix, "How do lamps show a picture?"},
	{"surface", OnASurface, "How much light falls on a surface?"},
	{"size", DisplaySize, "How small is one pixel?"},
	{"slits", OneSlit, "What does light do behind a slit?"},
	{"polarisers", Polarisers, "How much gets past two sheets?"},
	{"fibre", Fibre, "What light does it keep in?"},
	{"led", LEDColour, "What light goes with a band gap?"},
	{"resonator", Modes, "How far apart do its modes lie?"},
}

// Card is an experiment on the page of them all.
type Card struct {
	View       LaboratoryView
	Name, Asks string
}

// Explained is what stands behind an experiment: its formulas with their letters, what they take
// for granted and what the page leaves out (FR-071, FR-086). Panel is what no page can show, where
// it belongs beside this one; it stands with the credit where one line holds both.
type Explained struct {
	Formulas                        []string
	Letters, Granted, Leaves, Panel string
}

// LaboratoryPage is a page of the subject: the experiments to choose from or one of them with its
// settings, its results, its chart and its drawing, which is the one of its View.
type LaboratoryPage struct {
	View     LaboratoryView
	Cards    []Card
	Many     string // how many they are
	Each     string // what is true of each of them
	Settings []Setting
	Rows     []atlas.Row
	Remark   string // what is to be known beside the results, empty for none
	Chart    Chart
	Told     Explained
	Beside   []LaboratoryView // where its buttons lead; one of them may be the page itself
	Onward   string           // the button to a page of another subject, empty for none

	Tiles   CardDrawings
	Photon  PhotonDrawing
	Body    BodyDrawing
	Border  BorderDrawing
	Prism   PrismDrawing
	Surface SurfaceDrawing
	Size    SizeDrawing

	Slits      SlitsDrawing
	Polarisers PolarisersDrawing
	Fibre      FibreDrawing
	LED        LEDDrawing
	Resonator  ResonatorDrawing
}

// CardDrawings are what the small drawings of the cards are made of.
type CardDrawings struct {
	Hues   []spectrum.Hue
	Photon laboratory.Metres
	Body   BodyDrawing
	Glow   []Curve
	Border laboratory.Border
	Glyphs []laboratory.Glyph
	Slits  []Curve // two slits over one
	Reach  float64 // how far those go to each side
	Turn   laboratory.Degrees
	LED    LEDDrawing
	Halves []int // of the waves in a resonator
}

// What the small drawings show, as the approved ones have it.
const (
	cardPhoton = 500 * laboratory.Nanometre
	cardBody   = laboratory.Kelvin(6000)
	cardCooler = laboratory.Kelvin(4500)
	cardReach  = 2400 // nanometres
	cardGlyphs = 3
	cardAside  = 1.0 // degrees
	cardTurn   = laboratory.Degrees(60)
	cardGap    = 2. // electronvolts
	cardMost   = 3. // where the scale of it ends
)

var (
	cardBorder = laboratory.Border{From: 1, Beyond: 1.5, Angle: 50}
	cardSlits  = laboratory.Slits{Width: laboratory.Millimetre / 10, Apart: laboratory.Millimetre / 4, Wavelength: 500 * laboratory.Nanometre}
)

// TheLaboratory is the page showing.
func (d *Desk) TheLaboratory() LaboratoryPage {
	at := d.page.Laboratory
	of := LaboratoryPage{View: at.View, Beside: ofLaboratories[at.View].beside, Onward: ofLaboratories[at.View].onward.name}
	for _, k := range ofLaboratories[at.View].knobs {
		of.Settings = append(of.Settings, d.setting(k))
	}
	switch at.View {
	case OnePhoton:
		d.photonPage(&of)
	case GlowingBody:
		d.bodyPage(&of)
	case Refraction:
		d.borderPage(&of)
	case ThePrism:
		d.prismPage(&of)
	case OnASurface:
		d.surfacePage(&of)
	case DisplaySize:
		d.sizePage(&of)
	case OneSlit, TwoSlits:
		d.slitsPage(&of, at.View == TwoSlits)
	case Polarisers:
		d.polarisersPage(&of)
	case Fibre:
		d.fibrePage(&of)
	case LEDColour:
		d.ledPage(&of)
	case Modes:
		d.resonatorPage(&of)
	default:
		d.cardsPage(&of)
	}
	return of
}

func (d *Desk) cardsPage(of *LaboratoryPage) {
	of.Many = howMany()
	of.Each = "Each works its figures out from a formula, says what it takes for granted and says what it leaves out."
	for _, e := range experiments {
		of.Cards = append(of.Cards, Card{e.view, e.view.String(), e.asks})
	}
	hot := laboratory.Body{Temperature: cardBody}
	of.Tiles = CardDrawings{
		Hues: d.Spectrum.Hues, Photon: cardPhoton, Border: cardBorder, Glyphs: laboratory.Glyphs[:cardGlyphs],
		Body: d.underTheCurve(hot, 1), Glow: []Curve{glowing(hot, cardReach, 1), glowing(laboratory.Body{Temperature: cardCooler}, cardReach, 1)},
		Slits: cardCurves(), Reach: cardAside, Turn: cardTurn,
		LED: d.gapped(cardGap, cardMost), Halves: []int{3, 4},
	}
}

// howMany says how many experiments there are.
func howMany() string { return fmt.Sprintf("%d experiments", len(experiments)) }

// cardCurves are those of two slits over that of one.
func cardCurves() []Curve {
	one := cardSlits
	one.Apart = 0
	return []Curve{{Points: behindSlits(one, cardAside), Stroke: Faint}, {Points: behindSlits(cardSlits, cardAside)}}
}

// row is a result with a note beside its name, empty for none.
func row(label, note, value string) atlas.Row {
	return atlas.Row{Label: label, Note: note, Value: value, Short: value}
}

// in is a knob's setting in the unit it is worked in.
func (d *Desk) in(k Knob) float64 { return knobs[k].dial.In(knobs[k].at(d.page.Laboratory)) }

// read is it as the page reads it.
func (d *Desk) read(k Knob) string { return knobs[k].says(d.page.Laboratory) }

// near says that two results are the same but for how the machine holds them.
func near(a, b float64) bool {
	const hair = 1e-9
	return math.Abs(a-b) <= hair
}

// Button is what the button to a page is called: the two pages of refraction, of which one is always
// showing where both have a button, are its border and its prism; those of the slits are one and two.
func (p LaboratoryPage) Button(v LaboratoryView) string {
	if v == Refraction && slices.Contains(p.Beside, p.View) {
		return "Border"
	}
	if v == OneSlit {
		return "One slit"
	}
	return v.String()
}
