package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

func (p drawn) Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn {
	return p.Said(p.Painter.Timeline(h, of, page), "timeline: page %d of %d under %d", page, len(of.Rows), len(of.Lines))
}

func (p drawn) Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Moment(h, of, says), "moment: %s", of.ID)
}

func (p drawn) StoryStep(h worded.Head, of application.StoryPage, says string) atlas.Drawn {
	return p.Said(p.Painter.StoryStep(h, of, says), "story: %s %d", of.Name, of.Step+1)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestTimelineOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Timeline)
	r.Sees("timeline: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("timeline: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-048: a line lists its own moments; the lines stand for places or for events.
func TestTheLinesOfTime(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Timeline)
	r.Sees("timeline: page 0 of 110 under 4")
	r.Does(atlas.Turn, 1)
	r.Sees("timeline: page 1")
	r.Does(paint.ChooseLine, 1)
	r.Sees("timeline: page -1 of 9 under 4")
	r.Does(paint.LayOut, paint.ByEvent)
	r.Sees("timeline: page -1 of 110 under 12")
	r.Does(paint.LayOut, paint.ByPlace)
	r.Sees("timeline: page -1 of 110 under 4")
	one, _ := r.Places.Page.First(paint.OpenMoment)
	r.Does(paint.OpenMoment, one)
	r.Sees("moment: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("timeline: page -1")
}

// FR-046, FR-047, FR-049: a story goes step by step, by the arrows and by its list; a step leads to
// its moment, a name to its page; a moment leads on.
func TestAStoryLeadsOn(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Timeline)
	r.Sees("timeline: ")
	const lamp = 2
	r.Does(paint.OpenStory, lamp)
	r.Sees("story: The electric lamp 1")
	r.Does(atlas.Move, 1)
	r.Sees("story: The electric lamp 2")
	r.Does(paint.ToStep, 5)
	r.Sees("story: The electric lamp 6")
	r.Does(paint.OpenThisMoment, 0)
	r.Sees("moment: edisons-carbon-thread-burns-for-hours")
	r.Does(paint.FollowMoment, 0)
	r.Sees("person: edison")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.inFind("nobody", func(p application.Page) bool { return p.Timeline.View == application.OneStory })
	r.Sees("story: The light nobody sees 1")
	r.Does(paint.OpenStoryName, 0)
	r.Sees("person: william-herschel")
}

// FR-048: the list stays at the dates it was turned to when its lines change.
func TestTheDatesStayWhenTheLinesChange(t *testing.T) {
	t.Parallel()
	const europe = 0
	r := opened(t, application.Timeline)
	r.DatesStay(paint.OpenMoment,
		atlaskit.Retimed{Act: paint.LayOut, At: paint.ByEvent, All: true, Say: "110 under 12"}, atlaskit.Retimed{Act: paint.LayOut, At: paint.ByPlace, All: true, Say: "110 under 4"},
		atlaskit.Retimed{Act: paint.ChooseLine, At: europe, Say: "timeline: "}, atlaskit.Retimed{Act: paint.ChooseLine, At: europe, All: true, Say: "110 under 4"},
	)
}
