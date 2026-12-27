package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/science"
)

// ScienceView is a page of this subject. What is kept has its number, so a new one goes at the end.
type ScienceView int

const (
	AllPrinciples ScienceView = iota
	OnePrinciple
	scienceViews
)

// ScienceAt is where the reader is among the principles. Principle is the ID of the one last
// looked at.
type ScienceAt struct {
	View      ScienceView
	Principle string
}

// scienceTopic is the desk as this subject uses it.
type scienceTopic struct{ ofSubject }

func (t scienceTopic) Basis() string { return schematic }

func (t scienceTopic) onAPrinciple() bool { return t.page.Science.View == OnePrinciple }

func (t scienceTopic) Heading() string {
	if t.onAPrinciple() {
		return t.principle().Title
	}
	return t.of.String()
}

func (t scienceTopic) Called() string { return t.Heading() }

const drawnHere = "Drawn for Luminarium."

func (t scienceTopic) Credits() string {
	if !t.onAPrinciple() {
		return drawnHere + " Each principle's page names the sources of its words."
	}
	p := t.principle()
	what := "Words"
	if p.Formula != nil {
		what = "Words and formula"
	}
	return what + ": " + credits.Line(allWords(p)) + ". " + drawnHere
}

// allWords are those of a principle with where its formula is from.
func allWords(p *science.Principle) []cited.Words {
	if p.Formula == nil {
		return p.Words
	}
	return append(p.Words[:len(p.Words):len(p.Words)], cited.Words{From: p.Formula.From})
}

func (t scienceTopic) Reading() string {
	if t.onAPrinciple() {
		return t.principle().Article
	}
	return ""
}

func (t scienceTopic) Mend(p *Page) {
	at := &p.Science
	if at.View < 0 || at.View >= scienceViews || at.View == OnePrinciple && t.Desk.Science.One(at.Principle) == nil {
		at.View = AllPrinciples
	}
}

func (t scienceTopic) Enter() { t.page.Science.View = AllPrinciples }
func (t scienceTopic) Lead()  { t.Enter() }

// Step goes round the principles.
func (t scienceTopic) Step(n int) {
	if t.onAPrinciple() {
		t.SeePrinciple(t.Desk.Science.Beside(t.page.Science.Principle, n))
	}
}

func (t scienceTopic) Matter() (atlas.Thing, bool) {
	if !t.onAPrinciple() {
		return atlas.Thing{}, false
	}
	p := t.principle()
	return atlas.Thing{Key: "principle/" + p.ID, Name: p.Title, Sort: "Principle"}, true
}

// Entries are the principles, each found by its article's name as well where that is another.
func (t scienceTopic) Entries() (out []atlas.Findable[Page]) {
	for _, p := range t.Desk.Science.All() {
		var also []string
		if p.Article != p.Title && p.Article != "" {
			also = []string{p.Article}
		}
		out = append(out, atlas.Findable[Page]{
			Name: p.Title, Under: t.of.String() + ": " + p.Group.String(), Also: also,
			Page: Page{Subject: Science, Science: ScienceAt{View: OnePrinciple, Principle: p.ID}},
		})
	}
	return out
}

func (t scienceTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, p := range t.Desk.Science.All() {
		of = append(of, allWords(&p)...)
	}
	return t.of.String(), append([]string{
		"Each drawing explains; none is to scale and no colour in one is that of the light. The words are whole sentences of the sources named here. The letters of a formula are explained in our own words.",
		"Watts tell of all the power of a radiation. Lumens tell of light as the eye weighs it. Each figure says which it is.",
		"The angles beside the drawing of total internal reflection are worked out on the tablet by the formula there.",
		"Everything was read on 26 December 2026.",
	}, credits.Sources(of)...)
}

// principle is the one showing.
func (d *Desk) principle() *science.Principle { return d.Science.One(d.page.Science.Principle) }

// SeeScience shows the list; SeePrincipleAt the principle in place i of them all.
func (d *Desk) SeeScience() { d.page.Subject, d.page.Science.View = Science, AllPrinciples }

func (d *Desk) SeePrincipleAt(i int) { d.SeePrinciple(d.Science.All()[i].ID) }

// TryIt goes to the experiment of the principle showing; it is a button only where there is one.
func (d *Desk) TryIt() {
	if v, ok := Experiment(d.principle().Experiment); ok {
		d.SeeExperiment(v)
	}
}
