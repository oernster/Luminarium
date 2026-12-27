package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
)

// ObjectAt is where an object's page stands with its photograph in a box of one size: its record
// is beside the box, its words start no higher than their TitleY.
type ObjectAt struct {
	Box, Photo    image.Rectangle
	Record, Words atlas.Column
}

// Object is where the parts of an object's page and of the objects side by side sit.
type Object struct {
	Name     atlas.Column // of the object's own name
	Large    int          // the largest size of that name
	NameDown bool         // the name stands over the photograph too, which gives way to a second line
	At       []ObjectAt   // the largest box first: a smaller one leaves long records and words more room
	Names    int          // how much of the record its rows' names take
	Sizes    []atlas.Set
	Px       int // the largest size of the words
	Leads    atlas.Leads
	Beside   atlas.Abreast
	Pick     atlas.Picking
}

// LeastPx is the least size of whole sentences.
const LeastPx = 34

func (g *Geometry) object() {
	const inside, aside, groupsFor, airBeside = 14, 40, 12, 26 // groupsFor is how many families to pick from have room
	x, w := g.Across()
	o := &g.Object
	small := []atlas.Set{{Px: 38, Step: 45, Air: 16}, {Px: 36, Step: 42, Air: 14}, {Px: LeastPx, Step: 39, Air: 12}, {Px: 32, Step: 36, Air: 10}, {Px: atlas.LeastPx, Step: 34, Air: 9}}
	o.Leads, o.Pick = g.Leads(x, w), g.Picking(groupsFor)
	if g.Wide() {
		const across, down, gap = 4, 3, 16 // the names of some families ask for more room than a fifth
		all := o.Pick.Groups
		o.Pick.Groups = atlas.Grid(all[0].Union(all[len(all)-1]), across, down, gap)
		const (
			wide, tall         = 700, 660
			nameY, recordY     = 200, 270
			names, photo       = 270, 340
			largePx, px, under = 54, 38, 60
		)
		o.Name = atlas.Column{X: x + wide + aside, Room: w - wide - aside, TitleY: nameY}
		o.Large, o.Px, o.Names = largePx, px, names
		o.Sizes = append([]atlas.Set{{Px: 40, Step: 48, Air: 20}}, small...)
		o.Beside = g.Abreast(application.MostBeside, photo, airBeside)
		for _, less := range []int{0, 80, 160, 240, 320} {
			box := rect(x, atlas.PageTop, wide-less, tall-less)
			from := box.Max.X + aside
			o.At = append(o.At, ObjectAt{
				Box: box, Photo: box.Inset(inside), Record: atlas.Column{X: from, Room: x + w - from, TitleY: recordY},
				Words: atlas.Column{X: x, Room: w, TitleY: box.Max.Y + under},
			})
		}
		return
	}
	const (
		wide, tall         = 480, 760
		nameY, boxY, down  = 206, 240, 50 // down is from the top of the box to the first line of the record
		names, photo       = 260, 460
		largePx, px, under = 58, 42, 64
	)
	o.Name = atlas.Column{X: x, Room: w, TitleY: nameY}
	o.NameDown = true
	o.Large, o.Px, o.Names = largePx, px, names
	o.Sizes = append([]atlas.Set{{Px: 40, Step: 50, Air: 42}, {Px: 40, Step: 48, Air: 26}}, small...)
	o.Beside = g.Abreast(application.MostBeside, photo, airBeside)
	for _, less := range []int{0, 100, 200, 300, 400} {
		box := rect(x, boxY, wide-less/2, tall-less)
		from := box.Max.X + aside - airBeside/2 + 1
		o.At = append(o.At, ObjectAt{
			Box: box, Photo: box.Inset(inside), Record: atlas.Column{X: from, Room: x + w - from, TitleY: boxY + down},
			Words: atlas.Column{X: x, Room: w, TitleY: box.Max.Y + under},
		})
	}
}
