package application

import (
	"fmt"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"luminarium/internal/domain/lasers"
	"luminarium/internal/domain/spectrum"
)

// LasersView is a page of this subject. What is kept has its number, so a new one goes at the end.
type LasersView int

const (
	AllLasers LasersView = iota
	OneLaser
	lasersViews
)

// LasersAt is where the reader is among the families of masers and lasers. Laser is the ID of the
// one last looked at.
type LasersAt struct {
	View  LasersView
	Laser string
}

// lasersTopic is the desk as this subject uses it.
type lasersTopic struct{ ofSubject }

// laser is the family showing; nil on the page of them all.
func (d *Desk) laser() *lasers.Family {
	if d.page.Lasers.View != OneLaser {
		return nil
	}
	return d.Lasers.One(d.page.Lasers.Laser)
}

func (t lasersTopic) Heading() string {
	if f := t.laser(); f != nil {
		return f.Name
	}
	return Lasers.String()
}

func (t lasersTopic) Called() string { return t.Heading() }
func (t lasersTopic) Basis() string  { return sourced }

func (t lasersTopic) Credits() string {
	if f := t.laser(); f != nil {
		return t.laserCredits(f)
	}
	return "Words and figures: " + credits.Wikipedia + "."
}

func (t lasersTopic) Reading() string {
	if f := t.laser(); f != nil {
		return f.Article
	}
	return ""
}

func (t lasersTopic) Mend(p *Page) {
	at := &p.Lasers
	if at.View < 0 || at.View >= lasersViews || at.View == OneLaser && t.Desk.Lasers.One(at.Laser) == nil {
		at.View = AllLasers
	}
}

func (t lasersTopic) Enter() { t.page.Lasers.View = AllLasers }
func (t lasersTopic) Lead()  { t.Enter() }

// Step goes to the family before or after, round from the last to the first.
func (t lasersTopic) Step(n int) {
	if f := t.laser(); f != nil {
		t.page.Lasers.Laser = t.Desk.Lasers.Beside(f.ID, n)
	}
}

// laserThing is what starts the key of the notes on a family.
const laserThing = "laser-"

func (t lasersTopic) Matter() (atlas.Thing, bool) {
	f := t.laser()
	if f == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: laserThing + f.ID, Name: f.Name, Sort: Lasers.String()}, true
}

// Entries are the families under their names, the shorter one and those of their kind (FR-014).
func (t lasersTopic) Entries() (out []atlas.Findable[Page]) {
	for _, f := range t.Desk.Lasers.All() {
		also := []string{f.Medium}
		if f.Short != f.Name {
			also = append(also, f.Short)
		}
		if k := t.Kinds.Laser(f.ID); k != nil {
			also = append(also, k.Also...)
		}
		out = append(out, atlas.Findable[Page]{Name: f.Name, Under: Lasers.String(), Also: also, Page: Page{Subject: Lasers, Lasers: LasersAt{View: OneLaser, Laser: f.ID}}})
	}
	return out
}

func (t lasersTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, f := range t.Desk.Lasers.All() {
		of = append(of, f.Words...)
		for _, e := range f.Firsts {
			of = append(of, e.Words)
		}
	}
	for _, talk := range t.Desk.Lasers.Talk.All() {
		of = append(of, talk.Words...)
	}
	words = append(credits.Sources(of), "The wavelengths are those of the articles, as they print them. Where an article gives none the page says so.")
	if b := t.laserBorders(); b != nil {
		words = append(words, "The borders of the bands on the axis: "+b.Name+", "+b.Address+".")
	}
	return Lasers.String(), append(words, "The drawings of how a maser or a laser works are schematic and were made for Luminarium.")
}

// axisSource is the source whose borders the axis has.
const axisSource = "nasa-imagine-table"

func (d *Desk) laserBorders() *spectrum.Borders {
	for i := range d.Spectrum.Borders {
		if b := &d.Spectrum.Borders[i]; b.ID == axisSource {
			return b
		}
	}
	return nil
}

// laserTalk are the sentences said of all the lasers on one thing; none where there are none.
func (d *Desk) laserTalk(id string) []string {
	if talk := d.Lasers.Talk.One(id); talk != nil {
		return laserSentences(talk.Words)
	}
	return nil
}

// LaserTile is a family on the page of them all: Shown is its wavelength, Lies its places on the axis.
type LaserTile struct {
	Name, Shown string
	Lies        []spectrum.Axis
}

// LasersPage is the page of them all (FR-035). Where One is not nil it is that of a family (FR-036). Words are
// the letters that both names are made of; Told is where they are from.
type LasersPage struct {
	One   *LaserPage
	Words []LaserLetter
	Told  []string
	Story string
	Steps string
	Tiles []LaserTile
	Axis  spectrum.Axis // that of the tiles
	Hues  []spectrum.Hue
	Note  string
}

// LaserLetter is one with the word it stands for. The first two stand for the same place: one is the
// maser's, the other the laser's.
type LaserLetter struct{ Letter, Word string }

var laserLetters = []LaserLetter{{"M", "microwave"}, {"L", "light"}, {"A", "amplification by"}, {"S", "stimulated"}, {"E", "emission of"}, {"R", "radiation"}}

const (
	laserStory = "maser-and-laser"
	// laserOrigins is how many sentences tell where the two names are from.
	laserOrigins = 2
)

// laserAxis is the axis of the tiles: from 100 nm to 1 m.
var laserAxis = spectrum.Axis{From: 1e-7, To: 1}

// TheLasers is the page showing.
func (d *Desk) TheLasers() LasersPage {
	if f := d.laser(); f != nil {
		of := d.laserPage(f)
		return LasersPage{One: &of, Hues: d.Spectrum.Hues}
	}
	of := LasersPage{
		Words: laserLetters, Told: d.laserTalk(lasers.MaserFirst), Story: "The story of the maser and the laser", Axis: laserAxis, Hues: d.Spectrum.Hues,
		Note: "Each line runs from 100 nm to 1 m in powers of ten; its coloured part is what an eye sees. Light that nobody sees can still harm. Classes and limits exist; each laser's page says who sets them.",
	}
	of.Told = of.Told[:min(laserOrigins, len(of.Told))]
	if story := d.Moments.Stories.One(laserStory); story != nil {
		of.Steps = fmt.Sprintf("%d moments, from Einstein's theory to Gould's first patent", len(story.Moments))
	}
	for _, f := range d.Lasers.All() {
		of.Tiles = append(of.Tiles, LaserTile{Name: or(f.Short, f.Name), Shown: or(f.Shown, NotKnown), Lies: f.Lies})
	}
	return of
}

// SeeLaserTile shows a family by its place; SeeLaserStory the story of all of them; SeeStimulated the
// principle behind both; SeeRuby how the first laser works.
func (d *Desk) SeeLaserTile(i int) { d.SeeLaser(d.Lasers.All()[i].ID) }
func (d *Desk) SeeLaserStory()     { d.SeeStory(laserStory, 0) }
func (d *Desk) SeeStimulated()     { d.SeePrinciple(lasers.Stimulated) }
func (d *Desk) SeeRuby()           { d.SeeMechanism(shining) }
