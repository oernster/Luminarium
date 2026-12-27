package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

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

const clearAll = "Clear all"

// Collection draws a page of the objects by date, the one with the object last looked at where page
// is less than nought (FR-038, FR-040).
func (p *Painter) Collection(h worded.Head, of application.CollectionPage, page int) atlas.Drawn {
	const (
		noneLines       = 8
		saidPx, step    = atlas.AxisPx, 42
		saidLines, over = 3, 14
	)
	s := p.head(h)
	if of.None != "" {
		at := s.g.Collection.None
		s.Para(of.None, image.Pt(at.X, at.TitleY), at.Room, noneLines, atlas.ReadPx, atlas.TitlePx)
		s.Pressed(s.g.Along(2), atlas.Button{Label: "Change the choices", Act: ToChoose}, atlas.Button{Label: clearAll, Act: ClearChoices})
		return s.Finish(h)
	}
	foot := 0
	if of.Said != "" {
		x, room := s.g.Across()
		foot = over + step*len(s.Broken(of.Said, room, saidPx, canvas.Sans))
		s.Para(of.Said, image.Pt(x, s.g.End()-foot+over+saidPx), room, saidLines, saidPx, step)
	}
	at := s.g.ObjectCards(foot)
	turn := atlas.PlaceIn(len(of.Of), len(at), page, of.First)
	turn.Onward = "Later"
	var photos []atlas.Shown
	for i, c := range of.Of[turn.From:turn.To] {
		photos = append(photos, atlas.Shown{Key: c.ID, Held: c.Held, Box: s.Exhibit(at[i], c.Exhibit), Otherwise: s.objectWithout})
		s.Spot(at[i], CollectionObject, c.At)
	}
	s.Photographs(p.photographs, true, false, photos...)
	s.Turning(turn, atlas.Button{Label: "Choose", Act: ToChoose})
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
	s.Pressed(s.g.Along(2), atlas.Button{Label: clearAll, Act: ClearChoices}, atlas.Button{Label: of.Show, Act: ShowChosen, On: true})
	return s.Finish(h)
}
