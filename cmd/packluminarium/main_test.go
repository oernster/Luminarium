package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/sourcekit"

	"luminarium/internal/infrastructure/packed"
	"luminarium/internal/infrastructure/sources"
)

const (
	aPage    = "https://example.com/lamps"
	aPicture = "https://example.com/lamp.jpg"
)

// bench is a packer of two objects, written as the files of the data are. Each plant is a pair of
// words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	shot := sourcekit.Photograph(t)
	has := sourcekit.Site{Article: shared.Page{Title: "Lamp", Plain: "Alampgiveslight."}, At: map[string]string{aPage: "<p>It was made of a rush.</p>", aPicture: shot}}
	list := strings.NewReplacer(append(plant, "SHOT", pinned.Sum([]byte(shot)))...).Replace(`[{"ID": "lamp", "Name": "A lamp", "Family": "all",
"Words": {"Sentences": ["A lamp gives light."], "From": {"Name": "Wikipedia: Lamp", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}},
"Picture": {"File": "Lamp.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}},
{"ID": "reed", "Name": "A reed light", "Family": "all", "Words": {"Sentences": ["It was made of a rush."], "From": {"Name": "A page", "Address": "` + aPage + `", "Licence": "CC0"}}}]`)
	files := map[string]string{}
	for _, name := range packed.Lists {
		body := "[]"
		switch name {
		case packed.ObjectsFile:
			body = list
		case packed.GroupsFile:
			body = `[{"ID": "all", "Name": "All"}]`
		}
		files[name] = body
	}
	all, err := packed.Read(os.DirFS(sourcekit.Files(t, files)))
	if err != nil {
		t.Fatal(err)
	}
	return packer{Holding: sourcekit.Holding(t, has), all: all}
}

// FR-004, FR-011: a good list passes each part, makes its photographs alone and writes its
// credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	sourcekit.Good{In: packed.Photographs, Key: "lamp", Credit: "| A lamp | "}.Passes(t, p.Holding, p.parts())
}

// Whatever its source does not have stops the part that checks it, with the name of what it is
// of; a page that answers no program is told to be for an eye.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	sourcekit.Found(t, func(plant ...string) []shared.Part { return bench(t, plant...).parts() }, map[string]sourcekit.Fault{
		"a sentence":          {Part: "articles", Of: "lamp", Plant: []string{"A lamp gives light.", "A lamp gives music."}},
		"a revision":          {Part: "articles", Of: "lamp", Plant: []string{`"Revision": 7`, `"Revision": 8`}},
		"a page's sentence":   {Part: "pages", Of: "reed", Plant: []string{"It was made of a rush.", "It was made of wax."}},
		"a page":              {Part: "pages", Of: "nothing is at", Plant: []string{aPage, aPage + "2"}},
		"a picture's sum":     {Part: "photographs", Of: "lamp", Plant: []string{"SHOT", pinned.Sum([]byte("another"))}},
		"a picture's licence": {Part: "photographs", Of: "lamp", Plant: []string{"Public domain", "CC BY-NC 4.0"}},
	})
	if says, err := bench(t, aPage, "http://n2t.net/ark:/65665/1").pages(context.Background()); err != nil || !strings.Contains(says, "0 sentences stand in their pages; 1 are for an eye") {
		t.Errorf("a page that answers no program is answered with %q, %v", says, err)
	}
}

// FR-004, FR-011: the fonts have every letter of the words built in, so none is drawn as a box.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	held := atlaskit.Letters(t, "a brush (筆)")
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range sources.Words(all) {
		held(w.Of, append(w.Sentences, w.From.Name)...)
	}
	for _, o := range all.Collection.Objects.All() {
		held(o.ID, o.Name, o.Maker, o.Date, o.Place, o.Materials, o.Size, o.Museum, o.Number)
	}
	for _, f := range all.Kinds.Families.All() {
		held(f.ID, f.Name, f.Gives)
	}
	for _, k := range all.Kinds.Kinds.All() {
		held(k.ID, append(k.Also, k.Name, k.Driven, k.From, k.Line, k.Shows)...)
		if k.First != nil {
			held(k.ID, k.First.Date, k.First.Of)
		}
	}
	for _, m := range all.Mechanisms.All() {
		held(m.ID, m.Name, m.Unlike)
		for _, s := range all.Mechanisms.Drawn(m.ID) {
			held(m.ID, s.Name)
			for _, l := range s.Labels {
				held(m.ID, l.Words)
			}
		}
	}
	for _, v := range all.Pixels.All() {
		held(v.ID, v.Name, v.Whole, v.Chosen)
	}
	for _, b := range all.Spectrum.All() {
		held(b.ID, b.Name, b.Range)
		for _, c := range all.Spectrum.Of(b.ID) {
			held(b.ID, c.Given)
		}
		for _, e := range b.Firsts {
			held(b.ID, e.What, e.Year, e.Who)
		}
	}
	for _, f := range all.Lasers.All() {
		held(f.ID, f.Name, f.Short, f.Sort, f.Medium, f.Shown, f.Runs)
	}
	for _, m := range all.Moments.All() {
		held(m.ID, m.Label, m.Date, m.Place)
		if m.Record != nil {
			held(m.ID, m.Record.Number, m.Record.Title, m.Record.Date)
		}
	}
	for _, p := range all.People.All() {
		held(p.ID, p.Name, p.Role, p.Life, p.Place, p.Disputed)
	}
	for _, p := range all.Science.All() {
		if held(p.ID, p.Title); p.Formula != nil {
			held(p.ID, p.Formula.Text)
			for _, l := range p.Formula.Letters {
				held(p.ID, l.Letter, l.Means, l.Unit)
			}
		}
	}
	for _, v := range all.Science.Figures.All() {
		held(v.ID, v.Thing, v.Quantity, v.Value, v.Unit, v.Of, v.Given, v.Said, v.From.Name)
	}
	for _, s := range sources.Shots(all) {
		held(s.Key, s.Maker, s.Licence)
	}
}
