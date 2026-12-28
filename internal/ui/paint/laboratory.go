package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// What the places on the pages of the laboratory ask for.
const (
	SeeExperiment   = LaboratoryActs + iota // at is its application.LaboratoryView
	StepLess                                // at is the application.Knob
	StepMore                                //
	ResetExperiment                         //
	ChooseGlass                             // at is its place in the list
	SeeOnward                               // to a page of another subject
)

// The sizes and steps of what stands behind an experiment.
const (
	toldPx, toldStep = atlas.AxisPx, 42
	namePx           = 36
	pieceApart       = 56 // two formulas on a line
	underPiece       = 12 // from one line of them to the next, over their size
)

// Laboratory draws the pages of the laboratory but those of the matrix.
func (p *Painter) Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn {
	for v, draw := range map[application.LaboratoryView]func(*sheet, layout.Experiment, application.LaboratoryPage){
		application.OnePhoton: (*sheet).photonPage, application.GlowingBody: (*sheet).bodyPage, application.Refraction: (*sheet).borderPage,
		application.ThePrism: (*sheet).prismPage, application.OnASurface: (*sheet).surfacePage, application.DisplaySize: (*sheet).sizePage,
		application.OneSlit: (*sheet).slitsPage, application.TwoSlits: (*sheet).slitsPage, application.Polarisers: (*sheet).polarisersPage, application.Fibre: (*sheet).fibrePage,
		application.LEDColour: (*sheet).ledPage, application.Modes: (*sheet).resonatorPage,
	} {
		if v == of.View {
			return p.experiment(h, of, draw)
		}
	}
	s := p.head(h)
	s.cards(of)
	return s.Finish(h)
}

// placed is where the parts of an experiment sit.
func placed(g layout.Laboratory, v application.LaboratoryView) layout.Experiment {
	switch v {
	case application.OnePhoton:
		return g.Photon
	case application.GlowingBody:
		return g.Body
	case application.Refraction:
		return g.Border
	case application.ThePrism:
		return g.Prism
	case application.OnASurface:
		return g.Surface
	case application.OneSlit:
		return g.Slit
	case application.TwoSlits:
		return g.Slits
	case application.Polarisers:
		return g.Polarisers
	case application.Fibre:
		return g.Fibre
	case application.LEDColour:
		return g.LED
	case application.Modes:
		return g.Resonator
	}
	return g.Size
}

// experiment draws what all of them have round the drawing of one: its settings, its results, what
// stands behind it and its buttons (FR-071).
func (p *Painter) experiment(h worded.Head, of application.LaboratoryPage, draw func(*sheet, layout.Experiment, application.LaboratoryPage)) atlas.Drawn {
	g := placed(p.g.Laboratory, of.View)
	alone := of.Told.Panel
	if g.Panel.Room > 0 {
		of.Told.Panel = ""
	}
	h, of.Told = p.credited(h, of.Told)
	s := p.head(h)
	draw(s, g, of)
	if g.Panel.Room > 0 {
		s.Label(alone, image.Pt(g.Panel.X, g.Panel.TitleY), g.Panel.Room, atlas.LeastPx, canvas.Sans, canvas.Start)
	}
	for i, v := range of.Settings {
		at := int(v.Knob)
		s.Stepper(g.Settings[i], v.Stepper, atlas.Asks{Act: StepLess, At: at}, atlas.Asks{Act: StepMore, At: at})
	}
	s.results(of.Rows, g.Rows)
	switch {
	case of.Remark != "":
		const most, px, step = 3, atlas.AsidePx, 46
		g.Told.TitleY = s.Para(of.Remark, image.Pt(g.Remark.X, g.Remark.TitleY), g.Remark.Room, most, px, step) + g.Told.After
	case g.Told.After > 0:
		g.Told.TitleY = g.Rows.TitleY + (len(of.Rows)-1)*g.Rows.Step + g.Told.After
	}
	s.explained(of.Told, g.Told)
	var strip []atlas.Button
	if of.Onward != "" {
		strip = append(strip, atlas.Button{Label: of.Onward, Act: SeeOnward})
	}
	for _, v := range of.Beside {
		strip = append(strip, atlas.Button{Label: of.Button(v), Act: SeeExperiment, At: int(v), On: v == of.View})
	}
	strip = append(strip, atlas.Button{Label: "Reset", Act: ResetExperiment})
	s.Pressed(p.g.Along(len(strip)), strip...)
	return s.Finish(h)
}

// credited is the credit with what no panel can show, where one line holds both; else that goes
// with what the page leaves out (FR-034, FR-086).
func (p *Painter) credited(h worded.Head, of application.Explained) (worded.Head, application.Explained) {
	if of.Panel == "" {
		return h, of
	}
	if whole := h.Credit + " " + of.Panel; p.Blank().WidthOf(whole, atlas.LeastPx, canvas.Sans) <= p.g.Room() {
		h.Credit = whole
	} else {
		of.Leaves += " " + of.Panel
	}
	return h, of
}

// results draws the figures; a note that would push a figure off its line is left out.
func (s *sheet) results(rows []worded.Row, at layout.Rows) {
	if at.Halves {
		beside := at
		at.Column, beside.Column = halved(at.Column)
		at.Halves, beside.Halves = false, false
		var left, right []worded.Row
		for i, r := range rows {
			if i%2 == 0 {
				left = append(left, r)
			} else {
				right = append(right, r)
			}
		}
		s.results(left, at)
		s.results(right, beside)
		return
	}
	const toNote, toValue = 16, 24 // what the shared rows leave free
	var out []worded.Row
	for _, r := range rows {
		if r.Note != "" && s.WidthOf(r.Label, at.Px, canvas.Sans)+toNote+s.WidthOf(r.Note, atlas.AppNamePx, canvas.Sans)+toValue+s.WidthOf(r.Value, at.Px, canvas.SansBold) > at.Room {
			r.Note = ""
		}
		out = append(out, r)
	}
	const rule = 22
	s.Rows(out, at.Column, at.TitleY, at.Step, at.TitleY+max(1, len(rows)-1)*at.Step+rule, at.Px)
}

// halved is a column as two abreast.
func halved(of atlas.Column) (left, right atlas.Column) {
	const between = 50
	of.Room = (of.Room - between) / 2
	left, right = of, of
	right.X += of.Room + between
	return left, right
}

// explained draws the formulas, what their letters stand for, what is taken for granted and what
// the page leaves out.
func (s *sheet) explained(of application.Explained, at layout.Told) {
	const toFormula, toLetters, toWords, after = 10, -4, 44, 12
	beside := at.Column
	if at.Halves {
		at.Column, beside = halved(at.Column)
	}
	x, y := at.X, at.TitleY
	s.Label("Formula", image.Pt(x, y), at.Room, namePx, canvas.SansBold, canvas.Start)
	y += at.Px + toFormula
	for i, f := range of.Formulas {
		if wide := s.WidthOf(f, at.Px, canvas.Sans); i > 0 && x+wide > at.X+at.Room {
			x, y = at.X, y+at.Px+underPiece
		}
		x = s.Label(f, image.Pt(x, y), at.Room, at.Px, canvas.Sans, canvas.Start) + pieceApart
	}
	y += at.Px + underPiece + toLetters
	y = s.passage(of.Letters, image.Pt(at.X, y), at.Room) + after
	lowest := 0
	if at.Halves {
		lowest, y = y, at.TitleY
	}
	for _, part := range []struct{ name, words string }{{"Taken for granted", of.Granted}, {"What it leaves out", of.Leaves}} {
		s.Label(part.name, image.Pt(beside.X, y), beside.Room, namePx, canvas.SansBold, canvas.Start)
		y = s.passage(part.words, image.Pt(beside.X, y+toWords), beside.Room) + after
	}
	if last := max(y, lowest) - after - toldStep; last > s.g.End() {
		s.Cut = append(s.Cut, fmt.Sprintf("the end of what stands behind it, at %d of %d", last, s.g.End()))
	}
}

// passage draws whole sentences; it answers the baseline after them.
func (s *sheet) passage(words string, at image.Point, room int) int {
	const most = 8
	return s.Para(words, at, room, most, toldPx, toldStep)
}

// drawing is a box with an edge that something is drawn in.
func (s *sheet) drawing(r image.Rectangle) { s.Card(r) }

// polar is a place so far from another at an angle in degrees, 0 to the right and 90 straight up.
func polar(at [2]float64, long, angle float64) [2]float64 {
	return [2]float64{at[0] + long*cosine(angle), at[1] - long*sine(angle)}
}

// arc is part of a circle from one angle to another.
func arc(at [2]float64, round, from, to float64) (out points) {
	const many = 40
	for i := range many + 1 {
		out = append(out, polar(at, round, from+(to-from)*float64(i)/many))
	}
	return out
}

func (s *sheet) stroke(of points, width float64) { screens.Strokes(s.Canvas, theme.Black, width, of) }

// tagged is a letter in a ring.
func (s *sheet) tagged(at [2]float64, letter string) {
	const round, edge, px, down = 27, 4, 36, 13
	s.Disc(at[0], at[1], round+edge/2, theme.Black)
	s.Disc(at[0], at[1], round-edge/2, theme.White)
	s.Say(letter, image.Pt(int(at[0]), int(at[1])+down), px, canvas.SansBold, theme.Black, canvas.Middle)
}
