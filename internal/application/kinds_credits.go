package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/mechanisms"
)

const (
	kindsCredit  = "Kinds: " + credits.Wikipedia + ". Each photograph is credited on the page of its object or its kind."
	familyCredit = "Words: " + credits.Wikipedia + ". Each photograph is credited on the page of its object or its kind."
	drawnCredit  = " Drawings: Luminarium."
	drawnBy      = "Luminarium"
)

func (t kindsTopic) Credits() string {
	switch at := t.at(); at.View {
	case OneFamily:
		line := familyCredit
		if slices.ContainsFunc(t.TheFamily().Tiles, func(k KindTile) bool { return k.Picture.Drawn != nil || k.Picture.Lies != nil }) {
			line += drawnCredit
		}
		return line
	case OneKind:
		return t.creditOfKind(t.Desk.Kinds.Kinds.One(at.Kind))
	case OneMechanism:
		return creditOfMechanism(t.Mechanisms.One(at.Mechanism), len(t.staged(at.Mechanism)) > 0)
	case SideBySideKinds:
		return t.creditOfKinds()
	case PickKind:
		return pickCredit + pictured + allSchematic
	}
	return kindsCredit
}

// shares are what some words give a page. A source is called by its house alone, as "ENERGY STAR".
func shares(what string, of []cited.Words) (out []credits.Share) {
	for _, s := range cited.Sources(of) {
		house, _, _ := strings.Cut(s.Name, ": ")
		if one := (credits.Share{What: what, From: house, Licence: s.Licence}); !slices.Contains(out, one) {
			out = append(out, one)
		}
	}
	return out
}

// creditOfKind names the sources of its words and of its figures. What is under its photograph says
// where that is credited.
func (d *Desk) creditOfKind(k *kinds.Kind) string {
	of := append(shares("words", k.Words), shares("figures", d.figureSources(k))...)
	if p := d.kindPicture(k); p.Drawn != nil || p.Lies != nil {
		of = append(of, credits.Share{What: "drawing", From: drawnBy})
	}
	return credits.Shared(of...)
}

func creditOfMechanism(m *mechanisms.Mechanism, drawn bool) string {
	var of []credits.Share
	if drawn {
		of = append(of, credits.Share{What: "drawing", From: drawnBy})
	}
	return credits.Shared(append(of, shares("words", wordsOfMechanism(m))...)...)
}

// figureSources are where the figures of a kind are from.
func (d *Desk) figureSources(k *kinds.Kind) (of []cited.Words) {
	for _, id := range k.Figures {
		of = append(of, cited.Words{From: d.Science.Figures.One(id).From})
	}
	return of
}

// wordsOfMechanism are all that is told of one: what it is, how it goes on, its parts, how it came
// about, what is disputed, its other forms and where sources differ.
func wordsOfMechanism(m *mechanisms.Mechanism) []cited.Words {
	of := slices.Clone(m.Explains)
	for _, s := range m.Steps {
		of = append(of, s.Words)
	}
	for _, p := range m.Parts {
		of = append(of, p.Words)
	}
	return slices.Concat(of, m.History, m.Disputed, m.Forms, m.Differ)
}

// What About these figures says of these two subjects over their sources (FR-004).
const (
	kindsBehind = "A kind stands in the family of what gives its light. Its first date is the first that a source read here gives; it does not say that nobody was earlier. A figure keeps the conditions its source gives; those for buildings are averages of 2010 and those of ENERGY STAR are of certified products alone."
	waysBehind  = "A family of displays stands with those that give light, let it through, send it back or throw it, wherever most of its kinds do. A liquid crystal gives no light of its own."
	drawnBehind = "Each drawing of how a thing works is of this app. It explains; it is not to scale and of no one maker's design."
)

func (t kindsTopic) Behind() (heading string, words []string) {
	b, all := t.branch(), t.Desk.Kinds
	words = []string{kindsBehind, drawnBehind}
	if b == kinds.Displays {
		words = []string{kindsBehind, waysBehind, drawnBehind}
	}
	var said []cited.Words
	var photographs []string
	for _, k := range all.In(b) {
		said = append(append(said, k.Words...), t.figureSources(k)...)
		if k.First != nil {
			said = append(said, k.First.Words)
		}
		if p := k.Picture; p != nil {
			photographs = append(photographs, k.Name+": "+credits.Maker(p.Maker)+", "+p.Licence+", "+p.Address)
		}
	}
	for _, m := range t.Mechanisms.Of(b == kinds.Displays) {
		said = append(said, wordsOfMechanism(m)...)
	}
	words = append(words, credits.Sources(said)...)
	return t.of.String(), append(words, "Photographs of kinds: "+strings.Join(photographs, "; ")+".")
}
