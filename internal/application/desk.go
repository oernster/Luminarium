// Package application is what the app shows and how it answers the reader: the page showing,
// where each subject was left and the words and figures of each page, ready to be drawn. The
// bookmarks, the notes and the search are the shared desk's.
package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"

	"luminarium/internal/domain/collection"
	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/lasers"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/moments"
	"luminarium/internal/domain/optics"
	"luminarium/internal/domain/people"
	"luminarium/internal/domain/pixels"
	"luminarium/internal/domain/science"
	"luminarium/internal/domain/spectrum"
)

// Sources are what the pages show.
type Sources struct {
	Kinds      *kinds.List
	Collection *collection.List
	Mechanisms *mechanisms.List
	Pixels     *pixels.List
	Spectrum   *spectrum.List
	Lasers     *lasers.List
	Moments    *moments.List
	People     *people.List
	Science    *science.List
	Glasses    []laboratory.Glass
	Optics     *optics.List
	Detectors  *optics.Detectors
}

// Experiments keeps the settings of the experiments, with what is drawn on the matrix, over a
// restart (FR-081).
type Experiments interface {
	// Read is what was kept; the zero one when there is nothing.
	Read() (LaboratoryAt, error)
	Write(LaboratoryAt) error
}

// Own is what the app asks of the tablet itself. Today is the day by its clock.
type Own struct {
	Today       func() dates.Date
	Experiments Experiments
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	*atlas.Desk[Subject, Page]
	page Page
	own  Own
	log  logging.Logger
}

// Open is the desk on the front page with each subject as it first shows (FR-009), the experiments
// as they were left and the bookmarks. A state that cannot be read is logged and leaves none of
// it.
func Open(from Sources, own Own, store atlas.Store[Page], books atlas.Notebooks, log logging.Logger) *Desk {
	d := &Desk{Sources: from, own: own, log: log}
	d.Desk = atlas.Open(atlas.Seam[Subject, Page]{
		Page: &d.page, Subjects: Subjects, Topic: d.topic, NotFor: notFor,
		On: func(p Page) atlas.Topic[Page] { return d.on(p).topic(p.Subject) },
	}, store, books, log)
	d.takeUp()
	return d
}

// on is a desk of the same data showing p. It has nothing of the shared desk, which shows the
// page of the first.
func (d *Desk) on(p Page) *Desk {
	at := *d
	at.Desk, at.page = nil, p
	return &at
}

// topic is a subject as the shared desk uses it; nil for the front page.
func (d *Desk) topic(s Subject) atlas.Topic[Page] {
	rest := ofSubject{Desk: d, of: s}
	switch s {
	case Light, Displays:
		if d.OnPixels() {
			return pixelsTopic{kindsTopic{rest}}
		}
		return kindsTopic{rest}
	case Spectrum:
		return spectrumTopic{rest}
	case Lasers:
		return lasersTopic{rest}
	case Optics:
		return opticsTopic{rest}
	case Detectors:
		return detectorsTopic{rest}
	case Collection:
		if d.OnAnObject() {
			return objectTopic{collectionTopic{rest}}
		}
		return collectionTopic{rest}
	case Timeline:
		return timelineTopic{rest}
	case People:
		return peopleTopic{rest}
	case Science:
		return scienceTopic{rest}
	case Laboratory:
		if d.OnTheMatrix() {
			return matrixTopic{laboratoryTopic{rest}}
		}
		return laboratoryTopic{rest}
	}
	return nil
}

// ofSubject answers for a subject what its own topic does not.
type ofSubject struct {
	atlas.Bare
	*Desk
	of Subject
}
