package paint

import (
	"image"
	"image/color"
	"math"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/theme"
)

// totalReflection writes the page of total internal reflection: three rays from one place in glass, what each
// does, the angle worked out and light kept in a fibre.
func (s *sheet) totalReflection(of application.PrinciplePage, told []string, foot int) {
	const underRays, underLetters, underFibre, beside, tellDown, apart = 48, 62, 32, 50, 28, 8
	at := s.g.Science.Total
	s.raysThrownBack(at.Rays, of.Total)
	s.formulaIn(of.Formula.Of, at.Formula)
	letters := s.formulaLetters(of.Formula, at.Letters, at.Px, true)
	y := at.Rays.Max.Y + underRays
	if at.Keys.TitleY > 0 {
		s.rayCaseKeys(of.Total.Rays, at.Keys)
		y = letters + underLetters
	} else {
		keys := at.Keys
		keys.TitleY = letters + underRays - apart
		s.rayCaseKeys(of.Total.Rays, keys)
	}
	x, w := s.g.Across()
	// The fibre with the angles under it stand at the foot; the words have what is left over them.
	low := underFibre - apart + atlas.HeadBar + at.CaseTall
	fits := func(n int) bool {
		return bandColumn{sheet: s}.words(strings.Join(told[:n], " "), image.Pt(x, y), w, at.Px)-at.Px/2+at.Fibre.Y+low <= foot
	}
	n := len(told)
	for n > 1 && !fits(n) {
		n--
	}
	y = bandColumn{sheet: s, draws: true}.words(strings.Join(told[:n], " "), image.Pt(x, y), w, at.Px) - at.Px/2
	fibre := screens.Rect(x+apart/2, y, at.Fibre.X, at.Fibre.Y)
	s.fibreDrawn(fibre)
	left := fibre.Max.X + beside
	bandColumn{sheet: s, draws: true}.words(of.Total.Fibre, image.Pt(left, y+tellDown), x+w-left, at.Px)
	s.criticalAngles(of.Total, image.Rect(x, fibre.Max.Y+underFibre-apart, x+w, fibre.Max.Y+underFibre-apart+atlas.HeadBar), at.CaseTall)
}

// rayCaseKeys says what each of the rays does.
func (s *sheet) rayCaseKeys(of []application.RayCase, at atlas.Column) {
	const disc, words, drop = 30, 76, 13
	if rays := s.g.Science.Total.Rays; at.X > rays.Max.X && at.TitleY+(len(of)-1)*s.g.Science.Total.KeyStep > rays.Max.Y { // the words below would run into them
		s.Cut = append(s.Cut, of[len(of)-1].Says)
	}
	for i, r := range of {
		y := at.TitleY + i*s.g.Science.Total.KeyStep
		s.Numbered(image.Pt(at.X+disc, y), i+1)
		s.Shrunk(r.Says, image.Pt(at.X+words, y+drop), at.Room-words, canvas.Sans, canvas.Start, s.g.Science.Total.Px, atlas.AxisPx)
	}
}

// criticalAngles writes the angles worked out, each in a box under their heading.
func (s *sheet) criticalAngles(of *application.ReflectionPage, bar image.Rectangle, tall int) {
	const edge, side, down, ofPx, anglePx, saidDown, foundDown, largePx = 3, 20, 44, atlas.AsidePx, atlas.SmallPx, 42, 92, atlas.LongPx
	s.Barred(bar, of.Heading)
	n := len(of.Cases)
	for i, c := range of.Cases {
		r := image.Rect(bar.Min.X+bar.Dx()*i/n, bar.Max.Y, bar.Min.X+bar.Dx()*(i+1)/n, bar.Max.Y+tall)
		framed(s.Canvas, r, edge)
		if mid := r.Min.X + r.Dx()/2; !s.g.Wide() {
			s.Shrunk(c.Of, image.Pt(mid, r.Min.Y+saidDown), r.Dx()-side-side, canvas.Sans, canvas.Middle, ofPx, atlas.LeastPx)
			s.Say(c.Angle, image.Pt(mid, r.Min.Y+foundDown), largePx, canvas.SansBold, theme.Black, canvas.Middle)
			continue
		}
		s.Say(c.Angle, image.Pt(r.Max.X-side, r.Min.Y+down), anglePx, canvas.SansBold, theme.Black, canvas.End)
		s.Shrunk(c.Of, image.Pt(r.Min.X+side, r.Min.Y+down), r.Dx()-side-side-side-s.WidthOf(c.Angle, anglePx, canvas.SansBold), canvas.Sans, canvas.Start, ofPx, atlas.LeastPx)
	}
}

// glassFilled fills a box as glass: its colour with the dashes that tell it from what has none.
func (s *sheet) glassFilled(r image.Rectangle) {
	const grain = 1.4
	dashed := marks["dashes"]
	s.Paint(r, func(x, y float64) (color.RGBA, bool) {
		if dashed(math.Mod(x, square*grain)/grain, math.Mod(y, square*grain)/grain) {
			return theme.Blue, true
		}
		return theme.Glass, true
	})
}

// Sizes of the drawings of rays in glass.
const (
	rayWide, rayCased = 9, 17
	rayHead, rayTurn  = 40, .48
	rayHeadEdge       = 4
)

// rayArrow is the head of an arrow whose point is at b, for a ray that comes from a.
func (s *sheet) rayArrow(a, b sketchAt, col color.Color) {
	way := math.Atan2(b[1]-a[1], b[0]-a[0])
	head := points{b}
	for _, turn := range []float64{rayTurn, -rayTurn} {
		sin, cos := math.Sincos(way - turn)
		head = append(head, sketchAt{b[0] - rayHead*cos, b[1] - rayHead*sin})
	}
	edged(s.Canvas, head, col, rayHeadEdge)
}

// raysThrownBack draws the three rays from one place in the glass, each at its true angle and numbered.
func (s *sheet) raysThrownBack(r image.Rectangle, of *application.ReflectionPage) {
	const (
		border, deep              = 40, 37 // hundredths of the height
		source, round, roundEdge  = 90, 17, 6
		normal, normalWide        = 92, 3
		line, inside, edge        = 5, 26, 4
		upInside                  = 40
		partWay, onBorder, off    = .62, 200, 50
		words, over, below, px    = 24, 24, 48, atlas.KeyPx
		noteUp, noteStep, notePx  = 22, 40, 32
		pastMiddle, arrowPastHead = 22, 20
	)
	s.Card(r)
	y, down := float64(r.Min.Y+r.Dy()*border/hundred), float64(r.Dy()*deep/hundred)
	s.glassFilled(image.Rect(r.Min.X+edge, int(y), r.Max.X-edge, r.Max.Y-edge))
	s.Line(float64(r.Min.X), y, float64(r.Max.X), y, line, theme.Black)
	from := sketchAt{float64(r.Min.X + source), y + down}
	hues := []color.Color{theme.Comes, theme.Back, theme.GoesOn}
	var numbers []sketchAt
	for i, ray := range of.Rays {
		hit := sketchAt{from[0] + down*math.Tan(inRadians(ray.In)), y}
		screens.Dashed(s.Canvas, points{{hit[0], y - normal}, {hit[0], y + normal}}, normalWide, sketchDash, theme.Black)
		sin, cos := math.Sincos(inRadians(ray.Out))
		tip, gone := sketchAt{float64(r.Max.X - inside), y}, float64(onBorder) // along the border
		if long := (y - float64(r.Min.Y) - upInside) / cos; ray.Leaves && hit[0]+long*sin < tip[0] {
			tip, gone = sketchAt{hit[0] + long*sin, y - long*cos}, partWay*long
		} else if !ray.Leaves {
			sin, cos = math.Sincos(inRadians(ray.In))
			long = min((tip[0]-hit[0])/sin, (float64(r.Max.Y-inside)-y)/cos)
			tip, gone = sketchAt{hit[0] + long*sin, y + long*cos}, partWay*long
		}
		cosOn, sinOn, _ := along(hit, tip)
		numbers = append(numbers, sketchAt{hit[0] + gone*cosOn + off*sinOn, y + gone*sinOn - off*cosOn})
		cosIn, sinIn, longIn := along(from, hit)
		short := sketchAt{tip[0] - arrowPastHead*cosOn, tip[1] - arrowPastHead*sinOn}
		for _, w := range []struct {
			wide float64
			col  color.Color
		}{{rayCased, theme.Black}, {rayWide, hues[i]}} {
			s.Line(from[0], from[1], hit[0], hit[1], w.wide, w.col)
			s.Line(hit[0], hit[1], short[0], short[1], w.wide, w.col)
		}
		s.rayArrow(hit, tip, hues[i])
		s.rayArrow(from, sketchAt{from[0] + (longIn/2+pastMiddle)*cosIn, from[1] + (longIn/2+pastMiddle)*sinIn}, hues[i])
	}
	screens.Dot(s.Canvas, from, round, roundEdge, theme.White, theme.Black)
	for i, n := range numbers {
		s.Numbered(image.Pt(int(n[0]), int(n[1])), i+1)
	}
	x := r.Min.X + words
	s.Haloed("air", image.Pt(x, int(y)-over), px, canvas.SansBold, canvas.Start)
	s.Haloed("glass", image.Pt(x, int(y)+below), px, canvas.SansBold, canvas.Start)
	for i, n := range of.Notes {
		s.Haloed(n, image.Pt(x, r.Max.Y-noteUp-(len(of.Notes)-1-i)*noteStep), notePx, canvas.Sans, canvas.Start)
	}
}

// fibreDrawn draws light kept in one: it is thrown back from wall to wall, each time at more than the
// critical angle.
func (s *sheet) fibreDrawn(r image.Rectangle) {
	const edge, bounce = 6, 450 // how far it goes from wall to wall and back, at the least
	s.glassFilled(r)
	framed(s.Canvas, r, edge)
	n := max(2, r.Dx()/bounce*2)
	run := float64(r.Dx()) / float64(n)
	mid := float64(r.Min.Y+r.Max.Y) / 2
	way := points{{float64(r.Min.X), mid}}
	for i := range n {
		y := r.Min.Y
		if i%2 == 1 {
			y = r.Max.Y
		}
		way = append(way, sketchAt{float64(r.Min.X) + run*(float64(i)+.5), float64(y)})
	}
	end := sketchAt{float64(r.Max.X), mid}
	way = append(way, end)
	screens.Strokes(s.Canvas, theme.Black, rayCased, way)
	screens.Strokes(s.Canvas, theme.GoesOn, rayWide, way)
	s.rayArrow(way[len(way)-2], end, theme.GoesOn)
}
