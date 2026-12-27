package application

import (
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"

	"luminarium/internal/domain/moments"
)

// timelinePace is the line of time as it was drawn: the last two hundred years have most of it.
var timelinePace = dates.Pace{
	{From: 1000, To: 1600, Step: 100, Share: 14}, {From: 1600, To: 1800, Step: 50, Share: 14}, {From: 1800, To: 2020, Step: 10, Share: 72},
}

// lineCalled is the name of a line of time as a heading has it.
func lineCalled(name string) string {
	_, n := utf8.DecodeRuneInString(name)
	return strings.ToUpper(name[:n]) + name[n:]
}

// TimelinePage is the moments in their order under their lines of time (FR-045, FR-048), each line
// for a part of the world, else for a sort of event where ByEvent says so. Second is the line that
// a row stands on beside its first one, below 0 for none. Stories are the names of those there are.
type TimelinePage struct {
	atlas.Times
	Second  []int
	ByEvent bool
	Stories []string
}

// TheTimeline is that page.
func (d *Desk) TheTimeline() TimelinePage {
	at := d.page.Timeline
	var years []int
	for _, m := range d.Moments.All() {
		years = append(years, m.Year)
	}
	page := TimelinePage{Times: atlas.Times{Pace: timelinePace.Holding(years)}, ByEvent: at.ByEvent}
	for _, name := range at.lines() {
		l := atlas.TimeLine{Name: lineCalled(name), On: name == at.chosen()}
		for _, m := range d.onLine(name) {
			l.Years = append(l.Years, m.Year)
		}
		page.Lines = append(page.Lines, l)
	}
	for i, m := range d.momentsChosen() {
		if m.ID == at.Moment {
			page.Chosen = i
		}
		second := -1
		if on := at.linesOf(m); len(on) > 1 {
			second = slices.Index(at.lines(), on[1])
		}
		page.Rows, page.Second = append(page.Rows, d.happenedAt(m)), append(page.Second, second)
	}
	for _, s := range d.Moments.Stories.All() {
		page.Stories = append(page.Stories, s.Name)
	}
	return page
}

// happenedAt is a moment as a list has it.
func (d *Desk) happenedAt(m *moments.Moment) atlas.Happened {
	at := d.page.Timeline
	return atlas.Happened{
		At: d.Moments.Place(m.ID), Line: slices.Index(at.lines(), at.linesOf(m)[0]), Year: m.Year,
		Date: or(m.Date, NotKnown), Sort: m.Sort, Label: m.Label, Place: or(m.Place, noPlaceKnown),
	}
}

// noPlaceKnown stands for where a moment was where no source tells.
const noPlaceKnown = "place " + NotKnown

// Larger is the years that some rows stand at, magnified: one step of the line is so many years and
// each so many years are written.
type Larger struct{ From, To, Step, Named int }

// LargerYears are those round some rows in their order: the finest that can be read. Rows are never
// none.
func LargerYears(rows []atlas.Happened) (l Larger) {
	const most = 12 // years that are written
	for _, l = range []Larger{{Step: 1, Named: 5}, {Step: 2, Named: 10}, {Step: 5, Named: 50}, {Step: 10, Named: 100}} {
		l.From = (rows[0].Year - 1) / l.Step * l.Step
		l.To = (rows[len(rows)-1].Year + l.Step) / l.Step * l.Step
		if l.To-l.From <= most*l.Named {
			break
		}
	}
	return l
}
