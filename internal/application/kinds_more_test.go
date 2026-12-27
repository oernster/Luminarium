package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "luminarium/internal/application"
	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/science"
)

// FR-025: every figure of every kind says what it is of and under which conditions; one for each
// watt has its unit and is never called efficiency.
func TestAFigureHasItsConditions(t *testing.T) {
	t.Parallel()
	d := opened()
	told := map[string]bool{}
	d.everyKind(func(k *kinds.Kind, of KindPage) {
		var all string
		for _, f := range of.Figures {
			all += fmt.Sprintln(f.What, f.Value, f.Terms)
			same(t, k.ID+" has a whole figure", f.What != "" && f.Value != "" && f.Terms != "", true)
			same(t, k.ID+" has a figure called efficiency", strings.Contains(strings.ToLower(f.What), "efficiency"), false)
		}
		for _, id := range k.Figures {
			f := d.Science.Figures.One(id)
			told[id] = true
			for what, want := range map[string]string{"value": f.Value, "scope": f.Of} {
				same(t, id+" has its "+what, want != "" && strings.Contains(all, want), true)
			}
			if f.Given != "" && f.Given != "as printed" {
				same(t, id+" has its conditions", strings.Contains(all, f.Given), true)
			}
		}
	})
	same(t, "some were told", len(told) > 0, true)
}

// FR-025: how a figure is written: its unit where the value has none, what it is of, what it holds
// for; figures of one test stand in one row.
func TestHowAFigureIsWritten(t *testing.T) {
	t.Parallel()
	d := opened()
	first := func(id string, at int) string {
		d.SeeKind(id)
		f := d.TheKind().Figures[at]
		return f.What + " | " + f.Value + " | " + f.Terms
	}
	for want, got := range map[string]string{
		"Loss of luminance | blue 12%, red 7%, green 8% | OLED television panel; display; after 1,000 hours; one report of 2008":                                                                                         first("oled", 0),
		"Life | 1.5 × 1,000 hours | Halogen bulb; lamp; average of lamps in use in commercial buildings in the United States, 2010; a figure used in a model, not one test; 46 W for the whole system":                   first("halogen", 1),
		"Colour temperature | 3000 K | lamp; its source gives no conditions":                                                                                                                                             first("halogen", 3),
		"Luminance | 200 to 502.7, middle 250 cd/m² | LCD monitors, TN; display; only products certified by ENERGY STAR, so not the whole market; highest luminance; entries of zero are taken as not given; 74 counted": first("tn-lcd", 0),
	} {
		same(t, "a figure", got, want)
	}
}

// FR-026: a figure that no free source gives is said to be not known; the efficacy of limelight is.
// What gives nothing that eyes see has no such figure to miss.
func TestAFigureThatIsNotKnown(t *testing.T) {
	t.Parallel()
	d := opened()
	const none = "no free source gives one"
	d.SeeKind("limelight")
	same(t, "limelight", d.TheKind().Figures[0], KindFigure{What: "Luminous efficacy", Value: NotKnown, Terms: none})
	d.SeeKind("hydrogen-maser")
	same(t, "a maser", d.TheKind().Figures[0], KindFigure{What: "Any figure", Value: NotKnown, Terms: none})
	d.everyKind(func(k *kinds.Kind, of KindPage) {
		held := slices.ContainsFunc(k.Figures, func(id string) bool {
			return strings.HasPrefix(d.Science.Figures.One(id).Quantity, science.Efficacy)
		})
		missed := slices.Contains(of.Figures, KindFigure{What: "Luminous efficacy", Value: NotKnown, Terms: none})
		same(t, k.ID+" says that it is not known where it is held", held && missed, false)
		same(t, k.ID+" has a figure or the words", len(of.Figures) > 0, true)
	})
}

// FR-023: the twisted cell with its field off lets light out, with a full field none; the arrows go
// from stage to stage and the last leads to the first.
func TestTheTwistedCell(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMechanism("twisted_nematic")
	parts := func() (all []string) {
		for _, l := range d.TheMechanism().Drawn.Labels {
			all = append(all, l.Words)
		}
		return all
	}
	d.SeeStage(1)
	of := d.TheMechanism()
	same(t, "the list", of.Title+": "+strings.Join(of.Stages, "; "), "The four stages: Crossed polarisers and nothing between; Field off: the twist leads the light out; A weak field: some light gets out; Full field: the light is stopped")
	same(t, "light gets out", slices.Contains(parts(), "bright") && !slices.Contains(parts(), "dark"), true)
	same(t, "what is told of it", strings.HasPrefix(of.Said[0], "In a twisted nematic (TN) device"), true)
	d.Move(1)
	d.Move(1)
	same(t, "the last", d.TheMechanism().Stage, 3)
	same(t, "none gets out", slices.Contains(parts(), "dark") && !slices.Contains(parts(), "bright"), true)
	d.Move(1)
	same(t, "after the last", d.TheMechanism().Stage, 0)
	d.Move(-1)
	same(t, "before the first", d.TheMechanism().Stage, 3)
	same(t, "the marks beside it", of.Notes[0], "The marks at the right show how the light sways at each height.")
	same(t, "the panel", of.Notes[len(of.Notes)-1], neither)
	same(t, "it is schematic", d.Head().Kind, "Schematic")
}

// FR-023: each stage shows what a source tells of it, nothing where none does; a drawing that
// departs from the words says how.
func TestEveryStage(t *testing.T) {
	t.Parallel()
	d := opened()
	silent, unlike := 0, 0
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		for i := range d.TheMechanism().Stages {
			d.SeeStage(i)
			of := d.TheMechanism()
			var want []string
			for _, s := range m.At(i + 1) {
				want = append(want, s.Words.Sentences...)
			}
			same(t, m.ID+" tells", strings.Join(of.Said, " "), strings.Join(want, " "))
			same(t, m.ID+" draws", of.Drawn.Name, d.Mechanisms.Drawn(m.ID)[i].Name)
			same(t, m.ID+" says how it departs", m.Unlike == "" || slices.Contains(of.Notes, m.Unlike), true)
			if len(want) == 0 {
				silent++
			}
			if m.Unlike != "" {
				unlike++
			}
		}
	}
	same(t, "some have a name alone and some depart", silent > 0 && unlike > 0, true)
}

// FR-024: what was not set out in stages shows its words with no arrows; electronic paper with
// several pigments shows no stages.
func TestWithoutStages(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, id := range []string{"colour_epaper", "nixie", "limelight"} {
		d.SeeMechanism(id)
		of := d.TheMechanism()
		same(t, id+" is not drawn", of.Drawn == nil && len(of.Stages) == 0, true)
		same(t, id+" has its words", len(of.Words[0].Rows) > 0, true)
		before := d.Page()
		d.Move(1)
		same(t, id+" has no other stage", d.Page(), before)
		same(t, "its credit", strings.Contains(d.Head().Credit, "Drawing"), false)
	}
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		var labels, all string
		for _, r := range d.TheMechanism().Words[0].Rows {
			labels += r.Label + "\n"
			all += r.Value + "\n"
		}
		for _, p := range m.Parts {
			same(t, m.ID+" tells of "+p.Name, strings.Contains(labels, "Part: "+p.Name+"\n") && strings.Contains(all, p.Words.Sentences[0]), true)
		}
		for _, w := range slices.Concat(m.Explains, m.History, m.Disputed, m.Forms, m.Differ) {
			for _, s := range w.Sentences {
				same(t, m.ID+" says "+s, strings.Contains(all, s), true)
			}
		}
	}
}

// FR-014: a kind is found by any of its names, a family and how a thing works by theirs.
func TestFindingAKind(t *testing.T) {
	t.Parallel()
	d := opened()
	rows := map[string]string{}
	for _, typed := range []string{"nixi", "projecti", "twisted"} {
		for _, r := range d.Find(typed).Rows {
			rows[typed] += r.Name + " (" + r.Under + "); "
		}
	}
	same(t, "nixi", strings.HasPrefix(rows["nixi"], "Nixie tube (Kind, Tubes); Nixie tube (How it works); "), true)
	same(t, "a family", strings.Contains(rows["projecti"], "Projection (Family of kinds, Displays)"), true)
	same(t, "how a thing works", strings.Contains(rows["twisted"], "Twisted nematic liquid crystal cell (How it works)"), true)
	d.Look(d.Find("nixi").Rows[0].At)
	same(t, "the page found", d.Page().Displays, KindsAt{View: OneKind, Kind: "nixie"})
	d.everyKind(func(k *kinds.Kind, _ KindPage) {
		for _, name := range append([]string{k.Name}, k.Also...) {
			same(t, k.ID+" is found by "+name, slices.ContainsFunc(d.Find(name).Rows, func(r atlas.Listed) bool { return r.Name == k.Name }), true)
		}
	})
}

// FR-012, FR-016, FR-083: a kind and how a thing works have their article, their notes and their
// sources; a family has neither article nor notes.
func TestWhatStandsBehindAKind(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeFamily("laser")
	same(t, "a family's credit", strings.HasSuffix(d.Head().Credit, "Drawings: Luminarium."), true)
	same(t, "a family's article and notes", d.Article()+d.NotesLabel(), "")
	d.SeeFamily("heated-solids")
	same(t, "one with no drawing", strings.Contains(d.Head().Credit, "Drawings"), false)
	d.SeeKind("oled")
	same(t, "a kind's credit", d.Head().Credit, "Words and figures: Wikipedia, CC BY-SA 4.0. Figures: ENERGY STAR, public domain. Drawing: Luminarium.")
	same(t, "its article", d.Article(), d.Kinds.Kinds.One("oled").Article)
	same(t, "its notes", d.NotesLabel() != "", true)
	d.SeeMechanism("oled")
	same(t, "a drawing's credit", d.Head().Credit, "Drawing: Luminarium. Words: Wikipedia, CC BY-SA 4.0.")
	same(t, "its article", d.Article(), d.Mechanisms.One("oled").Article)
	same(t, "its notes", d.NotesLabel() != "", true)
	d.Keep()
	d.Move(1)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "its bookmarks", rows[1].Name+"; "+rows[0].Name, "OLED stack, stage 1; OLED stack, stage 2")
}

// FR-018, FR-020: the arrows go from family to family and from kind to kind of one subject; the last
// leads to the first.
func TestTheArrowsGoRound(t *testing.T) {
	t.Parallel()
	d := opened()
	for s, b := range map[Subject]kinds.Branch{Light: kinds.Sources, Displays: kinds.Displays} {
		families, all := d.Kinds.FamiliesOf(b), d.Kinds.In(b)
		d.SeeFamily(families[0].ID)
		d.Move(-1)
		same(t, "before the first family", d.Head().Title, families[len(families)-1].Name)
		d.Move(1)
		same(t, "after the last", d.Head().Title, families[0].Name)
		d.SeeKind(all[len(all)-1].ID)
		d.Move(1)
		same(t, "after the last kind", d.Head().Title, all[0].Name)
		same(t, "it stays in its subject", d.Page().Subject, s)
		same(t, "a kind shows", d.KindsShowing(), OneKind)
		d.First()
		same(t, "back to the families", d.KindsShowing(), AllFamilies)
	}
}
