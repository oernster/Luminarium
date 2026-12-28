package sources

import (
	"image"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/sources"

	"luminarium/internal/infrastructure/packed"
)

// Shots are the photographs: the objects', then those of the kinds that no object shows and the
// portraits.
func Shots(all packed.All) (out []sources.Named) {
	for _, o := range all.Collection.Objects.All() {
		if o.Picture != nil {
			out = append(out, sources.Named{Shot: sources.Shot{Key: o.ID, Picture: *o.Picture}, Name: o.Name})
		}
	}
	for _, k := range all.Kinds.Kinds.All() {
		if k.Picture != nil {
			out = append(out, sources.Named{Shot: sources.Shot{Key: k.Photograph(), Picture: *k.Picture}, Name: k.Name + ": " + k.Shows})
		}
	}
	for _, p := range all.People.All() {
		if f := p.Portrait; f != nil {
			part := image.Rect(f.Part[0], f.Part[1], f.Part[2], f.Part[3])
			out = append(out, sources.Named{Shot: sources.Shot{Key: p.Photograph(), Picture: f.Picture, Part: part}, Name: p.Name})
		}
	}
	return out
}

const (
	photographsHead = `# Sources of what is built in

` + "`cmd/packluminarium`" + ` writes this file from the lists built into Luminarium, so the two always
agree. [NOTICE.md](NOTICE.md) says what each licence covers.

## Photographs

Each is made smaller and is otherwise unchanged; one marked "cropped" shows a part of the picture
alone. Each is linked to the page that publishes it and to its licence. A picture in the public
domain has no licence to link: its page says why it is free.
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

// named are the sources of everything built in but the photographs.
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
	return out
}

// Credits are the sources of everything built in with whoever made the photographs, as
// SOURCES.md says it (FR-004).
func Credits(all packed.All) string {
	return sources.Credited(sources.Heads{Photographs: photographsHead, Articles: articlesHead, Pages: pagesHead, Foot: recordsHead}, Shots(all), named(all))
}
