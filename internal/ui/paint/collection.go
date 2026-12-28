package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
)

// What a tap on a page of the collection asks for.
const (
	CollectionObject atlas.Act = CollectionActs + iota // the one in place At of them all
	ToChoose
	ShowChosen
	ClearChoices
	ChooseFamily // the choice At, as those after it, in the order of application.ChoiceBy
	ChooseRegion
	ChooseCentury
	ChooseMuseum
)

// Collection draws a page of the objects by date, the one with the object last looked at where page
// is less than nought (FR-038, FR-040).
func (p *Painter) Collection(h worded.Head, of application.CollectionPage, page int) atlas.Drawn {
	s := p.head(h)
	list := atlas.Collected{Many: len(of.Of), First: of.First, Said: of.Said, None: of.None}
	p.Collected(s.Sheet, list, page, atlas.CollectedActs{Choose: ToChoose, Clear: ClearChoices}, p.photographs, func(r image.Rectangle, i int) atlas.Shown {
		c := of.Of[i]
		s.Spot(r, CollectionObject, c.At)
		return atlas.Shown{Key: c.ID, Held: c.Held, Box: s.Exhibit(r, c.Exhibit), Otherwise: s.objectWithout}
	})
	return s.Finish(h)
}

// chooseHeadings stand over the choices.
var chooseHeadings = [application.ChoicesBy]string{
	application.ByFamily: "Family", application.ByRegion: "Part of the world", application.ByCentury: "Century it was made in", application.ByMuseum: "Museum",
}

// Choose draws what the objects are chosen by; the pages after the first are all the museums
// (FR-039).
func (p *Painter) Choose(h worded.Head, of application.ChoosePage, page int) atlas.Drawn {
	const wordsPx, step, most = 36, 46, 4
	s, at := p.head(h), p.g.Collection.Choose
	museums := of.Of[application.ByMuseum]
	if page > 0 {
		turn := atlas.PlaceIn(len(museums), len(at.Every.Of), page-1, 0)
		s.Options(chooseHeadings[application.ByMuseum], at.Every, museums[turn.From:turn.To], ChooseMuseum)
		s.Turning(atlas.Place{Page: turn.Page + 1, Pages: turn.Pages + 1}, atlas.Button{Label: of.Show, Act: ShowChosen})
		return s.Finish(h)
	}
	for by, places := range at.Of {
		room := len(places.Of)
		if application.ChoiceBy(by) == application.ByMuseum && len(museums) > room {
			room--
			s.Option(places.Of[room], worded.Option{Name: of.AllMuseums, Count: worded.NoCount, At: 1}, atlas.Turn)
		}
		s.Options(chooseHeadings[by], places, worded.Few(of.Of[by], room), ChooseFamily+atlas.Act(by))
	}
	s.Para(of.Told, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, most, wordsPx, step)
	s.Pressed(s.g.Along(2), atlas.Button{Label: atlas.ClearAll, Act: ClearChoices}, atlas.Button{Label: of.Show, Act: ShowChosen, On: true})
	return s.Finish(h)
}
