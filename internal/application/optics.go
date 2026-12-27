package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/optics"
)

// OpticsView is a page of this subject. What is kept has its number, so a new one goes at the end.
type OpticsView int

const (
	AllOptics OpticsView = iota
	OneOptic
	opticsViews
)

// OpticsAt is where the reader is among the components. Part is the ID of the one last looked at.
type OpticsAt struct {
	View OpticsView
	Part string
}

// opticsTopic is the desk as this subject uses it.
type opticsTopic struct{ ofSubject }

// optic is the component showing; nil on the page of them all.
func (d *Desk) optic() *optics.Part {
	if d.page.Optics.View != OneOptic {
		return nil
	}
	return d.Optics.One(d.page.Optics.Part)
}

func (t opticsTopic) Basis() string { return schematic }

func (t opticsTopic) Heading() string {
	if p := t.optic(); p != nil {
		return p.Name
	}
	return Optics.String()
}

func (t opticsTopic) Called() string { return t.Heading() }

func (t opticsTopic) Credits() string {
	p := t.optic()
	switch {
	case p == nil:
		return "After " + credits.Wikipedia + ". " + panel
	case p.FormulaOf(t.Science) != nil:
		return "Words and formula: " + credits.Line(t.opticWords(p)) + ". " + drawnHere
	}
	return "Words: " + credits.Line(p.Words) + ". " + drawnHere
}

// opticWords are those of a component with where its formula is from.
func (d *Desk) opticWords(p *optics.Part) []cited.Words {
	of := p.Words[:len(p.Words):len(p.Words)]
	if f := p.FormulaOf(d.Science); f != nil {
		of = append(of, cited.Words{From: f.From})
	}
	return of
}

func (t opticsTopic) Reading() string {
	if p := t.optic(); p != nil {
		return p.Article
	}
	return ""
}

func (t opticsTopic) Mend(p *Page) {
	at := &p.Optics
	if at.View < 0 || at.View >= opticsViews || at.View == OneOptic && t.Desk.Optics.One(at.Part) == nil {
		at.View = AllOptics
	}
}

func (t opticsTopic) Enter() { t.page.Optics.View = AllOptics }
func (t opticsTopic) Lead()  { t.Enter() }

// Step goes round the components.
func (t opticsTopic) Step(n int) {
	if p := t.optic(); p != nil {
		t.SeeOptic(t.Desk.Optics.Beside(p.ID, n))
	}
}

func (t opticsTopic) Matter() (atlas.Thing, bool) {
	p := t.optic()
	if p == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: "optic/" + p.ID, Name: p.Name, Sort: "Component"}, true
}

// Entries are the components, each found by its other names as well (FR-014).
func (t opticsTopic) Entries() (out []atlas.Findable[Page]) {
	for _, p := range t.Desk.Optics.All() {
		out = append(out, atlas.Findable[Page]{Name: p.Name, Under: Optics.String(), Also: p.Also, Page: Page{Subject: Optics, Optics: OpticsAt{View: OneOptic, Part: p.ID}}})
	}
	return out
}

func (t opticsTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, p := range t.Desk.Optics.All() {
		of = append(of, t.opticWords(&p)...)
	}
	return Optics.String(), append([]string{
		"Each drawing explains; none is to scale. The colours tell the rays apart. The words are whole sentences of the articles named here; the short lines are our own, after them.",
		"The angles of the diffraction grating are worked out on the tablet by the formula there.",
	}, credits.Sources(of)...)
}

// OpticCell is a component in the list, by the ID that its drawing is known by.
type OpticCell struct{ ID, Name, Short string }

// TheOptics are the components in their order (FR-090) with the place of the one last looked at.
func (d *Desk) TheOptics() (all []OpticCell, chosen int) {
	for i, p := range d.Optics.All() {
		if p.ID == d.page.Optics.Part {
			chosen = i
		}
		all = append(all, OpticCell{p.ID, p.Name, p.Short})
	}
	return all, chosen
}

// Ordered is a colour as a grating sends it: Name with its wavelength, Says where its orders go and
// To the angles.
type Ordered struct {
	Name, Colour, Says string
	To                 []laboratory.Degrees
}

// GratingPage is what the page of the diffraction grating has of its own: a table with its title, then
// what the drawing calls the light that comes, what goes straight on and each order. Letters are those of
// the formula in few words: the table leaves no room for a line each.
type GratingPage struct {
	Title           string
	Of              []Ordered
	White, Straight string
	Letters         string
	Orders          []string
}

// OpticPage is one component (FR-090). Grating is nil for all but one.
type OpticPage struct {
	ID      string // what its drawing is known by
	Key     string // what the marks of the drawing are
	Facts   []atlas.Row
	Formula *FormulaPage
	Told    []string // whole sentences
	Grating *GratingPage
	Also    []string // what it leads to
	Article bool
}

const (
	grating = "grating"
	// gratingLines go to a millimetre of the one that is drawn.
	gratingLines = 600
	// gratingOrders is how many the page tells and draws on each side.
	gratingOrders = 2
)

// gratingColours are the wavelengths the page follows, in nanometres.
var gratingColours = []int{650, 550, 450}

// rowsOf are facts as a page has them.
func rowsOf(of []optics.Fact) (out []atlas.Row) {
	for _, f := range of {
		out = append(out, atlas.Plain(f.Name, f.Value))
	}
	return out
}

// TheOptic is that page.
func (d *Desk) TheOptic() OpticPage {
	p := d.optic()
	page := OpticPage{ID: p.ID, Key: p.Key, Facts: rowsOf(p.Facts), Told: laserSentences(p.Words), Also: d.waysFromOptic(p).Names(), Article: p.Article != ""}
	if f := p.FormulaOf(d.Science); f != nil {
		page.Formula = formulaPage(f, false)
	}
	if p.ID == grating {
		page.Grating = d.gratingPage()
	}
	return page
}

func (d *Desk) gratingPage() *GratingPage {
	of := &GratingPage{Title: "Worked out: where " + whole(gratingLines) + " lines a millimetre send each colour", White: "white light", Straight: "straight on", Orders: []string{"first order", "second order"}, Letters: "θ angle, m order, λ wavelength, d distance between lines"}
	for _, nm := range gratingColours {
		at := laboratory.Metres(nm) * laboratory.Nanometre
		to := laboratory.Orders(gratingLines, at)[:gratingOrders]
		hue := d.Spectrum.Hue(at)
		of.Of = append(of.Of, Ordered{Name: hue.Name + ", " + whole(nm) + " nm", Colour: hue.Colour, Says: angled(to[0]) + ", then " + angled(to[1]), To: to})
	}
	return of
}

// waysFromOptic are the principles behind a component, the experiment that tries it and the kinds it
// is found in.
func (d *Desk) waysFromOptic(p *optics.Part) (out atlas.Ways) {
	out = d.waysToPrinciples(p.Principles)
	if v, ok := Experiment(p.Experiment); ok {
		name := "Experiment: " + v.String()
		out = out.To(name, name, func() { d.SeeExperiment(v) })
	}
	for _, id := range p.Kinds {
		if k := d.Kinds.Kinds.One(id); k != nil {
			out = out.To(k.Name, k.Name, func() { d.SeeKind(id) })
		}
	}
	return out
}

// waysToPrinciples lead to some principles, each named as one of the science pages.
func (d *Desk) waysToPrinciples(ids []string) (out atlas.Ways) {
	for _, id := range ids {
		if p := d.Science.One(id); p != nil {
			name := Science.String() + ": " + p.Title
			out = out.To(name, name, func() { d.SeePrinciple(id) })
		}
	}
	return out
}

// FollowOptic goes where way i of the component showing leads; SeeOpticAt shows the component in
// place i of them all.
func (d *Desk) FollowOptic(i int) { d.waysFromOptic(d.optic())[i].See() }
func (d *Desk) SeeOpticAt(i int)  { d.SeeOptic(d.Optics.All()[i].ID) }
