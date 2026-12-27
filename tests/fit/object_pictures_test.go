package fit

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	shared "remarkablepro-common/ui/theme"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// pictured is the colour of every photograph here; no part of a page has it.
var pictured = color.RGBA{R: 255, B: 255, A: 255}

// everyPicture stands for each photograph.
func everyPicture(string, bool) (image.Image, error) {
	const wide, tall = 300, 400
	img := image.NewRGBA(image.Rect(0, 0, wide, tall))
	draw.Draw(img, img.Rect, image.NewUniform(pictured), image.Point{}, draw.Src)
	return img, nil
}

// showing is the painter whose photographs a test can tell from all else.
func (r rig) showing() *paint.Painter {
	return r.p.Showing(atlas.Pictures{Read: everyPicture, Log: &commonkit.Log{}})
}

// hasPicture says whether any of a photograph shows in a part of a frame.
func hasPicture(d atlas.Drawn, r image.Rectangle) bool {
	const step = 6 // finer than the smallest photograph
	for y := r.Min.Y; y < r.Max.Y; y += step {
		for x := r.Min.X; x < r.Max.X; x += step {
			if d.Frame.RGBAAt(x, y) == pictured {
				return true
			}
		}
	}
	return false
}

// framed says whether a box has its edge drawn down the left.
func framed(d atlas.Drawn, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		if d.Frame.RGBAAt(r.Min.X+1, y) != shared.Black {
			return false
		}
	}
	return true
}

// FR-041, FR-049, FR-053: no box for a picture stands empty: the page of whatever has a photograph
// shows it; that of a moment or of a person without one has no box.
func TestNoPictureBoxIsEmpty(t *testing.T) {
	parted(t, parts, func(r rig, part int) {
		p := r.showing()
		held := func(what string, d atlas.Drawn, box image.Rectangle, wanted bool) {
			if hasPicture(d, d.Frame.Rect) != wanted {
				r.Errorf("%s: a picture shows is %v", what, !wanted)
			}
			box.Max.Y = box.Min.Y + box.Dx()
			if !wanted && framed(d, box) {
				r.Errorf("%s has an empty box", what)
			}
		}
		g := p.Geometry()
		r.Show(application.Collection)
		for _, o := range share(r.TheCollection().Of, part) {
			r.SeeObject(o.ID)
			held(o.ID, p.Object(r.Head(), r.TheObject()), image.Rectangle{}, o.Held)
		}
		for _, m := range share(r.Moments.All(), part) {
			r.SeeMoment(m.ID)
			of := r.TheMoment()
			held(m.ID, p.Moment(r.Head(), of, ""), g.Timeline.Moment.Photo, of.Shown != nil)
		}
		for _, one := range share(r.People.All(), part) {
			r.SeePerson(one.ID)
			of := r.ThePerson()
			held(one.ID, p.Person(r.Head(), of, ""), g.People.Person.Photo, of.Held)
		}
	})
}

// FR-038, FR-047, FR-052: every card of the objects has its photograph; everybody in the list and
// in a story has a portrait where one is held.
func TestEveryCardHasItsPicture(t *testing.T) {
	over(t, func(r rig) {
		p := r.showing()
		each := func(d atlas.Drawn, act atlas.Act, held func(at int) bool) {
			for _, s := range d.Spots {
				if s.Act == act && hasPicture(d, s.Box) != held(s.At) {
					r.Errorf("act %d at %d: held is %v", act, s.At, held(s.At))
				}
			}
		}
		r.Show(application.Collection)
		cards := r.TheCollection()
		const onAPage = 12 // cards of the objects; people too
		for page := range (len(cards.Of) + onAPage - 1) / onAPage {
			each(p.Collection(r.Head(), cards, page), paint.CollectionObject, func(at int) bool { return cards.Of[at].Held })
		}
		r.Show(application.People)
		all := r.ThePeople()
		everybody := append(all.People[:len(all.People):len(all.People)], all.Houses...)
		for page := range (len(everybody) + onAPage) / onAPage {
			each(p.People(r.Head(), all, page), paint.OpenPerson, func(at int) bool { return everybody[at].Held })
		}
		for _, story := range r.Moments.Stories.All() {
			for i := range story.Moments {
				r.SeeStory(story.ID, i)
				of := r.TheStory()
				each(p.StoryStep(r.Head(), of, ""), paint.OpenStoryName, func(at int) bool { return of.Names[at].Held })
			}
		}
	})
}
