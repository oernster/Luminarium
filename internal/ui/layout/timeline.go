package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"luminarium/internal/domain/moments"
)

// Timeline is where the parts of the pages of this subject sit: its lines of time under each of the
// two choices, then one moment and one step of a story.
type Timeline struct {
	ByPlace, ByEvent atlas.Times
	Larger           Larger
	Stories          Stories
	Moment           Moment
	Story            Story
}

// Larger is where the years of the moments listed are magnified, under the lines of time: what is
// said of them, then where they run.
type Larger struct {
	Title, Step atlas.Column
	Line        image.Rectangle // its foot is the line
}

// Stories are the ways to the stories, under their heading: a bar, else words beside them.
type Stories struct {
	Bar   image.Rectangle // empty where Title is used
	Title atlas.Column
	Ways  []image.Rectangle
}

// Moment is where the parts of the page of one moment sit. Its picture stands in Photo, whose foot
// may have to be higher; Years are the ones round it, under the picture or over the foot.
type Moment struct {
	X, Room int
	Photo   image.Rectangle
	Beside  atlas.Column // of its date, its sort and its place; what is told starts under them
	Under   bool         // what is told goes on under the picture
	About   int          // how many years round it have room
	Close   bool         // they have no room for more words
	Leads   atlas.Leads
}

// The baselines of a moment's own lines from the top of the page and where its words start.
const (
	DateY  = 214
	SortY  = 210
	PlaceY = 274
	ToldY  = 302
)

// Story is where a step of a story sits: the list of its steps, what is told of the one showing and
// the names beside it. Steps and Told have the whole height; in portrait they share it, the list
// at the foot with each step between StepLeast and StepMost high.
type Story struct {
	Steps, Told         image.Rectangle
	StepMost, StepLeast int
	InRows              bool // the date and the sort of a step stand beside its name
	Names               int  // how high one row of names is
	Across              int
	Portrait            int // how wide one is
}

// NumbersWide is left free for the number of a moment beside its cell in the list.
const NumbersWide = 56

func (g *Geometry) timeline() {
	const (
		placeHigh, tallHigh  = 78, 88
		wideDown, tallDown   = 4, 9
		eventWide, eventTall = 2, 8
		wideFirst, tallFirst = 270, 364
		toLarger             = 146 // how high the magnified years are
	)
	x, w := g.Across()
	high, down, event, first := placeHigh, wideDown, eventWide, wideFirst
	if !g.Wide() {
		high, down, event, first = tallHigh, tallDown, eventTall, tallFirst
	}
	t := &g.Timeline
	t.ByEvent = g.Times(len(moments.Sorts), atlas.Finger, event, first)
	t.ByPlace = g.Times(len(moments.Regions), high, down, first)
	y := t.ByPlace.Rows[len(moments.Regions)-1].Max.Y
	line := t.ByPlace.Line.Box
	t.Larger = Larger{
		Title: atlas.Column{X: x, Room: line.Min.X - x, TitleY: y + 44}, Step: atlas.Column{X: x, Room: line.Min.X - x, TitleY: y + 88},
		Line: image.Rect(line.Min.X, y+10, line.Max.X, y+88),
	}
	y = t.stories(g, y+toLarger)
	t.ByPlace.Cells, t.ByPlace.Two, t.ByPlace.Plain = nil, true, true
	across := 2
	if !g.Wide() {
		across = 1
	}
	const apart, over = 40, 4
	for _, column := range atlas.Grid(image.Rect(x, y, x+w, g.End()+over), across, 1, apart) {
		column.Min.X += NumbersWide
		t.ByPlace.Cells = append(t.ByPlace.Cells, atlas.Grid(column, 1, down, 0)...)
	}
	t.Moment.place(g)
	t.Story.place(g)
}

// stories places the ways to them from y on; it answers where the list may start.
func (t *Timeline) stories(g *Geometry, y int) int {
	const n, apart = 4, 16
	x, w := g.Across()
	if g.Wide() {
		const words, titleDown, to = 360, 52, 6
		t.Stories = Stories{Title: atlas.Column{X: x, Room: words, TitleY: y + titleDown}, Ways: atlas.Grid(rect(x+words, y, w-words, atlas.LeadTall), n, 1, apart)}
		return y + atlas.LeadTall + to
	}
	const under, between, to = 12, 12, 8
	ways := rect(x, y+atlas.HeadBar+under, w, atlas.LeadTall+between+atlas.LeadTall)
	t.Stories = Stories{Bar: rect(x, y, w, atlas.HeadBar), Ways: atlas.Grid(ways, n/2, n/2, apart)}
	for i := range t.Stories.Ways { // closer one over another than side by side
		top := ways.Min.Y + i/2*(atlas.LeadTall+between)
		t.Stories.Ways[i].Min.Y, t.Stories.Ways[i].Max.Y = top, top+atlas.LeadTall
	}
	return ways.Max.Y + to
}

func (m *Moment) place(g *Geometry) {
	const (
		aside              = 40
		wide, wideTall     = 430, 640
		narrow, narrowTall = 470, 700
		few, many          = 5, 17
	)
	x, w := g.Across()
	*m = Moment{X: x, Room: w, Photo: rect(x, atlas.PageTop, wide, wideTall), About: few, Close: true, Leads: g.Leads(x, w)}
	if !g.Wide() {
		m.Photo, m.Under, m.About, m.Close = rect(x, atlas.PageTop, narrow, narrowTall), true, many, false
	}
	from := m.Photo.Max.X + aside
	m.Beside = atlas.Column{X: from, Room: x + w - from, TitleY: ToldY}
}

func (s *Story) place(g *Geometry) {
	const (
		list, toldX               = 1010, 1090
		most, least, wideMost     = 78, 60, 116
		wideAcross, tallAcross    = 2, 4
		wideNames, tallNames      = 178, 200
		widePortrait, tallPortait = 150, 116
	)
	x, w := g.Across()
	all := g.Page(atlas.PageTop)
	*s = Story{Steps: all, Told: all, StepMost: most, StepLeast: least, InRows: true, Names: tallNames, Across: tallAcross, Portrait: tallPortait}
	if g.Wide() {
		*s = Story{Steps: rect(x, all.Min.Y, list, all.Dy()), Told: image.Rect(toldX, all.Min.Y, x+w, all.Max.Y), StepMost: wideMost, Names: wideNames, Across: wideAcross, Portrait: widePortrait}
	}
}
