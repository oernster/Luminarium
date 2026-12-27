package fit

import (
	"testing"

	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
)

// FR-045, FR-048: every page of the lists holds its words, by place and by event, with every line
// of time chosen.
func TestTimelineFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Timeline)
		each := func(what string) {
			r.EachPage(what, func(page int) atlas.Drawn { return r.p.Timeline(r.Head(), r.TheTimeline(), page) })
		}
		for _, byEvent := range []bool{false, true} {
			r.LayOut(byEvent)
			each("the timeline")
			for i, l := range r.TheTimeline().Lines {
				r.ChooseLine(i)
				each(l.Name)
				r.ChooseLine(i)
			}
		}
	})
}

// FR-049 to FR-051: the page of every moment holds its words, whose letters the font has; so it
// does where its article cannot be read. A picture beside one is held.
func TestEveryMomentFits(t *testing.T) {
	parted(t, parts, func(r rig, part int) {
		for i, m := range share(r.Moments.All(), part) {
			r.SeeMoment(m.ID)
			of := r.TheMoment()
			for _, told := range of.Told {
				r.Letters(m.ID, told.Words+told.From)
			}
			r.Letters(m.ID, of.Date+of.Place+of.Record+of.Unsettled+m.Label)
			r.Fits(m.ID, r.p.Moment(r.Head(), of, ""))
			if i == 0 {
				r.Fits(m.ID+" with no article", r.p.Moment(r.Head(), of, "The article cannot be read now."))
			}
		}
	})
}

// FR-046, FR-047: every step of every story holds its words.
func TestEveryStoryFits(t *testing.T) {
	over(t, func(r rig) {
		for _, story := range r.Moments.Stories.All() {
			for i, id := range story.Moments {
				r.SeeStory(story.ID, i)
				r.Fits(story.ID+", "+id, r.p.StoryStep(r.Head(), r.TheStory(), ""))
			}
		}
	})
}
