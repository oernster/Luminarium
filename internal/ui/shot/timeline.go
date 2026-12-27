package shot

import (
	"slices"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// timelineShots are the pages of the timeline that the approved drawings show.
func timelineShots(add adds, p *paint.Painter, d *application.Desk) {
	const (
		last  = -1 // the page that has the moment last looked at
		story = "electric-lighting"
	)
	d.SeeMoment("takayanagi-shows-a-picture-on-a-tube")
	d.Show(application.Timeline)
	add("timeline", p.Timeline(d.Head(), d.TheTimeline(), last))
	d.LayOut(true)
	add("timeline-events", p.Timeline(d.Head(), d.TheTimeline(), last))
	d.LayOut(false)
	d.SeeStory(story, slices.Index(d.Moments.Stories.One(story).Moments, "edisons-carbon-thread-burns-for-hours"))
	add("story", p.StoryStep(d.Head(), d.TheStory(), ""))
	d.SeeMoment("first-ammonia-maser")
	add("moment", p.Moment(d.Head(), d.TheMoment(), ""))
}
