package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
)

// What a tap on an object's page or on the objects side by side asks for.
const (
	CompareIt     = ObjectActs + iota // the object showing
	ObjectLeadsOn                     // the place among the pages it leads to
	TapBeside                         // the one in this place
	AddBeside                         // one more
	ChangeBeside                      // which one another takes the place of
	TakeOneOut                        // which one goes
	BackToBeside                      // out of a question
	PickIt                            // the place among those to pick from
)

// objectSet is how one object's page is set so that all of it has room.
type objectSet struct {
	layout.ObjectAt
	as   atlas.Set
	px   int // of the words, at most
	told atlas.Flow
}

// Object draws one object (FR-041).
func (p *Painter) Object(h worded.Head, of application.ObjectPage) atlas.Drawn {
	s, at := p.head(h), p.g.Object
	down := s.objectName(of)
	set := s.objectSet(of, s.Over(of.Also, at.Leads), down)
	s.Card(set.Box)
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.ID, Held: of.Held, Box: set.Photo, Otherwise: s.objectWithout})
	s.Record(of.Rows, set.Record, at.Names, set.as)
	s.Told(of.Words, 1, set.told, set.px, layout.LeastPx)
	s.LeadOn(of.Also, at.Leads, ObjectLeadsOn)
	s.Footed([]atlas.Button{{Label: "Compare", Act: CompareIt}}, false, "")
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

func (s *sheet) objectWithout(r image.Rectangle) {
	s.Without("No photograph of it is held.", "none", r)
}

// objectName writes the object's own name with the word for what is no original beside its last
// line or under it (FR-042). It answers how much further down than one line they reach.
func (s *sheet) objectName(of application.ObjectPage) (down int) {
	const (
		least, two, most     = 40, 38, 2
		tagPx, beside, under = 34, 30, 12 // under is more than the step of the name's lines
	)
	at := s.g.Object
	c := at.Name
	lines, px := s.InLines(of.Name, c.Room, at.Large, least, 1)
	if len(lines) > 1 {
		lines, px = s.InLines(of.Name, c.Room, least, two, most)
	}
	step, end := px+px/5, 0
	for i, l := range lines {
		if i > 0 {
			down += step
		}
		end = s.Label(l, image.Pt(c.X, c.TitleY+down), c.Room, px, canvas.SansBold, canvas.Start)
	}
	if of.Notice == "" {
		return down
	}
	from := image.Pt(end+beside, c.TitleY+down)
	if from.X+s.WidthOf(of.Notice, tagPx, canvas.SansBold)+beside > c.X+c.Room {
		down += step + under - px/5
		from = image.Pt(c.X, c.TitleY+down)
	}
	s.Tag(of.Notice, from, tagPx)
	return down
}

// objectSet is the largest photograph with the largest letters that leave room for the whole
// record and the first of the words. down is how much further the name reaches than one line.
func (s *sheet) objectSet(of application.ObjectPage, foot, down int) (set objectSet) {
	const wordsDown, ruleUp = 34, 30 // from where a row more would stand to the words; from there up to the last rule
	at := s.g.Object
	for _, most := range []int{at.Px, layout.LeastPx} {
		for _, set.ObjectAt = range at.At {
			set.px = most
			set.Record.TitleY += down
			if at.NameDown {
				set.Box.Min.Y += down
				set.Photo.Min.Y += down
			}
			for _, set.as = range at.Sizes {
				end := s.RecordEnd(of.Rows, set.Record, at.Names, set.as)
				set.told = atlas.Flow{Beside: set.Words, Foot: foot}
				set.told.Beside.TitleY = max(set.Words.TitleY, end+wordsDown-set.as.Air)
				if len(of.Words) == 0 {
					end -= ruleUp
				} else {
					end = s.FlowEnd([]atlas.Said{{Words: of.Words[0]}}, set.told, most)
				}
				if end <= foot {
					return set
				}
			}
		}
	}
	s.Cut = append(s.Cut, "the record of "+of.ID)
	return set
}
