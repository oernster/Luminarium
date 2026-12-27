package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// lasersPainter draws the pages of the masers and lasers.
type lasersPainter interface {
	Lasers(h worded.Head, of application.LasersPage, says string) atlas.Drawn
}

func (a *pages) lasers(p Painter, says string) atlas.Drawn {
	return p.Lasers(a.desk.Head(), a.desk.TheLasers(), says)
}

// lasersTap answers a tap on one of them.
func (a *pages) lasersTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.LasersSee:
		a.desk.SeeLaserTile(s.At)
	case paint.LasersStory:
		a.desk.SeeLaserStory()
	case paint.LasersPrinciple:
		a.desk.SeeStimulated()
	case paint.LasersRuby:
		a.desk.SeeRuby()
	case paint.LasersFollow:
		a.desk.FollowLaser(s.At)
	case paint.LasersWorks:
		a.desk.SeeLaserWorks()
	}
}
