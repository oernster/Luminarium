package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/infrastructure/packed"
	"luminarium/internal/infrastructure/sources"
)

const (
	aPage    = "https://example.com/lamps"
	aPicture = "https://example.com/lamp.jpg"
)

// site holds an article at revision 7 with what is at each address.
type site map[string]string

// Page answers shared.Pages.
func (site) Page(_ context.Context, revision int64) (shared.Page, error) {
	if revision != 7 {
		return shared.Page{}, errors.New("no such revision")
	}
	return shared.Page{Title: "Lamp", Plain: "Alampgiveslight."}, nil
}

// Bytes answers shared.Bytes.
func (s site) Bytes(_ context.Context, link string) ([]byte, error) {
	if body, ok := s[link]; ok {
		return []byte(body), nil
	}
	return nil, errors.New("nothing is at " + link)
}

// bench is a packer of two objects, written as the files of the data are. Each plant is a pair of
// words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	var shot bytes.Buffer
	if err := jpeg.Encode(&shot, image.NewRGBA(image.Rect(0, 0, 30, 20)), nil); err != nil {
		t.Fatal(err)
	}
	has := site{aPage: "<p>It was made of a rush.</p>", aPicture: shot.String()}
	list := strings.NewReplacer(append(plant, "SHOT", pinned.Sum(shot.Bytes()))...).Replace(`[{"ID": "lamp", "Name": "A lamp", "Family": "all",
"Words": {"Sentences": ["A lamp gives light."], "From": {"Name": "Wikipedia: Lamp", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}},
"Picture": {"File": "Lamp.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}},
{"ID": "reed", "Name": "A reed light", "Family": "all", "Words": {"Sentences": ["It was made of a rush."], "From": {"Name": "A page", "Address": "` + aPage + `", "Licence": "CC0"}}}]`)
	in := t.TempDir()
	for _, name := range packed.Lists {
		body := "[]"
		switch name {
		case packed.ObjectsFile:
			body = list
		case packed.GroupsFile:
			body = `[{"ID": "all", "Name": "All"}]`
		}
		if err := os.WriteFile(filepath.Join(in, name), []byte(body), readable); err != nil {
			t.Fatal(err)
		}
	}
	all, err := packed.Read(os.DirFS(in))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	return packer{all: all, wiki: has, from: has, folder: out, credits: filepath.Join(out, "SOURCES.md"), lacking: filepath.Join(out, "lacking.txt")}
}

// FR-004, FR-011: a good list passes each part, makes its photographs alone and writes its
// credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	stale := filepath.Join(p.folder, packed.Photographs, "gone.jpg")
	if err := errors.Join(os.MkdirAll(filepath.Dir(stale), 0o755), os.WriteFile(stale, nil, readable)); err != nil {
		t.Fatal(err)
	}
	if err := p.run(context.Background(), ""); err != nil {
		t.Error(err)
	}
	there, err := os.ReadDir(filepath.Dir(stale))
	if err != nil || len(there) != 2 || there[0].Name() != "lamp-small.jpg" || there[1].Name() != "lamp.jpg" {
		t.Errorf("the photographs are %v, %v", there, err)
	}
	if text, err := os.ReadFile(p.credits); err != nil || !strings.Contains(string(text), "| A lamp | ") {
		t.Errorf("the credits are not written: %v", err)
	}
}

// Whatever its source does not have stops the part that checks it, with the name of what it is
// of; a page that answers no program is told to be for an eye.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		part, of string
		plant    []string
	}{
		"a sentence":          {"articles", "lamp", []string{"A lamp gives light.", "A lamp gives music."}},
		"a revision":          {"articles", "lamp", []string{`"Revision": 7`, `"Revision": 8`}},
		"a page's sentence":   {"pages", "reed", []string{"It was made of a rush.", "It was made of wax."}},
		"a page":              {"pages", "nothing is at", []string{aPage, aPage + "2"}},
		"a picture's sum":     {"photographs", "lamp", []string{"SHOT", pinned.Sum([]byte("another"))}},
		"a picture's licence": {"photographs", "lamp", []string{"Public domain", "CC BY-NC 4.0"}},
	} {
		if err := bench(t, c.plant...).run(context.Background(), c.part); err == nil || !strings.Contains(err.Error(), c.of) || !strings.HasPrefix(err.Error(), c.part) {
			t.Errorf("%s is answered with %v", name, err)
		}
	}
	if err := bench(t).run(context.Background(), "none"); err == nil || !strings.Contains(err.Error(), "photographs") {
		t.Errorf("a part that is none is answered with %v", err)
	}
	if says, err := bench(t, aPage, "http://n2t.net/ark:/65665/1").pages(context.Background()); err != nil || !strings.Contains(says, "0 sentences stand in their pages; 1 are for an eye") {
		t.Errorf("a page that answers no program is answered with %q, %v", says, err)
	}
}

// A photograph that is not there stops the packing. Only where it is told to does it go on without
// one, which it names; a run that has all takes the names away.
func TestALackingPhotograph(t *testing.T) {
	t.Parallel()
	p := bench(t, aPicture, aPicture+"2")
	if err := p.run(context.Background(), "photographs"); err == nil || !strings.Contains(err.Error(), "lamp") {
		t.Errorf("the released packing goes on: %v", err)
	}
	p.goesOn = true
	if err := p.run(context.Background(), "photographs"); err != nil {
		t.Error(err)
	}
	if named, err := os.ReadFile(p.lacking); err != nil || string(named) != "lamp\n" {
		t.Errorf("%q is named, %v", named, err)
	}
	whole := bench(t)
	whole.lacking = p.lacking
	if err := whole.run(context.Background(), "photographs"); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(p.lacking); !os.IsNotExist(err) {
		t.Errorf("the names stay when none is lacking: %v", err)
	}
}

// FR-004, FR-011: the fonts have every letter of the words built in, so none is drawn as a box.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	has := atlas.Has(fonts)
	lacks := func(words string) bool { return strings.ContainsFunc(words, func(r rune) bool { return !has(r) }) }
	if !lacks("a brush (筆)") {
		t.Error("a letter no font has goes unseen")
	}
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	held := func(who string, words ...string) {
		for _, w := range words {
			if lacks(w) {
				t.Errorf("%s: %q cannot be drawn", who, w)
			}
		}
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
