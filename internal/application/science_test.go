package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	. "luminarium/internal/application"
	"luminarium/internal/domain/science"
)

// FR-060: at least 40 principles in seven groups, each in one; the list opens on the page of the one
// last looked at.
func TestTheScience(t *testing.T) {
	t.Parallel()
	const least = 40
	d := opened()
	seen, names := map[string]int{}, []string{}
	for _, page := range d.TheScience().Pages {
		for _, g := range page {
			names = append(names, g.Name)
			for _, c := range g.Cells {
				seen[c.ID]++
				d.SeePrincipleAt(c.At)
				same(t, "what the cell opens", d.Head().Title, c.Title)
			}
		}
	}
	same(t, "the groups", len(names), int(science.Groups))
	same(t, "enough of them", len(seen) >= least, true)
	for _, p := range d.Science.All() {
		same(t, p.Title, seen[p.ID], 1)
	}
	d.SeePrinciple("bolometer")
	d.First()
	same(t, "back on the list", d.Page().Science.View, AllPrinciples)
	same(t, "the page of the last one", d.TheScience().Chosen, 2)
	d.SeePrinciple("malus")
	d.SeeScience()
	same(t, "the list", d.Page().Science.View, AllPrinciples)
	same(t, "the page of that one", d.TheScience().Chosen, 1)
}

// FR-061, FR-003, FR-012: the page of a principle has whole sentences, its formula with each letter
// explained, its article and where it is from.
func TestEachPrinciple(t *testing.T) {
	t.Parallel()
	d := opened()
	for i, p := range d.Science.All() {
		d.SeePrincipleAt(i)
		of, h := d.ThePrinciple(), d.Head()
		same(t, p.Title+"'s kind", h.Kind, "Schematic")
		same(t, "its credit", strings.HasPrefix(h.Credit, "Words") && strings.HasSuffix(h.Credit, "Drawn for Luminarium."), true)
		same(t, "its drawing", of.ID, p.ID)
		same(t, "its article", d.Article(), p.Article)
		same(t, "a way to it", of.Article, p.Article != "")
		told := of.Told
		if of.Total != nil {
			told = append(told, of.Total.Fibre)
		}
		for _, w := range p.Words {
			for _, s := range w.Sentences {
				same(t, "it has "+s, slices.Contains(told, s), true)
			}
		}
		same(t, "it has a formula", of.Formula != nil, p.Formula != nil)
		if of.Formula != nil {
			same(t, "its letters", len(of.Formula.Letters), len(p.Formula.Letters))
			for _, l := range of.Formula.Letters {
				same(t, "each is explained", len(l.Letter) > 0 && l.Means != "" && (l.Unit != "" || strings.Contains(l.Means, "unit of")), true)
			}
		}
		same(t, "it leads somewhere", len(of.Also) > 0 && len(of.Also) <= 8, true)
		same(t, "a button to its experiment", of.Try != "", p.Experiment != "")
	}
}

// FR-061: total internal reflection leads to the refraction experiment and to what goes with it; its
// angles are worked out.
func TestTotalInternalReflection(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePrinciple("total-internal-reflection")
	of := d.ThePrinciple()
	same(t, "the button", of.Try, "Try refraction")
	same(t, "the ways", strings.Join(of.Also, "; "), "Reflection; Refraction and Snell's law; Waveguide display")
	var says []string
	for _, r := range of.Total.Rays {
		says = append(says, r.Says)
	}
	same(t, "the rays", strings.Join(says, " "), "30° in the glass: it leaves at 48.59°. 41.81°: it runs along the surface. 55°: all of it is thrown back.")
	same(t, "the angles", fmt.Sprint(of.Total.Cases), "[{glass, n₁ = 1.5 41.81°} {water, n₁ = 1.333 48.607°} {from air into glass none}]")
	same(t, "the fibre", strings.HasPrefix(of.Total.Fibre, "An optical fiber"), true)
	d.FollowPrinciple(0)
	same(t, "the first way", d.Page().Science.Principle, "reflection")
	d.SeePrinciple("total-internal-reflection")
	d.FollowPrinciple(2)
	same(t, "the last way", d.Page().Displays.Mechanism, "waveguide_display")
	d.SeePrinciple("total-internal-reflection")
	d.TryIt()
	same(t, "the experiment", d.Page().Laboratory.View, Refraction)
	d.SeePrinciple("speed")
	same(t, "angles elsewhere", d.ThePrinciple().Total == nil, true)
	d.TryIt()
	same(t, "a button to no experiment", d.Page().Subject, Science)
}

// FR-061: a principle leads to a kind that it explains and to the people its words name; what is not
// built in is left out.
func TestWhoAndWhatAPrincipleLeadsTo(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]string{"stimulated": "Ruby laser", "planck": "Albert Einstein", "dispersion": "Isaac Newton", "liquid-crystal": "Twisted nematic display"} {
		d.SeePrinciple(id)
		same(t, id+" leads to "+want, slices.Contains(d.ThePrinciple().Also, want), true)
	}
	for title, id := range map[string]string{"Isaac Newton": "dispersion", "Hologram": "diffraction"} {
		d.SeePrinciple(id)
		d.FollowPrinciple(slices.Index(d.ThePrinciple().Also, title))
		same(t, "where "+title+" leads", d.Page().Subject != Science, true)
	}
	none := []string{"none"}
	d.Science = science.New([]science.Principle{{ID: "alone", Near: none, Mechanisms: none}}, nil)
	d.SeePrinciple("alone")
	same(t, "ways to nothing", len(d.ThePrinciple().Also), 0)
}

// FR-062: watts tell of radiation and lumens of light as the eye weighs it; no quantity of the one has
// a unit of the other. On the pages about measuring the units are shown.
func TestWattsAreNotLumens(t *testing.T) {
	t.Parallel()
	d := opened()
	eye := []string{"lumen", "candela", "lux"}
	of := func(s string, any []string) bool {
		return slices.ContainsFunc(any, func(u string) bool { return strings.Contains(s, u) })
	}
	units := 0
	for _, p := range d.Science.All() {
		d.SeePrinciple(p.ID)
		f := d.ThePrinciple().Formula
		if f == nil {
			continue
		}
		same(t, p.ID+" shows its units", f.Units, p.Group == science.Measuring)
		for _, l := range f.Letters {
			weighed := of(l.Means, []string{"lumin"})
			byEye, byWatt := of(l.Unit, eye), strings.Contains(l.Unit, "watt")
			if byEye && !weighed || byWatt && weighed && !byEye {
				t.Errorf("%s: %s in %s", p.ID, l.Means, l.Unit)
			}
			if byEye || byWatt {
				units++
			}
		}
	}
	same(t, "some are measured in either", units > 0, true)
}

// FR-012, FR-014, FR-016: the arrows go round the principles; one is found by its name and by that of
// its article and has notes; the list has none.
func TestAroundThePrinciples(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Science.All()
	d.SeePrincipleAt(0)
	d.Move(-1)
	same(t, "before the first", d.Page().Science.Principle, all[len(all)-1].ID)
	d.Move(1)
	same(t, "after the last", d.Page().Science.Principle, all[0].ID)
	same(t, "notes", d.NotesLabel() != "", true)
	d.Show(Science)
	d.First()
	same(t, "none on the list", d.NotesLabel(), "")
	for typed, title := range map[string]string{"Rayleigh": "Why the sky is blue", "Malus": "The polariser and Malus's law", "Metamerism": "Different light, same colour"} {
		seen := false
		for _, r := range d.Find(typed).Rows {
			d.Look(r.At)
			seen = seen || d.Head().Title == title
		}
		same(t, typed+" finds "+title, seen, true)
	}
}
