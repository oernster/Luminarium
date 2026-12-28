package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"

	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/lasers"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/moments"
	"luminarium/internal/domain/spectrum"
)

// laserSays is which of a family's sentences, from 0, its page opens with, which of them say what it
// serves and which what drives it. A family that is not in laserTold opens with all of them.
type laserSays struct{ opens, serves, drives []int }

var laserTold = map[string]laserSays{
	"hydrogen-maser":  {opens: []int{0, 1}, serves: []int{2}},
	"ruby":            {opens: []int{1}, serves: []int{3}},
	"helium-neon":     {opens: []int{0, 1}, serves: []int{3}},
	"carbon-dioxide":  {opens: []int{1, 2}, serves: []int{0}},
	"ion":             {opens: []int{0, 1}, serves: []int{2}},
	"excimer":         {opens: []int{2, 3}, serves: []int{0}},
	"diode":           {opens: []int{0}, serves: []int{1}},
	"vcsel":           {opens: []int{1, 2}, serves: []int{0}},
	"quantum-cascade": {opens: []int{0}, serves: []int{1}},
	"nitrogen":        {opens: []int{1}, drives: []int{0}},
}

// laserPumped is the step of a mechanism that says what drives it, by the mechanism, from 0.
var laserPumped = map[string]int{shining: 1}

// LaserPassage is a heading with what is told under it.
type LaserPassage struct{ Head, Words string }

// LaserPicture is a photograph with what is on it and whose it is.
type LaserPicture struct{ Key, Notice, Words string }

// LaserBand is a part of the axis under one name.
type LaserBand struct {
	Name string
	Axis spectrum.Axis
}

// LaserPage is a family of masers or lasers (FR-036). Its picture is Stage, a drawing of how it works,
// or Photo; it has neither where none is held. Here says where on the axis it lies.
type LaserPage struct {
	ID       string
	Told     []string
	Facts    []atlas.Row
	Firsts   []atlas.Row
	Passages []LaserPassage
	Harm     string
	Stage    *mechanisms.Stage
	Schema   string // what stands under the drawing
	Photo    *LaserPicture
	Panel    string
	Axis     spectrum.Axis
	Bands    []LaserBand
	Lies     []spectrum.Axis
	Here     string
	Links    []string
	Works    bool // there is a page on how it works; Reads an article about it
	Reads    bool
}

// laserKind is a family as one of the kinds of light source; nil where it is none.
func (d *Desk) laserKind(f *lasers.Family) *kinds.Kind { return d.Kinds.Laser(f.ID) }

// laserStages is the stage that a laser's page shows, from 1: the one where its light comes out.
var laserStages = map[string]int{shining: 4, "ammonia_maser": 4}

// laserStage is the drawing of a family's page; nil where its mechanism has none.
func (d *Desk) laserStage(f *lasers.Family) *mechanisms.Stage {
	if drawn := d.Mechanisms.Drawn(f.Mechanism); len(drawn) > 0 {
		return &drawn[min(max(laserStages[f.Mechanism], 1), len(drawn))-1]
	}
	return nil
}

func (d *Desk) laserCredits(f *lasers.Family) string {
	end := ". Borders of the bands: NASA."
	if d.laserStage(f) != nil {
		end += " Drawn for Luminarium."
	}
	return "Words: " + credits.Line(d.laserWords(f)) + end
}

// laserWords are all that its page is told in.
func (d *Desk) laserWords(f *lasers.Family) []cited.Words {
	of := slices.Clone(f.Words)
	if talk := d.Lasers.Talk.One(lasers.Safety); talk != nil {
		of = append(of, talk.Words...)
	}
	return of
}

// isMaser says that a family gives microwaves and no light. The natural ones are masers by their sort
// alone.
func isMaser(f *lasers.Family) bool { return f.Maser || strings.HasSuffix(f.Sort, "maser") }

// laserComes is how the light of a family comes.
func laserComes(runs string) string {
	switch runs {
	case "":
		return NotKnown
	case "both":
		return "in pulses or without a break"
	case "continuous":
		return "without a break"
	}
	return strings.Replace(runs, "pulsed", "in pulses", 1)
}

func (d *Desk) laserPage(f *lasers.Family) LaserPage {
	all, says := laserSentences(f.Words), laserTold[f.ID]
	of := LaserPage{
		ID: f.ID, Told: all, Stage: d.laserStage(f), Panel: panel, Axis: spectrum.Whole, Lies: f.Lies, Works: f.Mechanism != "", Reads: f.Article != "", Links: d.laserWays(f).Names(),
		Schema: "Schematic, not to scale. " + panel,
	}
	if says.opens != nil {
		of.Told = laserPicked(all, says.opens)
	}
	light := "Its light comes"
	if isMaser(f) {
		light = "Its microwaves come"
	}
	of.Facts = []atlas.Row{atlas.Plain("Made of", or(f.Medium, NotKnown)), atlas.Plain("Wavelength", or(f.Shown, NotKnown)), atlas.Plain(light, laserComes(f.Runs))}
	if strings.HasSuffix(f.Shown, "Hz") {
		of.Facts[1].Label = "Frequency"
	}
	for _, e := range f.Firsts {
		of.Firsts = append(of.Firsts, atlas.Plain(text.Capital(e.What), e.Year))
	}
	of.Passages = []LaserPassage{{"Driven", d.laserDriven(f, laserPicked(all, says.drives))}, {"Served", or(strings.Join(laserPicked(all, says.serves), " "), NotKnown)}}
	of.Harm = strings.Join(append([]string{f.Harm()}, laserLimits(d.laserTalk(lasers.Safety))...), " ")
	if of.Stage == nil {
		of.Photo = d.laserPicture(d.laserKind(f))
	}
	of.Here = laserHere(f)
	of.Bands = d.laserBands()
	return of
}

// laserLimits are the sentences that say who sets the limits, by what they set (FR-037).
func laserLimits(of []string) (out []string) {
	for _, s := range of {
		if strings.Contains(s, `"classes"`) {
			out = append(out, s)
		}
	}
	return out
}

// laserDriven is what drives a family: a sentence of its own, that of its mechanism, else what its kind
// says in a few words.
func (d *Desk) laserDriven(f *lasers.Family, own []string) string {
	if len(own) > 0 {
		return strings.Join(own, " ")
	}
	if m := d.Mechanisms.One(f.Mechanism); m != nil {
		if at, ok := laserPumped[m.ID]; ok && at < len(m.Steps) {
			return strings.Join(m.Steps[at].Words.Sentences, " ")
		}
	}
	if k := d.laserKind(f); k != nil {
		return or(k.Driven, NotKnown)
	}
	return NotKnown
}

// laserHere says where a family lies on the axis, as far as its source gives a figure.
func laserHere(f *lasers.Family) string {
	switch {
	case len(f.Lies) > 0:
		return f.Shown + ": here"
	case f.Shown != "":
		return f.Shown + ": no figure is given"
	}
	return "Where it lies is not known."
}

// laserPicture is the photograph that a kind's page shows: of its object, else of the kind itself.
func (d *Desk) laserPicture(k *kinds.Kind) *LaserPicture {
	if k == nil {
		return nil
	}
	if o := d.Collection.Objects.One(k.Object); o != nil && o.Picture != nil {
		of := o.Name
		if o.Museum != "" {
			of += ", " + o.Museum
		}
		return &LaserPicture{Key: o.ID, Notice: o.Notice, Words: credits.Picture(of, o.Picture)}
	}
	if k.Picture == nil {
		return nil
	}
	return &LaserPicture{Key: k.Photograph(), Notice: NotAnObject, Words: credits.Picture(k.Shows, k.Picture)}
}

// laserBands are the bands along the axis by the borders of one source, from the shortest waves; the
// part that is seen has no name, since its colours stand there.
func (d *Desk) laserBands() (out []LaserBand) {
	b := d.laserBorders()
	if b == nil {
		return nil
	}
	for _, of := range b.Of {
		at, name := of.Axis, ""
		if band := d.Spectrum.One(of.Band); band != nil {
			name = band.Name
		}
		if at.From == 0 {
			at.From = spectrum.Shortest
		}
		if at.To == 0 {
			at.To = spectrum.Longest
		}
		if middle := at.At(1. / 2); spectrum.Seen.Holds(middle) {
			at, name = spectrum.Seen, ""
		}
		out = append(out, LaserBand{name, at})
	}
	slices.SortFunc(out, func(p, q LaserBand) int { return cmp.Compare(p.Axis.From, q.Axis.From) })
	// What is seen reaches as far as it does; the bands beside it start and end there.
	for i, of := range out {
		if of.Axis != spectrum.Seen {
			continue
		}
		if i > 0 {
			out[i-1].Axis.To = of.Axis.From
		}
		if i+1 < len(out) {
			out[i+1].Axis.From = of.Axis.To
		}
	}
	return out
}

// laserMoment is the one a family's page leads to: that of the year it was first seen to work, else the
// first there is; nil for none.
func (d *Desk) laserMoment(f *lasers.Family) *moments.Moment {
	k := d.laserKind(f)
	if k == nil {
		return nil
	}
	of := d.Moments.Of(k.ID)
	for _, e := range f.Firsts {
		for _, m := range of {
			if fmt.Sprint(m.Year) == e.Year {
				return m
			}
		}
	}
	if len(of) > 0 {
		return of[0]
	}
	return nil
}

// laserWays are the pages a family leads to beside how it works: a moment, somebody who had a part in
// it and the principle behind it (FR-036).
func (d *Desk) laserWays(f *lasers.Family) (ways atlas.Ways) {
	if m := d.laserMoment(f); m != nil {
		ways = ways.To(m.Label, m.Label+", "+m.Date, func() { d.SeeMoment(m.ID) })
		for _, id := range m.People {
			if p := d.People.One(id); p != nil {
				ways = ways.To(p.Name, p.Name, func() { d.SeePerson(id) })
				break
			}
		}
	}
	principle := lasers.Stimulated
	if k := d.laserKind(f); k != nil && len(k.Principles) > 0 {
		principle = k.Principles[0]
	}
	if p := d.Science.One(principle); p != nil {
		ways = ways.To(p.Title, p.Title, func() { d.SeePrinciple(p.ID) })
	}
	return ways
}

// FollowLaser opens the page of one of the links of the family showing; SeeLaserWorks how it works.
func (d *Desk) FollowLaser(i int) { d.laserWays(d.laser())[i].See() }
func (d *Desk) SeeLaserWorks()    { d.SeeMechanism(d.laser().Mechanism) }

// laserPicked are some of a list by their places; laserSentences those of some words in one list.
func laserPicked(of []string, places []int) (out []string) {
	for _, i := range places {
		out = append(out, of[i])
	}
	return out
}

func laserSentences(of []cited.Words) (out []string) {
	for _, w := range of {
		out = append(out, w.Sentences...)
	}
	return out
}
