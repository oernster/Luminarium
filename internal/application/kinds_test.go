package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "luminarium/internal/application"
	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/spectrum"
)

// everyFamily shows each family of both subjects in the order of its tiles.
func (d desk) everyFamily(see func(of KindTile)) {
	for _, s := range []Subject{Light, Displays} {
		d.Show(s)
		for _, g := range d.TheKinds().Groups {
			for _, f := range g.Tiles {
				d.OpenFamily(f.At)
				see(f)
			}
		}
	}
}

// everyKind shows each kind of both subjects.
func (d desk) everyKind(see func(k *kinds.Kind, of KindPage)) {
	all := d.Kinds.Kinds.All()
	for i := range all {
		d.SeeKind(all[i].ID)
		see(&all[i], d.TheKind())
	}
}

// here is where the reader is in the subject showing.
func (d desk) here() KindsAt {
	if d.Page().Subject == Displays {
		return d.Page().Displays
	}
	return d.Page().Light
}

// FR-020: the light sources open on their families from the flame to the maser, then cold light and
// light in nature; the displays on theirs by the way that the picture reaches the eye.
func TestTheFamilies(t *testing.T) {
	t.Parallel()
	d := opened()
	said := func(s Subject) (all string) {
		d.Show(s)
		for _, g := range d.TheKinds().Groups {
			all += g.Name + ":"
			for _, f := range g.Tiles {
				all += " " + f.Name + ","
			}
		}
		return all
	}
	same(t, "the light sources", said(Light), ": Flame and fuel, Heated solids, Electric arc, Glowing filament, Discharge in a gas, With a phosphor, Light from solids, Laser, Maser, Cold light, Light in nature,")
	of := d.TheKinds()
	same(t, "what is said of them", of.Heading+". "+of.Says, "59 kinds. From the flame to the maser, then cold light and light in nature.")
	same(t, "no layouts of pixels", of.Pixels, false)
	same(t, "the displays", said(Displays), "Give light: Tubes, Light-emitting diodes, Gas and field panels,Let it through: Liquid crystal,Send it back: Characters and signs, Paper-like,Throw it: Projection, Near the eye, in depth,")
	of = d.TheKinds()
	same(t, "what is said of those", of.Heading+", "+of.Count+". "+of.Says, "Four ways, 39 kinds. Each family stands where most of its kinds do. Liquid crystal gives no light: it lets light through or stops it.")
	same(t, "their layouts of pixels", of.Pixels, true)
}

// FR-020: the number of kinds on a tile is that of the data; every kind is reached from one family.
// FR-034: the panel's sentence stands on each of these pages.
func TestEveryKindIsReachedFromOneFamily(t *testing.T) {
	t.Parallel()
	d := opened()
	reached := map[string]int{}
	d.everyFamily(func(f KindTile) {
		n, of := 0, d.TheFamily()
		for _, k := range d.Kinds.Kinds.All() {
			if d.Kinds.Families.One(k.Family).Name == f.Name {
				n++
			}
		}
		same(t, f.Name, f.Under, atlas.HowMany(n, "kind"))
		same(t, "its tiles", len(of.Tiles), n)
		same(t, "its count", strings.HasPrefix(of.Count, f.Under+", "), true)
		same(t, "how it does", of.Gives, f.Line)
		same(t, "something is told", len(of.Said) > 0, true)
		same(t, "the panel", strings.HasSuffix(of.Panel, neither), true)
		family := d.here().Family
		for _, k := range of.Tiles {
			d.OpenKind(k.At)
			same(t, "a tile opens", d.Head().Title, k.Name)
			reached[d.here().Kind]++
			d.SeeFamily(family)
		}
	})
	for _, k := range d.Kinds.Kinds.All() {
		same(t, k.ID+" is on one page", reached[k.ID], 1)
	}
}

const neither = "This panel shows neither the true colour nor the brightness of light."

// FR-020: the page of the maser says microwaves and no light.
func TestAMaserGivesNoLight(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, want := range map[string]string{"maser": "What it gives: microwaves, not light", "laser": "How it gives light: stimulated emission", "projection": "How it makes its picture: a picture thrown on a screen"} {
		d.SeeFamily(id)
		of := d.TheFamily()
		same(t, id, of.Label+": "+of.Gives, want)
	}
	d.SeeKind("ammonia-maser")
	same(t, "a maser", d.TheKind().Facts[0], atlas.Row{Label: "Waves from", Value: "ammonia molecules: microwaves, not light"})
	d.SeeKind("limelight")
	same(t, "a source", d.TheKind().Facts[0], atlas.Row{Label: "Light from", Value: "a cylinder of quicklime made to glow"})
}

// FR-021: the page of the OLED has how it makes its picture, its first date, its words and its
// figures; it leads to the OLED stack, to electroluminescence and to a person, a moment and its pixels.
func TestTheOLED(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeKind("oled")
	of := d.TheKind()
	same(t, "its facts", fmt.Sprint(of.Facts), "[{Light from  the films themselves  false} {Driven by  a direct current through thin organic films  false} {First known  1987  false}]")
	same(t, "its words", strings.HasPrefix(of.Said[0], "An organic light-emitting diode (OLED)"), true)
	same(t, "its drawing", of.Picture.Drawn.Name, "light leaves through the clear side")
	same(t, "one of each sort first", strings.Join(of.Ways[:5], "; "), "Mechanism: OLED stack; Science: Light from a semiconductor; Person: Ching Wan Tang; Moment: Tang and Van Slyke's practical OLED; Pixels: Diamond")
	same(t, "there are objects and an article", of.Objects && of.Article, true)
	d.FollowKind(0)
	same(t, "the stack", d.here().Mechanism, "oled")
	d.SeeKind("oled")
	d.FollowKind(1)
	same(t, "the science", d.Page().Science.Principle, "electroluminescence")
}

// FR-021, FR-024: each way of every kind and of every mechanism leads to a page of its sort, with
// the name it was given.
func TestWhereTheWaysLead(t *testing.T) {
	t.Parallel()
	d := opened()
	follow := func(ways []string, again func()) {
		for i, name := range ways {
			d.FollowKind(i)
			p, at, sort := d.Page(), d.here(), strings.SplitN(name, ": ", 2)
			got := map[string]func() string{
				"Mechanism": func() string { return d.Mechanisms.One(at.Mechanism).Name },
				"Kind":      func() string { return d.Kinds.Kinds.One(at.Kind).Name },
				"Science":   func() string { return d.Science.One(p.Science.Principle).Title },
				"Person":    func() string { return d.People.One(p.People.Person).Name },
				"Moment":    func() string { return d.Moments.One(p.Timeline.Moment).Label },
				"Laser":     func() string { return d.Lasers.One(p.Lasers.Laser).Name },
				"Pixels":    func() string { same(t, "the pixels", d.OnPixels(), true); return sort[1] },
			}[sort[0]]()
			same(t, "where the way leads", got, sort[1])
			again()
		}
	}
	d.everyKind(func(k *kinds.Kind, of KindPage) { follow(of.Ways, func() { d.SeeKind(k.ID) }) })
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		follow(d.TheMechanism().Ways, func() { d.SeeMechanism(m.ID) })
	}
}

// FR-022: every kind has an object or says that there is none here; what is shown of it is never
// passed off as more than it is.
func TestAnObjectOrTheWords(t *testing.T) {
	t.Parallel()
	d := opened()
	d.everyKind(func(k *kinds.Kind, of KindPage) {
		none := slices.Contains(of.Facts, atlas.Row{Label: "Objects", Value: NotAnObject})
		same(t, k.ID+" has an object or says so", none, !of.Objects)
		pic := of.Picture
		if pic == (KindPicture{}) {
			t.Errorf("%s has an empty picture", k.ID)
		}
		p := pic.Photo
		if p == nil {
			return
		}
		same(t, k.ID+" names what is on its photograph", p.Name != "" && p.Under != "", true)
		if p.Object == "" {
			same(t, k.ID+" is told to be no piece", p.Notice, NotAPiece)
			same(t, k.ID+" says what is on it", strings.EqualFold(p.Name, k.Shows) || strings.EqualFold(p.Name, d.shows(p.Key)), true)
		}
		if k.Object == "" && k.Picture == nil {
			same(t, k.ID+" says whose photograph it is", p.Of, d.Kinds.Families.One(k.Family).Name)
		} else {
			same(t, k.ID+" has its own", p.Of, "")
		}
	})
}

// shows is what is on the photograph of the kind that has one of this key.
func (d desk) shows(key string) string {
	return d.Kinds.Kinds.One(strings.TrimPrefix(key, "kind-")).Shows
}

// FR-020, FR-022: no tile is empty: it has a photograph, a drawing, its place among the waves or a
// few facts, one of them.
func TestNoTileIsEmpty(t *testing.T) {
	t.Parallel()
	d := opened()
	d.everyFamily(func(f KindTile) {
		same(t, f.Name+" has a photograph", f.Picture.Photo != nil, true)
		for _, k := range d.TheFamily().Tiles {
			n := 0
			for _, has := range []bool{k.Picture.Photo != nil, k.Picture.Drawn != nil, k.Picture.Lies != nil, len(k.Facts) > 0} {
				if has {
					n++
				}
			}
			same(t, k.Name+" shows one thing", n, 1)
			same(t, k.Name+" borrows nothing", k.Picture.Photo != nil && k.Picture.Photo.Of != "", false)
		}
	})
}

// FR-021: a tap on a photograph opens its object, one on a drawing its mechanism; the buttons lead
// to the objects and to the story.
func TestWhatElseAKindLeadsTo(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeKind("oled")
	d.SeeDrawn()
	same(t, "the drawing", d.here().Mechanism, "oled")
	d.SeeKind("oled")
	d.SeePictured()
	same(t, "the photograph", d.Page().Collection.Object, d.Kinds.Kinds.One("oled").Object)
	d.SeeKind("oled")
	d.SeeObjectsOfKind()
	same(t, "the objects", d.Page().Collection.Choice, Choice{Kind: "oled"})
	d.SeeFamily("electric-arc")
	n := 0
	for _, k := range d.Kinds.Of("electric-arc") {
		n += len(d.Collection.OfKind(k.ID))
	}
	same(t, "their number", strings.HasSuffix(d.TheFamily().Count, atlas.HowMany(n, "object")), true)
	d.SeeObjectsOfFamily()
	for _, k := range d.Kinds.Of("electric-arc") {
		same(t, k.ID+" is among the objects", d.Page().Collection.Choice.Kind.Has(k.ID), len(d.Collection.OfKind(k.ID)) > 0)
	}
	for s, story := range map[Subject]string{Light: "electric-lighting", Displays: "displays"} {
		d.Show(s)
		d.SeeKindsStory()
		same(t, "the story", d.Page().Timeline, TimelineAt{View: OneStory, Story: story})
	}
}

// FR-027: a liquid crystal lit by diodes has its light from behind and is no display of diodes; the
// film of quantum dots stands with the liquid crystals, never with what gives its own light.
func TestALiquidCrystalGivesNoLight(t *testing.T) {
	t.Parallel()
	d := opened()
	for id, from := range map[string]string{"led-lcd": "light-emitting diodes behind or beside the panel", "qd-display": "blue light turned to red and green by tiny crystals"} {
		d.SeeKind(id)
		of := d.TheKind()
		same(t, id, of.Facts[0], atlas.Row{Label: "Light from", Value: from})
		family := d.Kinds.Families.One(d.Kinds.Kinds.One(id).Family)
		same(t, id+" stands with", family.Name, "Liquid crystal")
		same(t, id+" does not give light", family.Way, kinds.LetsThrough)
	}
	d.SeeKind("led-lcd")
	same(t, "what its source says", strings.Contains(strings.Join(d.TheKind().Said, " "), "they are not truly LED displays"), true)
}

// FR-005, FR-022: what has no page, no photograph and no date of its own says so. A kind of which
// nothing is held stands by its place on the axis, one with no place there by a picture of its family.
func TestAKindOfWhichNothingIsHeld(t *testing.T) {
	t.Parallel()
	from := []kinds.Kind{
		{ID: "bare", Name: "Bare", Family: "f"}, {ID: "seen", Name: "Seen", Family: "f", Lasers: []string{"vcsel"}},
		{ID: "dated", Name: "Dated", Family: "f", Driven: "a crank", First: &kinds.First{Date: "1900"}},
	}
	all := opened().Sources
	all.Kinds = kinds.New([]kinds.Family{{ID: "f", Name: "Family", Gives: "a glow"}}, from)
	all.Mechanisms = mechanisms.New(nil, nil)
	d := opened()
	d.Sources = all
	d.SeeKind("bare")
	of := d.TheKind()
	same(t, "all of it", of.Picture, KindPicture{})
	same(t, "its facts", fmt.Sprint(of.Facts), "[{Light from  not known  false} {Driven by  not known  false} {First known  not known  false} {Objects  no object of this kind here  false}]")
	d.SeeKind("seen")
	lies := d.TheKind().Picture.Lies
	same(t, "its place", lies.Shown, "650 to 1300 nm")
	same(t, "on the axis", lies.At[0], spectrum.Axis(d.Lasers.One("vcsel").Lies[0]))
	d.SeeKind("dated")
	same(t, "its date", d.TheKind().Facts[2].Value, "1900")
}
