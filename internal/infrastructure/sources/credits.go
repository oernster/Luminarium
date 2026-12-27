package sources

import (
	"cmp"
	"fmt"
	"image"
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/sources"

	"luminarium/internal/infrastructure/packed"
)

// Shot is a photograph to be made with the name of what is on it.
type Shot struct {
	sources.Shot
	Name string
}

// Shots are the photographs: the objects', then those of the kinds that no object shows and the
// portraits.
func Shots(all packed.All) (out []Shot) {
	for _, o := range all.Collection.Objects.All() {
		if o.Picture != nil {
			out = append(out, Shot{sources.Shot{Key: o.ID, Picture: *o.Picture}, o.Name})
		}
	}
	for _, k := range all.Kinds.Kinds.All() {
		if k.Picture != nil {
			out = append(out, Shot{sources.Shot{Key: k.Photograph(), Picture: *k.Picture}, k.Name + ": " + k.Shows})
		}
	}
	for _, p := range all.People.All() {
		if f := p.Portrait; f != nil {
			part := image.Rect(f.Part[0], f.Part[1], f.Part[2], f.Part[3])
			out = append(out, Shot{sources.Shot{Key: p.Photograph(), Picture: f.Picture, Part: part}, p.Name})
		}
	}
	return out
}

const (
	photographsHead = `# Sources of what is built in

` + "`cmd/packluminarium`" + ` writes this file from the lists built into Luminarium, so the two always
agree. [NOTICE.md](NOTICE.md) says what each licence covers.

## Photographs

Each is made smaller and is otherwise unchanged. Each is linked to the page that publishes it and to
its licence. A picture in the public domain has no licence to link: its page says why it is free.
What is not listed has no photograph here.

| What | Picture | Maker | Licence |
|---|---|---|---|
`
	articlesHead = `
## Articles

The words are whole sentences of these articles of the English Wikipedia, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), each from the revision linked.

`
	pagesHead = `
## Other pages, patents, papers and figures

Whole sentences, figures and the dates of patents and papers.

| Source | Licence or terms |
|---|---|
`
	recordsHead = `
## Records

What an object is made of, its size, its maker and its date are as the record of its museum has them.
The page of each photograph above leads to that record or tells of it.
`
)

// link is a name in a table with the address it leads to; the name alone without one.
func link(name, address string) string {
	if name = freepicture.Cell(name); address != "" {
		name = "[" + name + "](" + address + ")"
	}
	return name
}

// named are the sources of everything built in but the photographs, each once and by name.
func named(all packed.All) (out []cited.Source) {
	for _, w := range Words(all) {
		out = append(out, w.From)
	}
	for _, m := range all.Moments.All() {
		for _, o := range m.Others {
			out = append(out, o.Words.From)
		}
		if r := m.Record; r != nil {
			out = append(out, cited.Source{Name: r.Number, Address: r.Address, Licence: "a date and a title only"})
		}
	}
	for _, p := range all.Science.All() {
		if p.Formula != nil {
			out = append(out, p.Formula.From)
		}
	}
	for _, v := range all.Science.Figures.All() {
		out = append(out, v.From)
	}
	for _, b := range all.Spectrum.Borders {
		out = append(out, cited.Source{Name: b.Name, Address: b.Address, Licence: "figures only"})
	}
	for _, g := range all.Glasses {
		out = append(out, cited.Source{Name: g.Name + ": " + g.Source, Address: g.Address, Licence: "CC0"})
	}
	slices.SortFunc(out, func(a, b cited.Source) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Address, b.Address))
	})
	return slices.CompactFunc(out, func(a, b cited.Source) bool { return a.Name == b.Name && a.Address == b.Address })
}

// Credits are the sources of everything built in with whoever made the photographs, as
// SOURCES.md says it (FR-004).
func Credits(all packed.All) string {
	var shots, articles, pages strings.Builder
	for _, s := range Shots(all) {
		fmt.Fprintf(&shots, "| %s | %s | %s | %s |\n", freepicture.Cell(s.Name), link(s.File, s.Address), freepicture.Cell(s.Maker), link(s.Licence, s.LicenceAddress))
	}
	for _, s := range named(all) {
		if title, ok := strings.CutPrefix(s.Name, cited.FromWiki); ok {
			fmt.Fprintf(&articles, "- %s\n", link(title, s.Address))
			continue
		}
		at, _ := freepicture.Licence(s.Licence)
		fmt.Fprintf(&pages, "| %s | %s |\n", link(s.Name, s.Address), link(s.Licence, at))
	}
	return photographsHead + shots.String() + articlesHead + articles.String() + pagesHead + pages.String() + recordsHead
}
