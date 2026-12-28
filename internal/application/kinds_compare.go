package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/science"
)

// NotByMerit is said under the kinds side by side (FR-098).
const NotByMerit = "The kinds stand as you picked them, not by merit. Where no source gives a figure it says " + NotKnown + "."

// BesideKind is one of the kinds side by side or one to pick. Photo is the key of a photograph of it
// and Notice the word for what is no original; Drawn how it works, at the last of its stages. One
// with neither has no picture here.
type BesideKind struct {
	ID, Name, Under, Photo, Notice string
	Drawn                          *mechanisms.Stage
}

// KindsCompared are the kinds side by side; KindsToPick those to pick from.
type (
	KindsCompared = ComparePage[BesideKind]
	KindsToPick   = PickPage[BesideKind]
)

// KindsBeside are the displays side by side.
func (d *Desk) KindsBeside() Sides { return d.sidesOfKinds(&d.page.Displays) }

func (d *Desk) sidesOfKinds(at *KindsAt) Sides {
	return Sides{
		of: &at.Beside, place: &at.Place, fromNone: true,
		there: func(id string) bool { return d.Kinds.Kinds.One(id) != nil && d.Kinds.BranchOf(id) == kinds.Displays },
		show: func(to standing, id string) {
			switch at.View = SideBySideKinds; to {
			case picking:
				at.View = PickKind
			case alone:
				at.View, at.Kind = OneKind, id
			case gone:
				at.View = AllFamilies
			}
		},
	}
}

// CompareKinds puts the display showing beside those chosen before; from the page of all of them it
// shows those, else asks for the first.
func (d *Desk) CompareKinds() {
	id := ""
	if at := d.page.Displays; at.View == OneKind {
		id = at.Kind
	}
	d.KindsBeside().Start(id)
}

func (d *Desk) besideKinds() (of []*kinds.Kind) {
	for _, id := range d.KindsBeside().ids() {
		of = append(of, d.Kinds.Kinds.One(id))
	}
	return of
}

// besideKind is a kind with its own photograph and its drawing; that of its family is not of it.
func (d *Desk) besideKind(k *kinds.Kind) BesideKind {
	of, shown := BesideKind{ID: k.ID, Name: k.Name, Under: k.Line}, d.kindPicture(k)
	of.Drawn = shown.Drawn
	if p := shown.Photo; p != nil && p.Of == "" {
		of.Photo = p.Key
		if p.Notice != NotAPiece {
			of.Notice = p.Notice
		}
	}
	return of
}

// TheKindsCompared is the page of the kinds side by side while a is asked: a drawing before a
// photograph, for it says how each works.
func (d *Desk) TheKindsCompared(a Asking) KindsCompared {
	shown := func(k *kinds.Kind) BesideKind {
		of := d.besideKind(k)
		if of.Drawn != nil {
			of.Photo, of.Notice = "", ""
		}
		return of
	}
	return sideBySide(d.besideKinds(), a, shown, []besideRow[*kinds.Kind]{
		{"Picture", waysInWords},
		{lightFrom, func(k *kinds.Kind) string { return k.From }},
		{drivenBy, func(k *kinds.Kind) string { return k.Driven }},
		{firstKnown, func(k *kinds.Kind) string {
			if k.First == nil {
				return ""
			}
			return k.First.Date
		}},
		{"Pixels", func(k *kinds.Kind) string {
			var names []string
			for _, id := range k.Layouts {
				names = append(names, d.Pixels.One(id).Name)
			}
			return strings.Join(names, ", ")
		}},
		{"Luminance", func(k *kinds.Kind) string { return d.figureBeside(k, "luminance") }},
		{"Life", func(k *kinds.Kind) string { return d.figureBeside(k, "life") }},
		{"Light lost", func(k *kinds.Kind) string { return d.figureBeside(k, "loss of luminance") }},
	})
}

// waysInWords is how the picture of a kind reaches the eye.
func waysInWords(k *kinds.Kind) string {
	var of []string
	for _, w := range k.Ways {
		of = append(of, [kinds.Ways]string{"", "gives light itself", "lets light through", "sends light back", "throws it on a screen"}[w])
	}
	return strings.Join(of, " or ")
}

// inFewWords are the conditions of a figure as a narrow column tells them, by how its source does;
// its page has them in full.
var inFewWords = map[string]string{
	"after 1,000 hours; one report of 2008":       " after 1,000 hours; a television, 2008",
	"to half brightness; as things stood in 2008": " to half brightness, as of 2008",
}

// ofStar ends the conditions of what ENERGY STAR counted.
const ofStar = ", so not the whole market; highest luminance; entries of zero are taken as not given"

// figureBeside is what the sources give of a quantity for a kind, always with its conditions; empty
// where none gives it (FR-098).
func (d *Desk) figureBeside(k *kinds.Kind, quantity string) string {
	var out []string
	for _, of := range d.alikeOf(k) {
		if of[0].Quantity == quantity {
			out = append(out, inShort(of, k.Name))
		}
	}
	return strings.Join(out, "; ")
}

// inShort is one figure of a kind, else some that are alike, for a narrow column.
func inShort(of []*science.Figure, kind string) string {
	f := of[0]
	if strings.HasSuffix(f.Given, ofStar) {
		value, _, _ := strings.Cut(f.Value, ", middle ")
		return "highest: " + value + " " + f.Unit + "; " + atlas.Count(f.Count) + " ENERGY STAR " + f.Thing
	}
	value := withUnit(f)
	if len(of) > 1 {
		value = eachOf(of)
	} else if which := toldApart(f.Thing, kind); which != "" {
		value = which + ": " + value
	}
	if few, ok := inFewWords[f.Given]; ok {
		return value + few
	}
	return value + ", " + f.Given
}

// toldApart are the words of a figure's thing that its kind's name does not have, as its colour.
func toldApart(thing, kind string) string {
	var out []string
	named := strings.Fields(strings.ToLower(kind))
	for w := range strings.FieldsSeq(strings.ToLower(thing)) {
		if !slices.Contains(named, w) {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

// TheKindsToPick is the page that asks which kind stands beside the others, family by family.
func (d *Desk) TheKindsToPick() KindsToPick {
	of, place := d.besideKinds(), d.page.Displays.Place
	page, near := KindsToPick{Asks: "Which kind stands first?"}, ""
	if len(of) > 0 {
		page.Asks, near = "Which kind stands beside "+namesOfKinds(of)+"?", of[0].Family
	}
	if place < len(of) {
		page.Asks, near = "Which kind takes the place of "+of[place].Name+"?", of[place].Family
	}
	for _, f := range d.Kinds.FamiliesOf(kinds.Displays) {
		var some []BesideKind
		for _, k := range d.Kinds.Of(f.ID) {
			if !slices.Contains(of, k) {
				some = append(some, d.besideKind(k))
			}
		}
		page.add(f.Name+", "+atlas.Count(len(some)), some, func(k BesideKind) string { return k.ID }, f.ID == near)
	}
	return page
}

// namesOfKinds are their names in one line; one alone has room for the whole of its own.
func namesOfKinds(of []*kinds.Kind) string {
	if len(of) == 1 {
		return of[0].Name
	}
	var names []string
	for _, k := range of {
		names = append(names, atlas.Shortened(k.Name, fewLetters))
	}
	return atlas.InARow(names)
}

// What the pages of kinds side by side say of their photographs and drawings.
const (
	pickCredit   = "Kinds: " + credits.Wikipedia + "."
	pictured     = " Each photograph is credited on its kind's page."
	allSchematic = " Drawings: schematic."
	saidOfKinds  = "Words and figures: "
)

// creditOfKinds names the sources of what stands side by side.
func (d *Desk) creditOfKinds() string {
	var said []cited.Words
	for _, k := range d.besideKinds() {
		said = append(append(said, k.Words...), d.figureSources(k)...)
	}
	var from []string
	for _, s := range shares("words and figures", said) {
		from = append(from, strings.TrimSuffix(strings.TrimPrefix(credits.Shared(s), saidOfKinds), "."))
	}
	line, drawn, photographs := saidOfKinds+strings.Join(from, "; ")+".", false, false
	for _, k := range d.TheKindsCompared(NothingAsked).Of {
		drawn, photographs = drawn || k.Drawn != nil, photographs || k.Photo != ""
	}
	if photographs {
		line += pictured
	}
	if drawn {
		line += allSchematic
	}
	return line
}
