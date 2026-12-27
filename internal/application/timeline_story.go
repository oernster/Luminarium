package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"

	"luminarium/internal/domain/moments"
	"luminarium/internal/domain/people"
)

// StoryName is somebody a story tells of: what they did and when. ID is that of the person, empty
// for one with no page here; Held says that there is a portrait and Under what is said of it.
type StoryName struct {
	ID, Name   string
	Held       bool
	Under      string
	When, What string
	moment     string
}

// Photograph is the key the portrait is kept by.
func (n StoryName) Photograph() string { return (&people.Person{ID: n.ID}).Photograph() }

// StoryPage is a story at one of its moments (FR-046): Steps are all of them, Step the place of the
// one showing, Now what is told of it. Names stand under NamesOver, none where a step has nobody.
type StoryPage struct {
	Name      string
	Steps     []atlas.Happened
	Step      int
	Now       MomentTold
	NamesOver string
	Names     []StoryName
	Article   bool
}

// theLampsStory is the one that never names one inventor alone: its four names stand by each of its
// steps, each with the first moment that shows what that one did (FR-047).
const theLampsStory = "electric-lighting"

var fourOfTheLamp = []struct{ person, name, moment string }{
	{"de-la-rue", "", "de-la-rues-platinum-coil-in-a-vacuum"},
	{"", "Frederick de Moleyns", "first-patent-for-a-filament-lamp-to-de-moleyns"},
	{"swan", "", "swan-shows-a-carbon-lamp-in-newcastle"},
	{"edison", "", "edisons-carbon-thread-burns-for-hours"},
}

// TheStory is that page.
func (d *Desk) TheStory() StoryPage {
	s, m := d.story(), d.storyStep()
	page := StoryPage{Name: s.Name, Step: d.page.Timeline.Step, Now: momentTold(m), Article: m.Article != ""}
	for _, id := range s.Moments {
		page.Steps = append(page.Steps, d.happenedAt(d.Moments.One(id)))
	}
	if page.Now.Over == twoFigures { // its words give their dates
		for i := range page.Now.Told {
			page.Now.Told[i].Date = ""
		}
	}
	page.NamesOver, page.Names = d.storyNames(s, m)
	return page
}

func (d *Desk) storyNames(s *moments.Story, now *moments.Moment) (over string, of []StoryName) {
	if s.ID != theLampsStory {
		for _, id := range now.People {
			n := d.storyName(id)
			n.When, n.What = or(d.People.One(id).Life, NotKnown), d.People.One(id).Role
			of = append(of, n)
		}
		return "In this step", of
	}
	for _, one := range fourOfTheLamp {
		n, m := StoryName{Name: one.name}, d.Moments.One(one.moment)
		if one.person != "" {
			n = d.storyName(one.person)
		}
		n.When, n.What, n.moment = m.Date, m.Sort, m.ID
		of = append(of, n)
	}
	return "Four names in this story", of
}

func (d *Desk) storyName(id string) StoryName {
	p := d.People.One(id)
	return StoryName{ID: id, Name: p.Name, Held: p.Portrait != nil, Under: portraitNote(p)}
}

// SeeStoryName opens the page of the one in place i of the names; the moment of one with no page.
func (d *Desk) SeeStoryName(i int) {
	_, of := d.storyNames(d.story(), d.storyStep())
	if n := of[i]; n.ID != "" {
		d.SeePerson(n.ID)
	} else {
		d.SeeMoment(n.moment)
	}
}

func (d *Desk) storyCredit() string {
	said := "Words: " + credits.Line(d.storyStep().Words) + "."
	if _, of := d.storyNames(d.story(), d.storyStep()); len(of) > 0 {
		said += " Portraits: on their pages."
	}
	return said
}
