package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"luminarium/internal/application"
)

// What a tap on these pages asks for.
const (
	SeeFamily       = KindsActs + iota // its place among the families
	SeeKind                            // its place among the kinds
	SeeKindsStory                      // the story of the subject
	SeeLayouts                         // the layouts of pixels
	SeeFamilyPieces                    // the objects of the family
	SeeKindPieces                      // those of the kind
	SeeKindPhoto                       // the object on the photograph
	SeeKindDrawing                     // the mechanism that the drawing is of
	FollowKind                         // the way's place among those of the page
	SeeStage                           // the stage's place
	CompareKind                        // the display showing, else those chosen before
	TapKind                            // the kind in this place of those side by side
	AddKind                            // one more
	ChangeKind                         // which one another takes the place of
	TakeKindOut                        // which one goes
	BackToKinds                        // out of a question
	PickKind                           // the place among those to pick from
)

// sideBySide is the button that puts displays side by side.
var sideBySide = atlas.Button{Label: "Side by side", Act: CompareKind}

// Kinds draws the families that the light sources or the displays open on (FR-020).
func (p *Painter) Kinds(h worded.Head, of application.KindsPage) atlas.Drawn {
	s := p.head(h)
	if len(of.Groups) == 1 {
		tiles := of.Groups[0].Tiles
		at, left := s.g.Tiles(len(tiles), s.g.Kinds.Across, atlas.PageTop)
		p.kindTiles(s, at, tiles, SeeFamily)
		s.kindsAside(left, of)
	} else {
		counts := make([]int, len(of.Groups))
		for i, g := range of.Groups {
			counts[i] = len(g.Tiles)
		}
		at, words := s.g.Groups(counts)
		for i, g := range of.Groups {
			s.Barred(at[i].Bar, g.Name)
			p.kindTiles(s, at[i].Tiles, g.Tiles, SeeFamily)
		}
		if words.Dy() < words.Dx() {
			s.kindsStrip(words, of)
		} else {
			s.kindsAside(words, of)
		}
	}
	own := []atlas.Button{{Label: of.Story, Act: SeeKindsStory}}
	if of.Pixels {
		own = append(own, atlas.Button{Label: "Layouts of pixels", Act: SeeLayouts}, sideBySide)
	}
	s.Pressed(s.g.Along(len(own)), own...)
	return s.Finish(h)
}

// kindsAside is what is said of all of them in the place of a tile.
func (s *sheet) kindsAside(r image.Rectangle, of application.KindsPage) {
	const (
		aside, down, first = 16, 46, 98 // its heading's baseline; that of the words
		headingPx, countPx = 46, 50
		apart, foot        = 14, 14
	)
	x, room, end := r.Min.X+aside, r.Dx()-aside, r.Max.Y
	s.Shrunk(of.Heading, image.Pt(x, r.Min.Y+down), room, canvas.SansBold, canvas.Start, headingPx, atlas.AxisPx)
	if of.Count != "" {
		s.Label(of.Count, image.Pt(x, r.Max.Y-foot), room, countPx, canvas.SansBold, canvas.Start)
		end -= foot + countPx + apart
	}
	s.asides(atlas.Column{X: x, Room: room, TitleY: r.Min.Y + first}, end, of.Says, of.Panel)
}

// asides are short passages one under another, as large as they may be.
func (s *sheet) asides(c atlas.Column, foot int, of ...string) {
	said := make([]atlas.Said, len(of))
	for i, words := range of {
		said[i].Words = words
	}
	s.Flowed(said, atlas.Flow{Beside: c, Foot: foot}, atlas.AsidePx, atlas.AxisPx)
}

// kindsStrip is the same along the foot of the tiles.
func (s *sheet) kindsStrip(r image.Rectangle, of application.KindsPage) {
	const up, countUp, countPx, foot = 48, 22, 50, 6
	end := s.WidthOf(of.Count, countPx, canvas.SansBold)
	s.Say(of.Count, image.Pt(r.Max.X, r.Max.Y-countUp), countPx, canvas.SansBold, theme.Black, canvas.End)
	for i, words := range []string{of.Brief, of.Panel} {
		s.Label(words, image.Pt(r.Min.X, r.Max.Y-up+i*(up-foot)), r.Dx()-end, atlas.AxisPx, canvas.Sans, canvas.Start)
	}
}

// Family draws one family with its kinds.
func (p *Painter) Family(h worded.Head, of application.FamilyPage) atlas.Drawn {
	const (
		px, apart, under   = 40, 24, 28 // how it gives light: its size, from its name to it and what stands under
		many               = 12         // places: more than so many stand closer
		aside, down, first = 16, 42, 92
		headingPx, saidPx  = 48, 36
	)
	s := p.head(h)
	x, w := s.g.Across()
	end := s.Label(of.Label, image.Pt(x, s.g.Kinds.GivesY), w, px, canvas.SansBold, canvas.Start) + apart
	s.Label(of.Gives, image.Pt(end, s.g.Kinds.GivesY), x+w-end, px, canvas.Sans, canvas.Start)
	across := s.g.Kinds.FamilyAcross
	if s.g.Wide() && len(of.Tiles)+2 > many {
		across++
	}
	at, left := s.g.Tiles(len(of.Tiles), across, s.g.Kinds.GivesY+under)
	p.kindTiles(s, at, of.Tiles, SeeKind)
	c := atlas.Column{X: left.Min.X + aside, Room: left.Dx() - aside, TitleY: left.Min.Y + down}
	s.Shrunk(of.Count, image.Pt(c.X, c.TitleY), c.Room, canvas.SansBold, canvas.Start, headingPx, atlas.AxisPx)
	camera := s.Broken(of.Panel, c.Room, atlas.AxisPx, canvas.Sans)
	c.TitleY = left.Min.Y + first
	room := atlas.Flow{Beside: c, Foot: left.Max.Y - len(camera)*down}
	if end := s.tell(of.Said, room, saidPx, atlas.AxisPx); end > 0 {
		c.TitleY = end + down
	}
	s.Para(of.Panel, image.Pt(c.X, c.TitleY), c.Room, len(camera), atlas.AxisPx, down)
	var own []atlas.Button
	if of.Objects {
		own = append(own, atlas.Button{Label: "Objects of this family", Act: SeeFamilyPieces})
	}
	s.Footed(own, false, "")
	return s.Finish(h)
}

// sayable are as many sentences as have room from the first that has, for a sentence is said whole or
// not at all, with the largest size they may have from one to another and where they end in it. Where
// none of them has room the first is cut.
func (s *sheet) sayable(of []string, f atlas.Flow, from, to int) (said []string, px, end int) {
	ends := func(of []string, px int) int {
		return s.FlowEnd([]atlas.Said{{Words: strings.Join(of, " ")}}, f, px)
	}
	all := of
	for len(of) > 0 && ends(of[:1], to) > f.Foot {
		of = of[1:]
	}
	if len(of) == 0 {
		s.Cut = append(s.Cut, all[:min(1, len(all))]...)
		return nil, to, f.Beside.TitleY
	}
	n := 1
	for n < len(of) && ends(of[:n+1], to) <= f.Foot {
		n++
	}
	for px = from; px > to && ends(of[:n], px) > f.Foot; {
		px--
	}
	return of[:n], px, ends(of[:n], px)
}

// say draws sentences in a size.
func (s *sheet) say(of []string, f atlas.Flow, px int) {
	if len(of) > 0 {
		s.Flowed([]atlas.Said{{Words: strings.Join(of, " ")}}, f, px, px)
	}
}

// tell draws as many sentences as have room, as large as they may be from one size to another. It
// answers where they end, 0 for none.
func (s *sheet) tell(of []string, f atlas.Flow, from, to int) int {
	said, px, end := s.sayable(of, f, from, to)
	if len(said) == 0 {
		return 0
	}
	s.say(said, f, px)
	return end
}
