package sources

import (
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/sources"

	"luminarium/internal/domain/collection"
	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/lasers"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/moments"
	"luminarium/internal/domain/optics"
	"luminarium/internal/domain/people"
	"luminarium/internal/domain/pixels"
	"luminarium/internal/domain/science"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/infrastructure/packed"
)

const wikiAt = "https://en.wikipedia.org/w/index.php?oldid=7"

var (
	wiki   = cited.Source{Name: cited.FromWiki + "Pen", Address: wikiAt, Licence: "CC BY-SA 4.0", Revision: 7}
	patent = cited.Source{Name: "United States patent 392,046", Address: "https://patents.google.com/patent/US392046A/en", Licence: "Public domain"}
	shot   = cited.Picture{File: "A|b.jpg", Address: "https://commons.wikimedia.org/wiki/File:A", Maker: "Somebody", Licence: "CC0", LicenceAddress: "https://creativecommons.org/publicdomain/zero/1.0/"}
)

// built is a small app with one of each. Every place a sentence may stand has one, by its
// number; every tells how many.
func built() (all packed.All, every int) {
	next := func() cited.Words {
		every++
		return cited.Words{Sentences: []string{strconv.Itoa(every) + "."}, From: wiki}
	}
	some := func() []cited.Words { return []cited.Words{next()} }
	ofObject := next()
	ofObject.From = patent
	free := shot
	free.Licence, free.LicenceAddress = "Public domain", ""
	return packed.All{
		Kinds:      kinds.New(nil, []kinds.Kind{{ID: "lamp", Name: "Lamp", Words: some(), First: &kinds.First{Words: next()}, Shows: "one that is lit", Picture: &shot}, {ID: "torch", First: &kinds.First{}}}),
		Collection: collection.New(nil, []collection.Object{{ID: "candle", Name: "A candle", Words: &ofObject, Picture: &shot}, {ID: "bare", Name: "A wick"}}),
		Mechanisms: mechanisms.New([]mechanisms.Mechanism{{ID: "arc", Explains: some(), History: some(), Disputed: some(), Forms: some(), Differ: some(), Parts: []mechanisms.Part{{Words: next()}}, Steps: []mechanisms.Step{{Words: next()}}}}, nil),
		Pixels:     pixels.New([]pixels.Layout{{ID: "stripe", Words: some()}}),
		Spectrum: spectrum.New([]spectrum.Band{{ID: "radio", Is: some(), Made: some(), Used: some(), Air: some(), Harm: some(), Found: some(), Firsts: []spectrum.Event{{Words: next()}, {}}}},
			[]spectrum.Borders{{Name: "NASA", Address: "https://nasa.gov/"}}, nil),
		Lasers:  lasers.New([]lasers.Family{{ID: "ruby", Words: some(), Firsts: []spectrum.Event{{Words: next()}}}}, []lasers.Talk{{ID: lasers.Safety, Words: some()}}),
		Moments: moments.New([]moments.Moment{{ID: "first", Words: some(), Others: []moments.Other{{Words: next()}, {Words: cited.Words{From: patent}}}, Record: &moments.Record{Number: "US 2", Address: "https://example.com/2"}}}, nil),
		People:  people.New([]people.Person{{ID: "loud", Name: "Loud", Words: some(), Credit: some(), Portrait: &people.Portrait{Picture: free, Part: [4]int{1, 2, 3, 4}}}, {ID: "nobody", Name: "Nobody"}}),
		Science: science.New([]science.Principle{{ID: "bend", Words: some(), Formula: &science.Formula{From: cited.Source{Name: cited.FromWiki + "Snell's law", Address: wikiAt}}}, {ID: "plain"}},
			[]science.Figure{{ID: "bulb", From: cited.Source{Name: "ENERGY STAR", Address: "https://energystar.gov/", Licence: "Public domain"}}}),
		Glasses:   []laboratory.Glass{{Name: "BK7", Source: "SCHOTT", Address: "https://example.com/bk7"}},
		Optics:    optics.New([]optics.Part{{ID: "lens", Words: some()}}),
		Detectors: optics.NewDetectors([]optics.Detector{{ID: "ccd", Words: some()}}, []optics.Saying{{ID: "raw", Words: some()}}),
	}, every
}

// FR-011: every sentence built in is one that is checked, wherever it stands.
func TestEverythingBuiltInIsChecked(t *testing.T) {
	t.Parallel()
	all, every := built()
	articles, pages := Passages(all)
	if n := sources.Sentences(articles); n != every-1 || len(pages) != 1 {
		t.Errorf("%d sentences of articles and %d of pages, of %d", n, len(pages), every)
	}
	for who, p := range articles {
		if p.Article != "Pen" || p.Revision != 7 {
			t.Errorf("%s is held to %v", who, p)
		}
	}
}

// FR-004: every photograph is made; the credits name each with its maker and licence, then every
// article, page, patent and measurement once.
func TestTheCreditsNameEverySource(t *testing.T) {
	t.Parallel()
	all, _ := built()
	var keys []string
	for _, s := range Shots(all) {
		keys = append(keys, s.Key)
	}
	if got := strings.Join(keys, " "); got != "candle kind-lamp portrait-loud" {
		t.Errorf("the photographs are %s", got)
	}
	text := Credits(all)
	for _, want := range []string{
		`| A candle | [A\|b.jpg](https://commons.wikimedia.org/wiki/File:A) | Somebody | [CC0](https://creativecommons.org/publicdomain/zero/1.0/) |`,
		"| Loud |", "| Somebody | Public domain, cropped |", "| Lamp: one that is lit |", "- [Pen](" + wikiAt + ")\n", "- [Snell's law](", "| [ENERGY STAR](https://energystar.gov/) | Public domain |", "| [NASA](https://nasa.gov/) |", "| [US 2](", "| [BK7: SCHOTT](",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the credits lack %q", want)
		}
	}
	if strings.Contains(text, "| A wick") || strings.Contains(text, "| Nobody") || strings.Count(text, "patent 392,046") != 1 {
		t.Error("a source is named twice or something with no photograph is listed")
	}
}
