package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/text"

	"luminarium/internal/domain/moments"
)

// timelinePace is the line of time as it was drawn: the last two hundred years have most of it.
var timelinePace = dates.Pace{
	{From: 1000, To: 1600, Step: 100, Share: 14}, {From: 1600, To: 1800, Step: 50, Share: 14}, {From: 1800, To: 2020, Step: 10, Share: 72},
}

// TimelinePage is the moments in their order under their lines of time (FR-045, FR-048), each line
// for a part of the world, else for a sort of event where ByEvent says so. Stories are the names of those there are.
type TimelinePage struct {
	atlas.Times
	ByEvent bool
	Stories []string
}

// TheTimeline is that page.
func (d *Desk) TheTimeline() TimelinePage {
	at := d.page.Timeline.TimesAt
	page := TimelinePage{Times: d.past().Times(at, timelinePace, text.Capital, momentListed), ByEvent: at.ByEvent}
	for _, s := range d.Moments.Stories.All() {
		page.Stories = append(page.Stories, s.Name)
	}
	return page
}

// momentRow is a moment as a list has it, momentListed what that says of it.
func (d *Desk) momentRow(m *moments.Moment) atlas.Happened {
	return d.past().Row(d.page.Timeline.TimesAt, m, momentListed)
}

func momentListed(m *moments.Moment) atlas.Happened {
	return atlas.Happened{Year: m.Year, Date: or(m.Date, NotKnown), Sort: m.Sort, Label: m.Label, Place: or(m.Place, noPlaceKnown)}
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
