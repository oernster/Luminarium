package application

import (
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/domain/text"

	"luminarium/internal/domain/collection"
	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/spectrum"
)

// NotAPiece is the word on a photograph of a kind that shows no museum's object (FR-022).
const NotAPiece = "Not a museum piece"

// KindPhoto is a photograph with what is told of it: Notice is the word for what is no original,
// Name what is on it. Under is the date and the museum of the object on it, whose page credits the
// photograph; it is the credit of one that shows no Object. Of is the family of one that is borrowed
// from it, which is not a picture of the kind.
type KindPhoto struct{ Key, Notice, Name, Under, Of, Object string }

// KindPicture is what shows a family or a kind: a photograph, a drawing of how it works at the last
// of its stages or its place on the axis, where neither is held. A kind may have the first two.
// Each is nil for none.
type KindPicture struct {
	Photo *KindPhoto
	Drawn *mechanisms.Stage
	Lies  *KindLies
}

// KindLies is where on the axis a kind of maser or laser stands, with how its source prints that.
type KindLies struct {
	Shown string
	At    []spectrum.Axis
	Hues  []spectrum.Hue
}

// KindTile is a family or a kind on a page of them. At is its place in the whole list; Line is how it
// gives light in a few words, Under how many kinds it has or its first date. Facts are for one with
// no picture.
type KindTile struct {
	At                int
	Name, Line, Under string
	Picture           KindPicture
	Facts             []atlas.Row
}

// KindsPage is the page either subject opens on (FR-020): the families under the headings of
// their ways, one heading that is empty for the light sources. Heading stands over Says; Count is how
// many kinds there are where Heading does not say so.
type KindsPage struct {
	Groups               []KindGroup
	Heading, Says, Count string
	Brief                string // the first sentence of Says alone
	Panel, Story         string
	Pixels               bool // it leads to the layouts of pixels
}

// KindGroup are the families of one way.
type KindGroup struct {
	Name  string
	Tiles []KindTile
}

const (
	fromTheFlame = "From the flame to the maser, then cold light and light in nature."
	mostOfThem   = "Each family stands where most of its kinds do."
	noLight      = " Liquid crystal gives no light: it lets light through or stops it."
	fourWays     = "Four ways"
	// The stories these subjects lead to.
	lampStory, displayStory = "electric-lighting", "displays"
)

// TheKinds is that page.
func (d *Desk) TheKinds() KindsPage {
	b := d.branch()
	many := atlas.HowMany(len(d.Kinds.In(b)), "kind")
	if b == kinds.Sources {
		return KindsPage{
			Groups: []KindGroup{{Tiles: d.familyTiles(d.Kinds.FamiliesOf(b))}}, Heading: many, Says: fromTheFlame, Brief: fromTheFlame,
			Panel: panel, Story: "The story of the electric lamp",
		}
	}
	of := KindsPage{Heading: fourWays, Says: mostOfThem + noLight, Brief: mostOfThem, Count: many, Panel: panel, Story: "The story of displays", Pixels: true}
	for w := kinds.Emits; w < kinds.Ways; w++ {
		of.Groups = append(of.Groups, KindGroup{Name: w.String(), Tiles: d.familyTiles(d.Kinds.InWay(w))})
	}
	return of
}

func (d *Desk) familyTiles(of []*kinds.Family) (out []KindTile) {
	for _, f := range of {
		out = append(out, KindTile{
			At: d.Kinds.Families.Place(f.ID), Name: f.Name, Line: f.Gives, Under: atlas.HowMany(len(d.Kinds.Of(f.ID)), "kind"),
			Picture: KindPicture{Photo: d.familyPhoto(f)},
		})
	}
	return out
}

// OpenFamily shows the family at a place among all; OpenKind a kind so.
func (d *Desk) OpenFamily(at int) { d.SeeFamily(d.Kinds.Families.All()[at].ID) }
func (d *Desk) OpenKind(at int)   { d.SeeKind(d.Kinds.Kinds.All()[at].ID) }

// SeeKindsStory shows the story of the subject showing from its start.
func (d *Desk) SeeKindsStory() {
	if d.branch() == kinds.Displays {
		d.SeeStory(displayStory, 0)
		return
	}
	d.SeeStory(lampStory, 0)
}

// objectPhoto is an object's photograph; nil where it has none.
func objectPhoto(o *collection.Object) *KindPhoto {
	if o == nil || o.Picture == nil {
		return nil
	}
	return &KindPhoto{
		Key: o.ID, Object: o.ID, Notice: o.Notice, Name: o.Name, Under: or(o.Date, noDate) + "; " + or(o.Museum, noMuseum) + creditedThere,
	}
}

// ownPhoto is a photograph of the kind itself; nil where there is none.
func ownPhoto(k *kinds.Kind) *KindPhoto {
	if k == nil || k.Picture == nil {
		return nil
	}
	return &KindPhoto{Key: k.Photograph(), Notice: NotAPiece, Name: text.Capital(k.Shows), Under: credits.Picture("Photograph", k.Picture)}
}

// familyPhoto is that of a family's object, else of one of its kinds.
func (d *Desk) familyPhoto(f *kinds.Family) *KindPhoto {
	if p := objectPhoto(d.Collection.Objects.One(f.Object)); p != nil {
		return p
	}
	return ownPhoto(d.Kinds.Kinds.One(f.Kind))
}

// kindPicture is what shows a kind. One with nothing of its own has a picture of its family, which
// says so.
func (d *Desk) kindPicture(k *kinds.Kind) (of KindPicture) {
	if of.Photo = objectPhoto(d.Collection.Objects.One(k.Object)); of.Photo == nil {
		of.Photo = ownPhoto(k)
	}
	for _, id := range k.Mechanisms {
		if all := d.staged(id); len(all) > 0 {
			of.Drawn = &all[len(all)-1]
			break
		}
	}
	if of.Photo != nil || of.Drawn != nil {
		return of
	}
	for _, id := range k.Lasers {
		if l := d.Lasers.One(id); len(l.Lies) > 0 {
			of.Lies = &KindLies{Shown: l.Shown, At: l.Lies, Hues: d.Spectrum.Hues}
			return of
		}
	}
	f := d.Kinds.Families.One(k.Family)
	if of.Photo = d.familyPhoto(f); of.Photo != nil {
		of.Photo.Of = f.Name
	}
	return of
}

// FamilyPage is one family with its kinds (FR-020). Label stands before what it Gives.
type FamilyPage struct {
	Label, Gives string
	Tiles        []KindTile
	Count        string
	Said         []string // of the first of its kinds
	Panel        string
	Objects      bool // some are of its kinds
}

const (
	givesLight    = "How it gives light"
	givesNone     = "What it gives"
	givesPictures = "How it makes its picture"
	notLight      = "not light" // is said of what gives microwaves
	cameras       = "The colours are the camera's. "
	lightFrom     = "Light from"
	wavesFrom     = "Waves from"
	drivenBy      = "Driven by"
	noDate        = "date " + NotKnown
	creditedThere = "; credited on its page"
	noMuseum      = "museum " + NotKnown
)

// TheFamily is that page.
func (d *Desk) TheFamily() FamilyPage {
	b := d.branch()
	f := d.Kinds.Families.One(d.page.kindsAt(b).Family)
	of, all, n := FamilyPage{Label: givesLight, Gives: f.Gives, Panel: cameras + panel}, d.Kinds.Of(f.ID), 0
	switch {
	case b == kinds.Displays:
		of.Label = givesPictures
	case strings.Contains(f.Gives, notLight):
		of.Label = givesNone
	}
	for _, k := range all {
		n += len(d.Collection.OfKind(k.ID))
		tile := KindTile{At: d.Kinds.Kinds.Place(k.ID), Name: k.Name, Line: k.Line, Under: firstOf(k, noDate), Picture: d.kindPicture(k)}
		if p := tile.Picture.Photo; p != nil {
			tile.Picture.Drawn = nil // a tile has room for one
			if p.Of != "" {
				tile.Picture.Photo = nil // the family's stands on the page before
			}
		}
		if tile.Picture == (KindPicture{}) {
			tile.Facts = lightOf(k)
		}
		of.Tiles = append(of.Tiles, tile)
	}
	of.Count, of.Objects = atlas.HowMany(len(all), "kind")+", "+atlas.HowMany(n, "object"), n > 0
	of.Said = sentences(all[0].Words)
	return of
}

// SeeObjectsOfFamily shows the objects of all the kinds of the family showing.
func (d *Desk) SeeObjectsOfFamily() {
	var of keyed.Names
	for _, k := range d.Kinds.Of(d.page.kindsAt(d.branch()).Family) {
		if len(d.Collection.OfKind(k.ID)) > 0 {
			of = of.Turned(k.ID)
		}
	}
	d.SeeObjectsOf(Choice{Kind: of})
}

// firstOf is a kind's first date with what it is the date of; none where no source has one.
func firstOf(k *kinds.Kind, none string) string {
	switch {
	case k.First == nil:
		return none
	case k.First.Of == "":
		return k.First.Date
	}
	return k.First.Date + ", " + k.First.Of
}

// lightOf says where a kind's light comes from and what drives it.
func lightOf(k *kinds.Kind) []atlas.Row {
	label := lightFrom
	if strings.Contains(k.From, notLight) {
		label = wavesFrom
	}
	return []atlas.Row{{Label: label, Value: or(k.From, NotKnown)}, {Label: drivenBy, Value: or(k.Driven, NotKnown)}}
}
