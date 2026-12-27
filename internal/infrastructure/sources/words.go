// Package sources is what the app has built in, by the sources it names. Only
// cmd/packluminarium uses it, never the app.
package sources

import (
	"fmt"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/passage"

	"luminarium/internal/domain/spectrum"
	"luminarium/internal/infrastructure/packed"
)

// Told is some words with what they are of.
type Told struct {
	Of string
	cited.Words
}

// Words are all the sentences built in, wherever they stand.
func Words(all packed.All) (out []Told) {
	add := func(of string, groups ...[]cited.Words) {
		for _, g := range groups {
			for _, w := range g {
				out = append(out, Told{of, w})
			}
		}
	}
	// A date of another source may have its address alone.
	one := func(of string, w *cited.Words) {
		if w != nil && len(w.Sentences) > 0 {
			out = append(out, Told{of, *w})
		}
	}
	for _, k := range all.Kinds.Kinds.All() {
		add(k.ID, k.Words)
		if k.First != nil {
			one(k.ID, &k.First.Words)
		}
	}
	for _, o := range all.Collection.Objects.All() {
		one(o.ID, o.Words)
	}
	for _, m := range all.Mechanisms.All() {
		add(m.ID, m.Explains, m.History, m.Disputed, m.Forms, m.Differ)
		for i := range m.Parts {
			one(m.ID, &m.Parts[i].Words)
		}
		for i := range m.Steps {
			one(m.ID, &m.Steps[i].Words)
		}
	}
	for _, v := range all.Pixels.All() {
		add(v.ID, v.Words)
	}
	found := func(of string, some []spectrum.Event) {
		for i := range some {
			one(of, &some[i].Words)
		}
	}
	for _, b := range all.Spectrum.All() {
		add(b.ID, b.Is, b.Made, b.Used, b.Air, b.Harm, b.Found)
		found(b.ID, b.Firsts)
	}
	for _, f := range all.Lasers.All() {
		add(f.ID, f.Words)
		found(f.ID, f.Firsts)
	}
	for _, v := range all.Lasers.Talk.All() {
		add(v.ID, v.Words)
	}
	for _, p := range all.Optics.All() {
		add(p.ID, p.Words)
	}
	for _, f := range all.Detectors.All() {
		add(f.ID, f.Words)
	}
	for _, s := range all.Detectors.Said.All() {
		add(s.ID, s.Words)
	}
	for _, m := range all.Moments.All() {
		add(m.ID, m.Words)
		for i := range m.Others {
			one(m.ID, &m.Others[i].Words)
		}
	}
	for _, p := range all.People.All() {
		add(p.ID, p.Words, p.Credit)
	}
	for _, p := range all.Science.All() {
		add(p.ID, p.Words)
	}
	return out
}

// Passages are the sentences built in, by what each is of: those of Wikipedia's articles, then
// those of other pages.
func Passages(all packed.All) (articles map[string]passage.Passage, pages map[string]cited.Words) {
	articles, pages = map[string]passage.Passage{}, map[string]cited.Words{}
	for i, w := range Words(all) {
		key := fmt.Sprintf("%s (%d)", w.Of, i)
		if title, ok := strings.CutPrefix(w.From.Name, cited.FromWiki); ok {
			articles[key] = passage.Passage{Article: title, Revision: w.From.Revision, Sentences: w.Sentences}
		} else {
			pages[key] = w.Words
		}
	}
	return articles, pages
}
