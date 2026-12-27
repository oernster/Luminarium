package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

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

// TimelineAt is where the reader is in the past. Region and Sort are the part of the world and
// the sort of event chosen, empty for all; Moment and Story are the IDs of those last looked at,
// Step the moment of the story showing, from 0. ByEvent says that a line of time stands for a
// sort of event, not for a part of the world: what is chosen is one of those lines.
type TimelineAt struct {
	View                        TimelineView
	Region, Sort, Moment, Story string
	Step                        int
	ByEvent                     bool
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
	if at.ByEvent || !slices.Contains(moments.Regions, at.Region) {
		at.Region = ""
	}
	if !at.ByEvent || !slices.Contains(moments.Sorts, at.Sort) {
		at.Sort = ""
	}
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
		all := t.momentsChosen()
		if i := slices.Index(all, t.moment()); i >= 0 {
			at.Moment = all[(i+n+len(all))%len(all)].ID
			return
		}
		at.Moment = t.Moments.Beside(at.Moment, n)
	}
}

func (t timelineTopic) Called() string {
	switch at := t.at(); {
	case at.View == OneStory:
		return fmt.Sprintf("%s, step %d", t.story().Name, at.Step+1)
	case at.View == AllMoments && at.chosen() != "":
		return Timeline.String() + ": " + lineCalled(at.chosen())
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
			Page: Page{Subject: Timeline, Timeline: TimelineAt{View: OneMoment, Moment: m.ID}},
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

// chosen is the line of time chosen; empty for none.
func (at TimelineAt) chosen() string { return or(at.Region, at.Sort) }

// lines are the names that the lines of time have in the data.
func (at TimelineAt) lines() []string {
	if at.ByEvent {
		return moments.Sorts
	}
	return moments.Regions
}

// linesOf are the names of those a moment stands on.
func (at TimelineAt) linesOf(m *moments.Moment) []string {
	if at.ByEvent {
		return []string{m.Sort}
	}
	return m.Parts()
}

// onLine are the moments on one of them.
func (d *Desk) onLine(name string) []*moments.Moment {
	at := d.page.Timeline
	return d.Moments.Where(func(m *moments.Moment) bool { return slices.Contains(at.linesOf(m), name) })
}

// momentsChosen are the moments on the line chosen, in their order; all of them for none.
func (d *Desk) momentsChosen() []*moments.Moment {
	if name := d.page.Timeline.chosen(); name != "" {
		return d.onLine(name)
	}
	return d.Moments.Where(func(*moments.Moment) bool { return true })
}

// SeeMomentAt shows the moment in place i of them all; SeeStoryAt the story from its start.
func (d *Desk) SeeMomentAt(i int) { d.SeeMoment(d.Moments.All()[i].ID) }
func (d *Desk) SeeStoryAt(i int)  { d.SeeStory(d.Moments.Stories.All()[i].ID, 0) }

// ToStep goes to a step of the story showing; SeeStoryMoment to the page of the moment it is at.
func (d *Desk) ToStep(i int)    { d.page.Timeline.Step = i }
func (d *Desk) SeeStoryMoment() { d.SeeMoment(d.storyStep().ID) }

// LayOut lists every moment, with a line of time for each sort of event or for each part of the
// world (FR-045, FR-048).
func (d *Desk) LayOut(byEvent bool) {
	at := &d.page.Timeline
	at.ByEvent, at.Region, at.Sort = byEvent, "", ""
}

// ChooseLine lists the moments of the line of time in place i; all of them again where it was the
// one chosen (FR-048).
func (d *Desk) ChooseLine(i int) {
	at := &d.page.Timeline
	name := at.lines()[i]
	if name == at.chosen() {
		name = ""
	}
	if at.ByEvent {
		at.Sort = name
	} else {
		at.Region = name
	}
}
