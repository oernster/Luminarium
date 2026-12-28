package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/ui/layout"
)

// KindsBeside are what the pages of the kinds side by side ask for.
var KindsBeside = BesideActs{Change: ChangeKind, TakeOut: TakeKindOut, Back: BackToKinds, Add: AddKind, Pick: PickKind, Tap: TapKind}

// kindShown is what shows a kind: its photograph, else what draws its stage. One with neither has
// no place for a picture.
func kindShown(k application.BesideKind, draws func(*mechanisms.Stage, image.Rectangle)) atlas.Shown {
	shown := atlas.Shown{Key: k.Photo, Held: k.Photo != ""}
	if !shown.Held && k.Drawn != nil {
		shown.Otherwise = func(r image.Rectangle) { draws(k.Drawn, r) }
	}
	return shown
}

// CompareKinds draws the displays side by side in rows of one order, none before another by merit
// (FR-098).
func (p *Painter) CompareKinds(h worded.Head, of application.KindsCompared) atlas.Drawn {
	const most, step = 2, 43
	s, at := p.head(h), p.g.Kinds.Beside
	compared(p, s, of, at.Abreast, "a kind", KindsBeside, func(k application.BesideKind) atlas.Standing {
		return atlas.Standing{Shown: kindShown(k, s.stageNamed), Name: k.Name, Tag: k.Notice}
	})
	s.Para(application.NotByMerit, image.Pt(at.Says.X, at.Says.TitleY), at.Says.Room, most, layout.LeastPx, step)
	return s.Finish(h)
}

// stageNamed draws a stage in a box with what it is called under that.
func (s *sheet) stageNamed(of *mechanisms.Stage, r image.Rectangle) {
	const (
		px, step   = 32, 38
		down, foot = 38, 8 // the first of its lines from the box; under the last
		in, over   = 20, 14
		grain      = .7
	)
	lines := s.g.Kinds.Beside.Lines
	r.Max.Y -= down + (lines-1)*step + foot
	s.Card(r)
	s.stage(of, r.Inset(over).Intersect(image.Rect(r.Min.X+in, r.Min.Y, r.Max.X-in, r.Max.Y)), grain)
	name := of.Name
	if _, after, ok := strings.Cut(name, ": "); ok && len(s.Broken(name, r.Dx(), atlas.LeastPx, canvas.Sans)) > lines {
		name = after // what it shows rather than when
	}
	fits := px
	said := s.Broken(name, r.Dx(), fits, canvas.Sans)
	for ; len(said) > lines && fits > atlas.LeastPx; said = s.Broken(name, r.Dx(), fits, canvas.Sans) {
		fits--
	}
	if len(said) > lines {
		s.Cut = append(s.Cut, name)
	}
	for i, l := range said {
		s.Label(l, image.Pt((r.Min.X+r.Max.X)/2, r.Max.Y+down+i*step), r.Dx(), fits, canvas.Sans, canvas.Middle)
	}
}

// PickKinds draws a page of the displays to pick one from, under the families to go to.
func (p *Painter) PickKinds(h worded.Head, of application.KindsToPick, page int) atlas.Drawn {
	const grain = .5
	s := p.head(h)
	small := func(of *mechanisms.Stage, r image.Rectangle) { s.stage(of, r, grain) }
	picking(p, s, of, page, p.g.Kinds.Pick, KindsBeside, func(k application.BesideKind) atlas.Pickable {
		return atlas.Pickable{Shown: kindShown(k, small), Name: k.Name, Tag: k.Notice, Under: k.Under}
	})
	return s.Finish(h)
}
