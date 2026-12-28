package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Laboratory is where the parts of the pages of the laboratory but those of the matrix sit.
type Laboratory struct {
	Cards                                      []image.Rectangle
	Photon, Body, Border, Prism, Surface, Size Experiment
	Slit, Slits, Polarisers, Fibre             Experiment
	LED, Resonator                             Experiment
	Words                                      image.Rectangle // what is said of the cards, after the last of them
}

// Experiment is where the parts of one sit; what one has none of is empty.
type Experiment struct {
	Drawing  image.Rectangle // the box that it is drawn in
	Aside    image.Rectangle // the one beside it or under it
	Chart    image.Rectangle // what is charted, between its scales
	Title    atlas.Column    // of the chart
	Settings []image.Rectangle
	Glasses  image.Rectangle // the buttons that choose one
	Rows     Rows
	Table    atlas.Column // what stands under the results
	Told     Told
	Note     atlas.Column // what is said of the chart
	Remark   atlas.Column // what is to be known beside the results
	Panel    atlas.Column // what no panel can show, where that has a place of its own
}

// Rows are the results: the first on the baseline TitleY, Step apart.
type Rows struct {
	atlas.Column
	Step, Px int
	Halves   bool // they stand two abreast
}

// Told is what stands behind an experiment: its formulas at a size. Where After is more than
// nought it starts so far under the last of the results, under the remark where there is one. Halves
// says that it stands in two columns.
type Told struct {
	atlas.Column
	Px, After int
	Halves    bool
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
	const apart, few, many = 20, 3, 4 // two cards; how many each way
	x, w := g.Across()
	if g.Wide() {
		const down = 96 // the cards reach where other pages have their buttons
		g.Laboratory = labLying()
		g.Laboratory.cards(atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()+down), many, few, apart))
		return
	}
	const down = 80
	g.Laboratory = labStanding()
	g.Laboratory.cards(atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()+down), few, many, apart))
}

// cards takes the places of the cards; the last of them is for words.
func (l *Laboratory) cards(at []image.Rectangle) {
	last := len(at) - 1
	l.Cards, l.Words = at[:last], at[last]
}

func labLying() Laboratory {
	const x, top, right, in = atlas.Margin, atlas.PageTop, labRight, labRightIn
	return Laboratory{
		Photon: Experiment{
			Drawing: rect(x, top, 2080, 510), Settings: steppers(x, 682, labWide, 0, 2),
			Rows: Rows{Column: column(x, labWide, 838), Step: 54, Px: 38}, Table: column(x, labWide, 1030), Told: Told{Column: column(right, in, 716), Px: 40},
		},
		Body: Experiment{
			Chart: rect(150, 250, 860, 910), Title: column(x, 980, 184), Settings: steppers(right, top, in, 0, 2),
			Rows: Rows{Column: column(right, in, 314), Step: 62, Px: 40}, Told: Told{Column: column(right, in, 0), Px: 40, After: 78},
		},
		Border: Experiment{
			Drawing: rect(x, top, labWide, 620), Chart: rect(130, 838, 400, 340), Title: column(x, 640, 812), Settings: steppers(right, top, in, 14, 2, 1),
			Rows: Rows{Column: column(right, in, 436), Step: 62, Px: 40}, Told: Told{Column: column(right, in, 0), Px: 42, After: 78}, Note: column(580, 460, 874),
		},
		Prism: Experiment{
			Drawing: rect(x, top, 1130, 510), Aside: rect(1194, top, 926, 510), Glasses: rect(x, 690, 530, 92), Settings: steppers(590, 682, 450, 0, 1),
			Rows: Rows{Column: column(x, labWide, 840), Step: 62, Px: 40}, Table: column(x, labWide, 1008), Told: Told{Column: column(right, in, 716), Px: 40},
		},
		Surface: Experiment{
			Drawing: rect(x, top, labWide, 560), Chart: rect(150, 796, 870, 404), Title: column(x, 980, 766), Settings: steppers(right, top, in, 14, 2, 1),
			Rows: Rows{Column: column(right, in, 440), Step: 66, Px: 42}, Told: Told{Column: column(right, in, 0), Px: 46, After: 92},
		},
		Size: Experiment{
			Drawing: rect(x, top, labWide, 560), Chart: rect(130, 796, 860, 404), Title: column(x, 980, 768), Settings: steppers(right, top, in, 12, 2, 2, 2),
			Rows: Rows{Column: column(right, in, 550), Step: 56, Px: 40}, Told: Told{Column: column(right, in, 0), Px: 38, After: 62},
		},
		Slit:  slitsLying(2),
		Slits: slitsLying(2, 1),
		Polarisers: Experiment{
			Drawing: rect(x, top, labWide, 620), Chart: rect(150, 862, 560, 320), Title: column(x, labWide, 828), Settings: steppers(right, top, in, 0, 1),
			Rows: Rows{Column: column(right, in, 320), Step: 66, Px: 42}, Told: Told{Column: column(right, in, 0), Px: 44, After: 92}, Note: column(770, 270, 902),
		},
		Fibre: Experiment{
			Drawing: rect(x, top, labWide, 600), Aside: rect(x, 806, labWide, 280), Chart: rect(160, 846, 500, 330), Title: column(x, labWide, 812), Settings: steppers(right, top, in, 14, 2, 1),
			Rows: Rows{Column: column(right, in, 436), Step: 62, Px: 40}, Told: Told{Column: column(right, in, 0), Px: 42, After: 84}, Note: column(700, 340, 886),
		},
		LED: Experiment{
			Drawing: rect(x, top, 900, 520), Aside: rect(960, top, 1160, 520), Panel: column(984, 1112, 634), Settings: steppers(x, 690, labWide, 0, 2),
			Rows: Rows{Column: column(x, labWide, 844), Step: 52, Px: 36}, Table: column(x, labWide, 1024), Remark: column(right, in, 724), Told: Told{Column: column(right, in, 0), Px: 40, After: 16},
		},
		Resonator: Experiment{
			Drawing: rect(x, top, 900, 520), Aside: rect(960, top, 1160, 520), Settings: steppers(x, 690, labWide, 14, 2, 1),
			Rows: Rows{Column: column(x, labWide, 968), Step: 54, Px: 38}, Table: column(x, labWide, 1052), Remark: column(right, in, 724), Told: Told{Column: column(right, in, 0), Px: 40, After: 16},
		},
	}
}

// slitsLying is the page of one slit or of two, whose settings stand in rows of so many. Aside is the
// strip of shades over the chart.
func slitsLying(rows ...int) Experiment {
	const x, top, right, in = atlas.Margin, atlas.PageTop, labRight, labRightIn
	of := Experiment{
		Drawing: rect(x, top, labWide, 300), Aside: rect(150, 522, 850, 56), Chart: rect(150, 600, 850, 430), Title: column(x, labWide+between, 504), Settings: steppers(right, top, in, 14, rows...),
		Note: column(x, labWide, 1168),
		Told: Told{Column: column(right, in, 0), Px: 42, After: 84},
	}
	of.Rows = Rows{Column: column(right, in, of.Settings[len(of.Settings)-1].Max.Y+56), Step: 62, Px: 40}
	return of
}

func labStanding() Laboratory {
	const x, top, w, right, in = atlas.Side, atlas.PageTop, atlas.SideRoom, labNarrow, labNarrowIn
	const lengths = 1060 // the settings of a length, which say more than that of an index
	return Laboratory{
		Photon: Experiment{
			Drawing: rect(x, top, w, 510), Settings: steppers(x, 682, w, 0, 2),
			Rows: Rows{Column: column(x, w, 844), Step: 59, Px: 40}, Table: column(x, w, 1062), Told: Told{Column: column(x, w, 1339), Px: 40},
		},
		Body: Experiment{
			Chart: rect(170, 206, 1350, 590), Title: column(x, w, 182), Settings: steppers(x, 900, w, 0, 2),
			Rows: Rows{Column: column(x, w, 1058), Step: 58, Px: 40}, Told: Told{Column: column(x, w, 0), Px: 40, After: 68},
		},
		Border: Experiment{
			Drawing: rect(x, top, 760, 700), Chart: rect(150, 950, 620, 620), Title: column(x, 760, 924), Settings: steppers(right, top, in, 20, 1, 1, 1),
			Rows: Rows{Column: column(right, in, 586), Step: 66, Px: 40}, Told: Told{Column: column(right, in, 940), Px: 42}, Note: column(x, w, 1676),
		},
		Prism: Experiment{
			Drawing: rect(x, top, 760, 600), Aside: rect(844, top, 716, 600), Glasses: rect(x, 772, 770, 92), Settings: steppers(860, 764, 700, 0, 1),
			Rows: Rows{Column: column(x, w, 932), Step: 60, Px: 40}, Table: column(x, w, 1096), Told: Told{Column: column(x, w, 1386), Px: 42},
		},
		Surface: Experiment{
			Drawing: rect(x, top, 760, 620), Chart: rect(150, 870, 630, 850), Title: column(x, 760, 840), Settings: steppers(right, top, in, 20, 1, 1, 1),
			Rows: Rows{Column: column(right, in, 590), Step: 72, Px: 40}, Told: Told{Column: column(right, in, 860), Px: 46},
		},
		Size: Experiment{
			Drawing: rect(x, top, 760, 740), Chart: rect(160, 1214, 610, 530), Title: column(70, 740, 1186), Settings: steppers(right, top, in, 18, 1, 1, 1, 1, 1, 1),
			Rows: Rows{Column: column(x, w, 938), Step: 55, Px: 40}, Told: Told{Column: column(right, in, 1178), Px: 36},
		},
		Slit:  slitsStanding(1, 1),
		Slits: slitsStanding(1, 1, 1),
		Polarisers: Experiment{
			Drawing: rect(x, top, w, 640), Chart: rect(170, 880, 640, 390), Title: column(x, 820, 846), Settings: steppers(890, 830, 670, 0, 1),
			Rows: Rows{Column: column(890, 670, 996), Step: 66, Px: 40}, Told: Told{Column: column(x, w, 1390), Px: 42}, Note: column(890, 670, 1200),
		},
		Fibre: Experiment{
			Drawing: rect(x, top, w, 580), Aside: rect(x, 940, 700, 330), Chart: rect(170, 980, 560, 310), Title: column(x, 860, 940), Settings: steppers(x, 748, w, 0, 3),
			Rows: Rows{Column: column(850, 710, 1006), Step: 66, Px: 40}, Told: Told{Column: column(x, w, 1396), Px: 40}, Note: column(850, 710, 1200),
		},
		LED: Experiment{
			Drawing: rect(x, top, w, 306), Aside: rect(x, 472, w, 342), Settings: steppers(x, 832, w, 0, 2),
			Rows: Rows{Column: column(x, w, 990), Step: 54, Px: 36, Halves: true}, Table: column(x, w, 1078), Remark: column(x, w, 1380), Told: Told{Column: column(x, w, 0), Px: 40, After: 18, Halves: true},
		},
		Resonator: Experiment{
			Drawing: rect(x, top, w, 436), Aside: rect(x, 602, w, 330), Settings: append(steppers(x, 950, lengths, 0, 2), steppers(x+lengths+between, 950, w-lengths-between, 0, 1)...),
			Rows: Rows{Column: column(x, w, 1112), Step: 54, Px: 36, Halves: true}, Table: column(x, w, 1150), Remark: column(x, w, 1404), Told: Told{Column: column(x, w, 0), Px: 40, After: 22, Halves: true},
		},
	}
}

// slitsStanding is slitsLying for a tall page.
func slitsStanding(rows ...int) Experiment {
	const x, top, w, right, in = atlas.Side, atlas.PageTop, atlas.SideRoom, labNarrow, labNarrowIn
	return Experiment{
		Drawing: rect(x, top, 760, 440), Aside: rect(190, 650, 1330, 56), Chart: rect(190, 728, 1330, 360), Title: column(x, w, 632), Settings: steppers(right, top, in, 20, rows...),
		Note: column(x, w, 1222),
		Rows: Rows{Column: column(x, w, 1278), Step: 64, Px: 38, Halves: true}, Told: Told{Column: column(x, w, 1430), Px: 42},
	}
}
