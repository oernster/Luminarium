package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	. "luminarium/internal/application"
	"luminarium/internal/domain/moments"
)

// seeAlso is what a page leads to in one line.
func seeAlso(names []string) string { return strings.Join(names, "; ") }

// FR-045, FR-051: every moment is listed in the order of the years, each with its date as its
// source has it, the word for what happened and where that was.
func TestTheMoments(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	same(t, "the list has no article", d.Article(), "")
	page := d.TheTimeline()
	same(t, "how many", len(page.Rows), 110)
	years := 0
	for i, r := range page.Rows {
		same(t, "its place", r.At, i)
		same(t, r.Label+" says when, what and where", r.Date != "" && slices.Contains(moments.Sorts, r.Sort) && r.Place != "", true)
		if i > 0 && r.Year < page.Rows[i-1].Year {
			t.Errorf("%s stands after %s", r.Label, page.Rows[i-1].Label)
		}
	}
	var lines []string
	for _, l := range page.Lines {
		lines, years = append(lines, l.Name), years+len(l.Years)
	}
	same(t, "the lines", strings.Join(lines, ", "), "Europe, Asia, Africa, North America")
	same(t, "one moment stands on two of them", years, 111)
	first, last := page.Pace[0].From, page.Pace[len(page.Pace)-1].To
	same(t, "all of them have room", first <= page.Rows[0].Year && last >= page.Rows[109].Year, true)
	same(t, "the stories", seeAlso(page.Stories), "The light nobody sees; The maser before the laser; The electric lamp; The displays")
}

// FR-048: a line chosen lists its moments alone, the same line again all of them; by event each
// sort has a line.
func TestChoosingALine(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	d.ChooseLine(1)
	page := d.TheTimeline()
	same(t, "Asia", len(page.Rows), 9)
	same(t, "it is on", page.Lines[1].On && !page.Lines[0].On, true)
	same(t, "its bookmark", called(d), "Timeline: Asia")
	d.SeeMomentAt(page.Rows[8].At)
	d.Move(1)
	same(t, "round those chosen", d.Head().Title, page.Rows[0].Label)
	d.First()
	same(t, "it opens at the one last looked at", d.TheTimeline().Chosen, 0)
	d.SeeMoment("first-laser-fires")
	d.Move(-1)
	same(t, "round all of them from another", d.Moments.Place(d.Page().Timeline.Moment), d.Moments.Place("first-laser-fires")-1)
	d.First()
	d.ChooseLine(1)
	same(t, "all again", len(d.TheTimeline().Rows), 110)

	d.LayOut(true)
	page = d.TheTimeline()
	same(t, "a line for each sort", len(page.Lines), len(moments.Sorts))
	same(t, "by event", page.ByEvent, true)
	d.ChooseLine(0)
	for _, r := range d.TheTimeline().Rows {
		same(t, r.Label, r.Sort, moments.Sorts[0])
	}
	d.LayOut(false)
	same(t, "nothing chosen is left", d.Page().Timeline.Sort, "")
	second := 0
	for _, r := range d.TheTimeline().Rows {
		for _, on := range r.Others {
			second++
			same(t, r.Label+" stands on another line too", on != r.Line, true)
		}
	}
	same(t, "how many do", second, 1)
}

// FR-007, FR-048: a kept page of one way of laying out has no choice of the other.
func TestATimelineKept(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ kept, want TimelineAt }{
		{TimelineAt{TimesAt: atlas.TimesAt{Region: "Asia", Sort: "sale"}}, TimelineAt{TimesAt: atlas.TimesAt{Region: "Asia"}}},
		{TimelineAt{TimesAt: atlas.TimesAt{Region: "Asia", Sort: "sale", ByEvent: true}}, TimelineAt{TimesAt: atlas.TimesAt{Sort: "sale", ByEvent: true}}},
		{TimelineAt{TimesAt: atlas.TimesAt{Region: "Atlantis"}}, TimelineAt{}},
		{TimelineAt{View: OneStory, Story: "displays", Step: 99}, TimelineAt{View: OneStory, Story: "displays"}},
	} {
		d := opened(Page{Subject: Timeline, Timeline: c.kept})
		d.Return(0)
		same(t, "what is left", d.Page().Timeline, c.want)
	}
}

// FR-046: each story goes through its moments in their order and round again.
func TestTheStories(t *testing.T) {
	t.Parallel()
	d := opened()
	for i, s := range d.Moments.Stories.All() {
		d.SeeStoryAt(i)
		for n, id := range s.Moments {
			page := d.TheStory()
			same(t, "its step", page.Step, n)
			same(t, "its title", d.Head().Title, s.Name)
			same(t, "what is told", page.Now.Label == d.Moments.One(id).Label && len(page.Now.Told) > 0, true)
			same(t, "its article", d.Article(), d.Moments.One(id).Article)
			same(t, id+": names", strings.Contains(d.Head().Credit, "Portraits: on their pages."), len(page.Names) > 0)
			for j, name := range page.Names {
				same(t, "each portrait has its key", name.Photograph(), "portrait-"+name.ID)
				same(t, "each says something", name.Name != "" && name.When != "" && name.What != "", true)
				d.SeeStoryName(j)
				same(t, name.Name+" has a page", d.Page().Subject != Timeline || d.Page().Timeline.View == OneMoment, true)
				d.SeeStory(s.ID, n)
			}
			d.Move(1)
		}
		same(t, "round again", d.Page().Timeline.Step, 0)
	}
	order := func(story, first, then string) {
		t.Helper()
		of := d.Moments.Stories.One(story).Moments
		same(t, first+" before "+then, slices.Index(of, first) >= 0 && slices.Index(of, first) < slices.Index(of, then), true)
	}
	order("the-spectrum", "herschel-finds-heat-beyond-the-red", "ritter-finds-rays-beyond-the-violet")
	order("maser-and-laser", "first-ammonia-maser", "first-laser-fires")
	d.SeeStory("displays", 0)
	d.ToStep(3)
	same(t, "a step of the list", called(d), "The displays, step 4")
	d.SeeStoryMoment()
	same(t, "its moment", d.Head().Title, d.Moments.One("twisted-nematic-patent-filed").Label)
}

// FR-047: the story of the electric lamp has its four names at every step and calls nobody the
// only inventor; it tells of the company of two of them.
func TestTheElectricLampHasFourNames(t *testing.T) {
	t.Parallel()
	d := opened()
	steps := d.Moments.Stories.One("electric-lighting").Moments
	var all []string
	for i := range steps {
		d.SeeStory("electric-lighting", i)
		page := d.TheStory()
		var names []string
		for _, n := range page.Names {
			names = append(names, n.Name+", "+n.When)
		}
		same(t, "the names", page.NamesOver+": "+seeAlso(names), "Four names in this story: Warren De la Rue, 1840; Frederick de Moleyns, 1841; Joseph Swan, 18 December 1878; Thomas Edison, 22 October 1879")
		all = append(all, page.Now.Label, page.Now.Unsettled)
		for _, w := range page.Now.Told {
			all = append(all, w.Words)
		}
	}
	same(t, "nobody is the only one", strings.Contains(strings.ToLower(strings.Join(all, " ")), "only inventor"), false)
	same(t, "the last step", steps[len(steps)-1], "edison-and-swan-join-as-ediswan")
	d.SeeStoryName(1)
	same(t, "one with no page of a life", d.Page().Timeline.Moment, "first-patent-for-a-filament-lamp-to-de-moleyns")
}

// FR-049: a moment leads to whoever it is about, to its kind, how that works, what they made and
// its story; it shows a picture only of what is held.
func TestAMomentsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	shown := 0
	for _, m := range d.Moments.All() {
		d.SeeMoment(m.ID)
		page := d.TheMoment()
		same(t, "its title", d.Head().Title, m.Label)
		same(t, "its article", page.Article && d.Article() == m.Article, true)
		same(t, m.ID+" says something", len(page.Told) > 0 && page.Told[0].Words != "" && page.Place != "", true)
		same(t, m.ID+" has a word on what happened", slices.Contains(moments.Sorts, page.Sort), true)
		if page.Shown != nil {
			shown++
			same(t, m.ID+": the picture says of what", page.Shown.Name != "" && page.Shown.Key != "", true)
		}
		same(t, m.ID+" has a record", page.Record != "", m.Record != nil)
		same(t, "the other moments", len(page.Years), 109)
		for i := range page.Also {
			d.SeeMoment(m.ID)
			d.FollowMoment(i)
			same(t, page.Also[i]+" leads on", d.Page().Subject != Timeline || d.Page().Timeline.View == OneStory, true)
		}
	}
	same(t, "some have none", shown > 0 && shown < 110, true)
	d.SeeMoment("herschel-finds-heat-beyond-the-red")
	same(t, "infrared leads to", strings.HasPrefix(seeAlso(d.TheMoment().Also), "William Herschel"), true)
	d.SeeMoment("first-ammonia-maser")
	page := d.TheMoment()
	same(t, "the maser leads to", seeAlso(page.Also), "Charles H. Townes; Ammonia maser; How it works; The maser before the laser")
	first, last := page.About(5)
	same(t, "a few years about it", first == 1952 && last == 1956, true)
	first, last = page.About(17)
	same(t, "more of them", first == 1950 && last == 1966, true)
	same(t, "a notebook", d.Head().Notes, "Notes")
	d.SeeMoment("edisons-carbon-thread-burns-for-hours")
	same(t, "his lamps", strings.Count(seeAlso(d.TheMoment().Also), "Object: "), 3)
}

// FR-050: where two sources differ on a date the page gives both, each with its words and whose
// they are.
func TestTwoDates(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeMoment("first-ammonia-maser")
	page := d.TheMoment()
	same(t, "the date", page.Date, "1953 or 1954")
	same(t, "said over them", page.Over, "The sources differ on the year")
	same(t, "both", len(page.Told), 2)
	same(t, "the first", page.Told[0].Date+", "+page.Told[0].From, "1953, Wikipedia, article Maser")
	same(t, "the other", page.Told[1].Date+", "+page.Told[1].From, "1954, Wikipedia, article James P. Gordon")
	same(t, "its own years", slices.Equal(page.Mine, []int{1953, 1954}), true)
	for id, want := range map[string]string{
		"edisons-carbon-thread-burns-for-hours": "Two sources give two figures", "edison-and-swan-join-as-ediswan": "Two sources give two dates", "first-laser-fires": "", "electric-arc-shown": "The sources differ on the year",
	} {
		d.SeeMoment(id)
		same(t, id, d.TheMoment().Over, want)
	}
	differ := 0
	for _, m := range d.Moments.All() {
		d.SeeMoment(m.ID)
		page := d.TheMoment()
		same(t, m.ID, page.Over != "", len(m.Others) > 0)
		if len(m.Others) == 0 {
			continue
		}
		differ++
		same(t, m.ID+": more than one", len(page.Told) > 1 || page.Over == "Another date is told beside it", true)
		for _, w := range page.Told {
			same(t, m.ID+": each has its date and its source", w.Date != "" && w.From != "", true)
		}
	}
	same(t, "how many differ", differ, 13)
}

// FR-045: the years of a page are magnified by steps that can be read.
func TestTheYearsMagnified(t *testing.T) {
	t.Parallel()
	rows := func(from, to int) []atlas.Happened { return []atlas.Happened{{Year: from}, {Year: to}} }
	same(t, "a few years", LargerYears(rows(1926, 1932)), Larger{From: 1925, To: 1933, Step: 1, Named: 5})
	same(t, "a century", LargerYears(rows(1801, 1899)).Step, 2)
	same(t, "all of them", LargerYears(rows(1021, 2014)).Step, 10)
}

// FR-004, FR-014: the stories and the moments are found; About these figures names their sources.
func TestAboutTheMoments(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	var said []string
	for _, p := range d.Figures().Body {
		said = append(said, p.Text)
	}
	all := strings.Join(said, "\n")
	for _, m := range d.Moments.All() {
		for _, w := range m.Words {
			same(t, m.ID+": "+w.From.Name, strings.Contains(all, strings.TrimPrefix(w.From.Name, cited.FromWiki)), true)
		}
	}
	same(t, "a story is found", len(d.Find("maser before").Rows), 1)
	d.Look(d.Find("ammonia maser").Rows[0].At)
	same(t, "something of its name", strings.Contains(strings.ToLower(d.Head().Title), "ammonia maser"), true)
}

// FR-048: when the lines change, the list stays at the moment it was at.
func TestTheListStaysWhereItWas(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	last := len(d.Moments.All()) - 1
	d.StayAt(last)
	d.LayOut(true)
	page := d.TheTimeline()
	same(t, "the last moment is still the one listed", page.Rows[page.Chosen].At, last)
}
