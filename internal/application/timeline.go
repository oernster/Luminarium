package application

import (
	"fmt"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"

	"luminarium/internal/domain/moments"
)

// TimelineView is a page of this subject. What is kept has its number, so a new one goes at the end.
type TimelineView int

const (
	AllMoments TimelineView = iota
	OneMoment
	OneStory
	timelineViews
)

// TimelineAt is where the reader is in the past: Moment and Story are the IDs of those last looked at,
// Step the moment of the story showing, from 0.
type TimelineAt struct {
	View TimelineView
	atlas.TimesAt
	Story string
	Step  int
}

// timelineTopic is the desk as this subject uses it.
type timelineTopic struct{ ofSubject }

func (t timelineTopic) at() *TimelineAt { return &t.page.Timeline }

func (t timelineTopic) Heading() string {
	switch t.at().View {
	case OneMoment:
		return t.moment().Label
	case OneStory:
		return t.story().Name
	}
	return Timeline.String()
}

func (t timelineTopic) Basis() string { return sourced }

func (t timelineTopic) Credits() string {
	switch t.at().View {
	case OneMoment:
		return t.momentCredit(t.moment())
	case OneStory:
		return t.storyCredit()
	}
	return "Dates and words: " + credits.Wikipedia + ". Each moment's page names its own source."
}

func (t timelineTopic) Reading() string {
	switch t.at().View {
	case OneMoment:
		return t.moment().Article
	case OneStory:
		return t.storyStep().Article
	}
	return ""
}

func (t timelineTopic) Mend(p *Page) {
	at, story := &p.Timeline, t.Moments.Stories.One(p.Timeline.Story)
	if at.View < 0 || at.View >= timelineViews || at.View == OneMoment && t.Moments.One(at.Moment) == nil || at.View == OneStory && story == nil {
		at.View = AllMoments
	}
	if story == nil || at.Step < 0 || at.Step >= len(story.Moments) {
		at.Step = 0
	}
	t.past().Mend(&at.TimesAt)
}

func (t timelineTopic) Enter() { t.at().View = AllMoments }
func (t timelineTopic) Lead()  { t.at().View = AllMoments }

// Step goes round the steps of a story. From a moment it goes round those chosen; round all of
// them from one that is not among those.
func (t timelineTopic) Step(n int) {
	switch at := t.at(); at.View {
	case OneStory:
		steps := len(t.story().Moments)
		at.Step = (at.Step + n + steps) % steps
	case OneMoment:
		t.past().Step(&at.TimesAt, n)
	}
}

func (t timelineTopic) Called() string {
	switch at := t.at(); {
	case at.View == OneStory:
		return fmt.Sprintf("%s, step %d", t.story().Name, at.Step+1)
	case at.View == AllMoments && at.Chosen() != "":
		return Timeline.String() + ": " + text.Capital(at.Chosen())
	}
	return t.Heading()
}

// Matter is the moment; the list and the stories are about no one of them (FR-016).
func (t timelineTopic) Matter() (atlas.Thing, bool) {
	if t.at().View != OneMoment {
		return atlas.Thing{}, false
	}
	m := t.moment()
	return atlas.Thing{Key: "moment/" + m.ID, Name: m.Label, Sort: "Moment"}, true
}

// Entries are the stories, then the moments (FR-014).
func (t timelineTopic) Entries() (all []atlas.Findable[Page]) {
	for _, s := range t.Moments.Stories.All() {
		all = append(all, atlas.Findable[Page]{
			Name: s.Name, Under: Timeline.String() + ": a story in " + atlas.HowMany(len(s.Moments), "step"),
			Page: Page{Subject: Timeline, Timeline: TimelineAt{View: OneStory, Story: s.ID}},
		})
	}
	for _, m := range t.Moments.All() {
		all = append(all, atlas.Findable[Page]{
			Name: m.Label, Under: Timeline.String() + ": " + or(m.Date, NotKnown) + ", " + m.Sort,
			Page: Page{Subject: Timeline, Timeline: TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: m.ID}}},
		})
	}
	return all
}

func (t timelineTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	records := 0
	for _, m := range t.Moments.All() {
		of = append(of, m.Words...)
		for _, o := range m.Others {
			of = append(of, o.Words)
		}
		if m.Record != nil {
			records++
		}
	}
	return Timeline.String(), append([]string{
		"Each date stands as its source writes it. On the line a moment stands at one year. The line changes its pace where a year is written on it; the pace is written over each part.",
		"A yellow dot marks a moment that is listed on the page. Dots with no room beside one another are drawn as one: by event it has the number of moments it stands for; by place the strip under the lines shows each of them larger.",
		"Each moment has the word for what its source says happened: an experiment, a demonstration, a patent filed or granted, a sale and so on. None is written for another. The first of a sort told here need not be the first there was.",
		"Where two sources give a moment two dates its page shows both. The list has the date of the source its words come from.",
		fmt.Sprintf("Of the paper or the patent that %d moments are about, only its number, its title and its dates are taken.", records),
		"The stories are moments chosen for this app and put in the order they happened. They leave out much that happened between.",
		collectedOn,
	}, credits.Sources(of)...)
}

// moment is the one last looked at; story the story and storyStep the moment of it showing.
func (d *Desk) moment() *moments.Moment { return d.Moments.One(d.page.Timeline.Moment) }

func (d *Desk) story() *moments.Story { return d.Moments.Stories.One(d.page.Timeline.Story) }

func (d *Desk) storyStep() *moments.Moment {
	return d.Moments.One(d.story().Moments[d.page.Timeline.Step])
}

// past is every moment with the lines of time it may stand on: that of each part of the world it is of.
func (d *Desk) past() atlas.Past[moments.Moment] {
	return atlas.Past[moments.Moment]{
		Of: d.Moments.List, Regions: moments.Regions, Sorts: moments.Sorts,
		On: func(m *moments.Moment) ([]string, string) { return m.Parts(), m.Sort },
	}
}

// SeeMomentAt shows the moment in place i of them all; SeeStoryAt the story from its start.
func (d *Desk) SeeMomentAt(i int) { d.SeeMoment(d.Moments.All()[i].ID) }
func (d *Desk) SeeStoryAt(i int)  { d.SeeStory(d.Moments.Stories.All()[i].ID, 0) }

// ToStep goes to a step of the story showing; SeeStoryMoment to the page of the moment it is at.
func (d *Desk) ToStep(i int)    { d.page.Timeline.Step = i }
func (d *Desk) SeeStoryMoment() { d.SeeMoment(d.storyStep().ID) }

// StayAt keeps the list at the moment in place i of them all when its lines change.
func (d *Desk) StayAt(i int) { d.past().StayAt(&d.page.Timeline.TimesAt, i) }

// LayOut lists every moment, with a line of time for each sort of event or for each part of the
// world (FR-045, FR-048).
func (d *Desk) LayOut(byEvent bool) { d.page.Timeline.LayOut(byEvent) }

// ChooseLine lists the moments of the line of time in place i; all of them again where it was the
// one chosen (FR-048).
func (d *Desk) ChooseLine(i int) { d.past().Choose(&d.page.Timeline.TimesAt, i) }
