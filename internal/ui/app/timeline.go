package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// timelinePainter draws the pages of the timeline.
type timelinePainter interface {
	Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn
	Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn
	StoryStep(h worded.Head, of application.StoryPage, says string) atlas.Drawn
}

func (a *pages) timeline(p Painter, says string) atlas.Drawn {
	switch h := a.desk.Head(); a.desk.Page().Timeline.View {
	case application.OneMoment:
		return p.Moment(h, a.desk.TheMoment(), says)
	case application.OneStory:
		return p.StoryStep(h, a.desk.TheStory(), says)
	default:
		return p.Timeline(h, a.desk.TheTimeline(), a.view.page)
	}
}

// timelineTap answers a tap on one of them; a list of others opens at its start.
func (a *pages) timelineTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Turn(0)
	switch s.Act {
	case paint.LayOut:
		a.desk.LayOut(s.At == paint.ByEvent)
	case paint.ChooseLine:
		a.desk.ChooseLine(s.At)
	case paint.OpenMoment:
		a.desk.SeeMomentAt(s.At)
	case paint.FollowMoment:
		a.desk.FollowMoment(s.At)
	case paint.OpenStory:
		a.desk.SeeStoryAt(s.At)
	case paint.ToStep:
		a.desk.ToStep(s.At)
	case paint.OpenStoryName:
		a.desk.SeeStoryName(s.At)
	case paint.OpenThisMoment:
		a.desk.SeeStoryMoment()
	}
}
