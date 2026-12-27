package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Laboratory is where the parts of the pages of the laboratory but those of the matrix sit.
type Laboratory struct {
	Cards                                      []image.Rectangle
	Photon, Body, Border, Prism, Surface, Size Experiment
}

// Experiment is where the parts of one sit; what one has none of is empty.
type Experiment struct {
	Drawing  image.Rectangle // the box that it is drawn in
	Aside    image.Rectangle // the one beside it
	Chart    image.Rectangle // what is charted, between its scales
	Title    atlas.Column    // of the chart
	Settings []image.Rectangle
	Glasses  image.Rectangle // the buttons that choose one
	Rows     Rows
	Table    atlas.Column // what stands under the results
	Told     Told
	Note     atlas.Column // what is said of the chart
}

// Rows are the results: the first on the baseline TitleY, Step apart.
type Rows struct {
	atlas.Column
	Step, Px int
}

// Told is what stands behind an experiment: its formulas at a size. Where After is more than
// nought it starts so far under the last of the results.
type Told struct {
	atlas.Column
	Px, After int
}

// What the pages of the experiments share.
const (
	stepperTall = 108
	between     = 20 // two settings side by side
	labWide     = 1000
	labRight    = 1080 // where the right half of a wide page starts
	labRightIn  = 1040
	labNarrow   = 850 // where that of a tall one does
	labNarrowIn = 710
)

func column(x, room, y int) atlas.Column { return atlas.Column{X: x, Room: room, TitleY: y} }

// steppers are the places of settings in rows of so many, from the top left on; a row with fewer
// has wider ones.
func steppers(x, y, w, gap int, rows ...int) (out []image.Rectangle) {
	for _, n := range rows {
		out = append(out, atlas.Grid(rect(x, y, w, stepperTall), n, 1, between)...)
		y += stepperTall + gap
	}
	return out
}

func (g *Geometry) laboratory() {
	const apart = 24 // two cards
	x, w := g.Across()
	if g.Wide() {
		const down = 90 // the cards reach where other pages have their buttons
		g.Laboratory = labLying()
		g.Laboratory.Cards = atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()+down), 3, 2, apart)
		return
	}
	const down = 80
	g.Laboratory = labStanding()
	g.Laboratory.Cards = atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()+down), 2, 3, apart)
}

func labLying() Laboratory {
	const x, top, right, in = atlas.Margin, atlas.PageTop, labRight, labRightIn
	return Laboratory{
		Photon: Experiment{
			Drawing: rect(x, top, 2080, 510), Settings: steppers(x, 682, labWide, 0, 2),
			Rows: Rows{column(x, labWide, 838), 54, 38}, Table: column(x, labWide, 1030), Told: Told{Column: column(right, in, 716), Px: 40},
		},
		Body: Experiment{
			Chart: rect(150, 250, 860, 910), Title: column(x, 980, 184), Settings: steppers(right, top, in, 0, 2),
			Rows: Rows{column(right, in, 314), 62, 40}, Told: Told{Column: column(right, in, 0), Px: 40, After: 78},
		},
		Border: Experiment{
			Drawing: rect(x, top, labWide, 620), Chart: rect(130, 838, 400, 340), Title: column(x, 640, 812), Settings: steppers(right, top, in, 14, 2, 1),
			Rows: Rows{column(right, in, 436), 62, 40}, Told: Told{Column: column(right, in, 0), Px: 42, After: 78}, Note: column(580, 460, 874),
		},
		Prism: Experiment{
			Drawing: rect(x, top, 1130, 510), Aside: rect(1194, top, 926, 510), Glasses: rect(x, 690, 530, 92), Settings: steppers(590, 682, 450, 0, 1),
			Rows: Rows{column(x, labWide, 840), 62, 40}, Table: column(x, labWide, 1008), Told: Told{Column: column(right, in, 716), Px: 40},
		},
		Surface: Experiment{
			Drawing: rect(x, top, labWide, 560), Chart: rect(150, 796, 870, 404), Title: column(x, 980, 766), Settings: steppers(right, top, in, 14, 2, 1),
			Rows: Rows{column(right, in, 440), 66, 42}, Told: Told{Column: column(right, in, 0), Px: 46, After: 92},
		},
		Size: Experiment{
			Drawing: rect(x, top, labWide, 560), Chart: rect(130, 796, 860, 404), Title: column(x, 980, 768), Settings: steppers(right, top, in, 12, 2, 2, 2),
			Rows: Rows{column(right, in, 550), 56, 40}, Told: Told{Column: column(right, in, 0), Px: 38, After: 62},
		},
	}
}

func labStanding() Laboratory {
	const x, top, w, right, in = atlas.Side, atlas.PageTop, atlas.SideRoom, labNarrow, labNarrowIn
	return Laboratory{
		Photon: Experiment{
			Drawing: rect(x, top, w, 510), Settings: steppers(x, 682, w, 0, 2),
			Rows: Rows{column(x, w, 844), 59, 40}, Table: column(x, w, 1062), Told: Told{Column: column(x, w, 1339), Px: 40},
		},
		Body: Experiment{
			Chart: rect(170, 206, 1350, 590), Title: column(x, w, 182), Settings: steppers(x, 900, w, 0, 2),
			Rows: Rows{column(x, w, 1058), 58, 40}, Told: Told{Column: column(x, w, 0), Px: 40, After: 68},
		},
		Border: Experiment{
			Drawing: rect(x, top, 760, 700), Chart: rect(150, 950, 620, 620), Title: column(x, 760, 924), Settings: steppers(right, top, in, 20, 1, 1, 1),
			Rows: Rows{column(right, in, 586), 66, 40}, Told: Told{Column: column(right, in, 940), Px: 42}, Note: column(x, w, 1676),
		},
		Prism: Experiment{
			Drawing: rect(x, top, 760, 600), Aside: rect(844, top, 716, 600), Glasses: rect(x, 772, 770, 92), Settings: steppers(860, 764, 700, 0, 1),
			Rows: Rows{column(x, w, 932), 60, 40}, Table: column(x, w, 1096), Told: Told{Column: column(x, w, 1386), Px: 42},
		},
		Surface: Experiment{
			Drawing: rect(x, top, 760, 620), Chart: rect(150, 870, 630, 850), Title: column(x, 760, 840), Settings: steppers(right, top, in, 20, 1, 1, 1),
			Rows: Rows{column(right, in, 590), 72, 40}, Told: Told{Column: column(right, in, 860), Px: 46},
		},
		Size: Experiment{
			Drawing: rect(x, top, 760, 740), Chart: rect(160, 1214, 610, 530), Title: column(70, 740, 1186), Settings: steppers(right, top, in, 18, 1, 1, 1, 1, 1, 1),
			Rows: Rows{column(x, w, 938), 55, 40}, Told: Told{Column: column(right, in, 1178), Px: 36},
		},
	}
}
