package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/science"
)

// PrincipleCell is a principle in the list. At is its place among all of them.
type PrincipleCell struct {
	At        int
	ID, Title string
}

// PrincipleGroup is those about one thing under its name (FR-060).
type PrincipleGroup struct {
	Name  string
	Cells []PrincipleCell
}

// SciencePage is the page the subject opens on: the groups, some on each page of the list. Chosen
// is the page of the principle last looked at.
type SciencePage struct {
	Pages  [][]PrincipleGroup
	Chosen int
}

// scienceLists are the groups of each page of the list.
var scienceLists = [][]science.Group{{science.Waves, science.Giving}, {science.Bending, science.Polarised}, {science.Seeing, science.Measuring, science.Detecting}}

// TheScience is that page.
func (d *Desk) TheScience() (page SciencePage) {
	for i, groups := range scienceLists {
		var on []PrincipleGroup
		for _, g := range groups {
			of := PrincipleGroup{Name: g.String()}
			for _, p := range d.Science.Of(g) {
				of.Cells = append(of.Cells, PrincipleCell{At: d.Science.Place(p.ID), ID: p.ID, Title: p.Title})
				if p.ID == d.page.Science.Principle {
					page.Chosen = i
				}
			}
			on = append(on, of)
		}
		page.Pages = append(page.Pages, on)
	}
	return page
}

// FormulaPage is a formula with what each of its letters is. Units says that what each is measured
// in is told too: on a page about measuring, watts and lumens must not be mistaken (FR-062).
type FormulaPage struct {
	Of      []science.Part
	Letters []LetterPage
	Units   bool
}

// LetterPage is a letter with what it means.
type LetterPage struct {
	Letter      []science.Part
	Means, Unit string // Unit is empty for one that is a unit itself
}

// AngleCase is a critical angle worked out for one medium.
type AngleCase struct{ Of, Angle string }

// RayCase is a ray in glass that meets air. Out is where it leaves, 0 for one that does not.
type RayCase struct {
	In, Out laboratory.Degrees
	Leaves  bool
	Says    string
}

// ReflectionPage is what the page of total internal reflection has of its own.
type ReflectionPage struct {
	Rays    []RayCase
	Notes   [2]string
	Heading string
	Cases   []AngleCase
	Fibre   string // the sentence beside the drawing of one
}

// PrinciplePage is one principle (FR-061). Total is nil for all but one.
type PrinciplePage struct {
	ID      string   // what its drawing is known by
	Told    []string // whole sentences
	Formula *FormulaPage
	Total   *ReflectionPage
	Also    []string // what it leads to
	Try     string   // the button to its experiment; empty for none
	Article bool     // there is one to read
}

// tries are the buttons to the experiments, by the name that a principle gives one.
var tries = map[string]string{
	"photon": "Try one photon", "body": "Try a glowing body", "refraction": "Try refraction", "size": "Try the size of a display", "matrix": "Try the LED matrix", "surface": "Try light on a surface",
	"slits": "Try the slits", "polarisers": "Try the polarisers", "fibre": "Try an optical fibre",
}

// ThePrinciple is that page.
func (d *Desk) ThePrinciple() PrinciplePage {
	p := d.principle()
	page := PrinciplePage{ID: p.ID, Also: d.waysFromPrinciple(p).Names(), Try: tries[p.Experiment], Article: p.Article != ""}
	for _, w := range p.Words {
		page.Told = append(page.Told, w.Sentences...)
	}
	if f := p.Formula; f != nil {
		page.Formula = formulaPage(f, p.Group == science.Measuring)
	}
	if p.ID == totalReflection {
		page.Total, page.Told = reflectionPage(page.Told)
	}
	return page
}

// formulaPage is a formula as a page has it; units says that it tells what each letter is measured in.
func formulaPage(f *science.Formula, units bool) *FormulaPage {
	page := &FormulaPage{Of: f.Parts(), Units: units}
	for _, l := range f.Letters {
		of := LetterPage{l.Parts(), l.Means, l.Unit}
		if of.Unit == isUnit {
			of.Unit = ""
		}
		page.Letters = append(page.Letters, of)
	}
	return page
}

// isUnit is what the data has for a letter that is itself a unit.
const isUnit = "unit"

// totalReflection is the ID of the principle with a page of its own.
const (
	totalReflection = "total-internal-reflection"
	airIndex        = 1.0
	glassIndex      = 1.5
	inThousandths   = 1000.0
	lessThan        = 30 // degrees at which one ray leaves the glass
	moreThan        = 55 // degrees at which one stays
)

// angleTold is an angle as a result.
func angleTold(a laboratory.Degrees) string {
	return figures.Plain(float64(a), resultDigits).String() + "°"
}

// reflectionPage has the sentence of a fibre taken from the words, which are the rest.
func reflectionPage(words []string) (*ReflectionPage, []string) {
	glass := laboratory.Border{From: glassIndex, Beyond: airIndex, Angle: lessThan}
	water := laboratory.Border{From: laboratory.Water / inThousandths, Beyond: airIndex}
	out, _ := glass.Bent()
	critical, _ := glass.Critical()
	inWater, _ := water.Critical()
	of := &ReflectionPage{
		Rays: []RayCase{
			{lessThan, out, true, angleTold(lessThan) + " in the glass: it leaves at " + angleTold(out) + "."},
			{critical, rightAngle, true, angleTold(critical) + ": it runs along the surface."},
			{moreThan, 0, false, angleTold(moreThan) + ": all of it is thrown back."},
		},
		Notes:   [...]string{"The colours only tell the rays apart.", "Light that 1 and 2 throw back is not drawn."},
		Heading: "Worked out: the critical angle for light that comes to air",
		Cases:   []AngleCase{{"glass, n₁ = 1.5", angleTold(critical)}, {"water, n₁ = 1.333", angleTold(inWater)}, {"from air into glass", "none"}},
	}
	if i := slices.IndexFunc(words, func(s string) bool { return strings.HasPrefix(s, "An optical fiber") }); i >= 0 {
		of.Fibre, words = words[i], slices.Delete(slices.Clone(words), i, i+1)
	}
	return of, words
}

// rightAngle is the angle of what runs along a surface.
const rightAngle laboratory.Degrees = 90

// mostWays is how many ways a principle's page has room for.
const mostWays = 6

// waysFromPrinciple are the principles, the mechanisms, the kinds and the people that go with one
// (FR-061). Those it names come first; where there is room, others that name it come as well.
func (d *Desk) waysFromPrinciple(p *science.Principle) (out atlas.Ways) {
	seePrinciple := func(o *science.Principle) atlas.Way {
		return atlas.Way{Name: o.Title, See: func() { d.SeePrinciple(o.ID) }}
	}
	for _, id := range p.Near {
		if o := d.Science.One(id); o != nil {
			out = append(out, seePrinciple(o))
		}
	}
	near := len(out)
	for _, id := range p.Mechanisms {
		if m := d.Mechanisms.One(id); m != nil {
			out = append(out, atlas.Way{Name: m.Name, See: func() { d.SeeMechanism(id) }})
		}
	}
	if behind := d.Kinds.Behind(p.ID); len(behind) > 0 {
		out = out.To(behind[0].Name, behind[0].Name, func() { d.SeeKind(behind[0].ID) })
	}
	told := make([]string, 0, len(p.Words))
	for _, w := range p.Words {
		told = append(told, sentencesOf(w))
	}
	for _, who := range d.People.Houses(false) {
		if strings.Contains(strings.Join(told, " "), who.Name) {
			out = append(out, atlas.Way{Name: who.Name, See: func() { d.SeePerson(who.ID) }})
		}
	}
	for _, o := range d.Science.Where(func(o *science.Principle) bool {
		return slices.Contains(o.Near, p.ID) && !slices.Contains(p.Near, o.ID)
	}) {
		if len(out) < mostWays {
			out = slices.Insert(out, near, seePrinciple(o))
			near++
		}
	}
	return out
}

// FollowPrinciple goes where way i of the principle showing leads.
func (d *Desk) FollowPrinciple(i int) { d.waysFromPrinciple(d.principle())[i].See() }
