package application

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"luminarium/internal/domain/collection"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/pixels"
	"luminarium/internal/domain/spectrum"
)

// FrontPage is what the front page shows: the object of the day and what the drawings on its
// tiles are made of, each photograph by its key.
type FrontPage struct {
	Day     DayTile
	Under   []string // the line of each of Subjects, in their order
	Lamps   []string // two light sources
	Pixels  *pixels.Layout
	Hues    []spectrum.Hue
	Laser   *mechanisms.Stage // one that shines
	Objects []string
	Years   []int // those of every moment
	Faces   []string
	Border  laboratory.Border
	Slits   []Curve // two slits over one, as on the card of their experiment
	Reach   float64 // how far those go to each side
	Panel   string  // what no page of this app can show (FR-034)
}

// What the tiles show, as the drawings have it.
var (
	lamps   = []string{"the-metropolitan-museum-of-1982-439-7", "national-museum-of-american-em-181797"}
	objects = []string{"the-metropolitan-museum-of-14-40-731", "cleveland-museum-of-art-1951-539", "national-museum-of-american-ph-315431"}
	faces   = []string{"faraday", "edison", "raman"}
	air     = laboratory.Border{From: 1, Beyond: 1.5, Angle: 50} // into glass
)

const (
	shining  = "ruby_laser"
	shinesAt = 5
	striped  = "rgb_stripe"
)

// TheFront is the front page.
func (d *Desk) TheFront() FrontPage {
	of := FrontPage{Day: d.objectOfTheDay(), Lamps: lamps, Pixels: d.Pixels.One(striped), Hues: d.Spectrum.Hues, Objects: objects, Border: air, Slits: cardCurves(), Reach: cardAside, Panel: panel}
	if drawn := d.Mechanisms.Drawn(shining); len(drawn) >= shinesAt {
		of.Laser = &drawn[shinesAt-1]
	}
	for _, id := range faces {
		if p := d.People.One(id); p != nil {
			of.Faces = append(of.Faces, p.Photograph())
		}
	}
	under := d.under()
	for _, s := range Subjects {
		of.Under = append(of.Under, under[s])
	}
	for _, m := range d.Moments.All() {
		of.Years = append(of.Years, m.Year)
	}
	return of
}

// DayTile is the object of the day as the front page shows it, with the first sentences its
// museum has of it. Its name is parted at its first "with", as the drawing has it: With is the
// rest, empty for none. Its ID is empty where no object has all it takes.
type DayTile struct{ ID, Name, With, Date, Museum, Told string }

// DayHeading stands over it.
const DayHeading = "Object of the day"

// The words told of it may have so many letters: fewer say too little, more do not fit.
const (
	leastTold = 40
	mostTold  = 180
)

// with parts a name.
const with = " with "

// toldOf are as many whole sentences of an object's museum as fit; empty where the first does
// not or says too little.
func toldOf(o *collection.Object) (told string) {
	if o.Words == nil {
		return ""
	}
	for _, s := range o.Words.Sentences {
		if longer := strings.TrimSpace(told + " " + s); utf8.RuneCountInString(longer) <= mostTold {
			told = longer
			continue
		}
		break
	}
	if utf8.RuneCountInString(told) < leastTold {
		return ""
	}
	return told
}

// forADay reports whether an object has all its place there takes: a strong photograph of an
// original and words that fit.
func forADay(o *collection.Object) bool {
	return o.Strong && o.Notice == "" && o.Picture != nil && toldOf(o) != ""
}

// objectOfTheDay goes by the date alone, so it stays all day and changes at midnight (FR-019).
func (d *Desk) objectOfTheDay() DayTile {
	of := d.Collection.Objects.Where(forADay)
	if len(of) == 0 {
		return DayTile{}
	}
	// By their IDs: a date mended in the data does not change the order of the days.
	slices.SortFunc(of, func(p, q *collection.Object) int { return cmp.Compare(p.ID, q.ID) })
	o := of[d.own.Today().Turn(len(of))]
	name, rest, parted := strings.Cut(o.Name, with)
	if parted {
		rest = strings.TrimSpace(with) + " " + rest
	}
	return DayTile{ID: o.ID, Name: name, With: rest, Date: or(o.Date, NotKnown), Museum: or(o.Museum, NotKnown), Told: toldOf(o)}
}
