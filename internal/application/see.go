package application

import "luminarium/internal/domain/kinds"

// The pages one subject leads to in another. Each ID is one that is built in. What was chosen or
// left elsewhere stays.

// SeeFamily shows a family of kinds, SeeKind a kind and SeeMechanism how some of them work, at
// the first of its stages, each in the subject of its branch.
func (d *Desk) SeeFamily(id string) {
	at := d.goBranch(d.Kinds.Families.One(id).Branch)
	at.View, at.Family = OneFamily, id
}

func (d *Desk) SeeKind(id string) {
	at := d.goBranch(d.Kinds.BranchOf(id))
	at.View, at.Kind = OneKind, id
}

func (d *Desk) SeeMechanism(id string) {
	b := kinds.Sources
	if d.Mechanisms.One(id).Display {
		b = kinds.Displays
	}
	at := d.goBranch(b)
	at.View, at.Mechanism, at.Stage = OneMechanism, id, 0
}

// goBranch goes to the subject of a branch and answers where the reader is in it.
func (d *Desk) goBranch(b kinds.Branch) *KindsAt {
	d.page.Subject = subjectOf(b)
	return d.page.kindsAt(b)
}

// SeeBand shows a band of the spectrum; SeeLaser a family of masers or lasers.
func (d *Desk) SeeBand(id string) {
	d.page.Subject, d.page.Spectrum.View, d.page.Spectrum.Band = Spectrum, OneBand, id
}

func (d *Desk) SeeLaser(id string) {
	d.page.Subject, d.page.Lasers = Lasers, LasersAt{View: OneLaser, Laser: id}
}

// SeeOptic shows an optical component; SeeDetector a detector; SeeWhatIsGiven the page that tells a
// reading from a picture.
func (d *Desk) SeeOptic(id string) {
	d.page.Subject, d.page.Optics = Optics, OpticsAt{View: OneOptic, Part: id}
}

func (d *Desk) SeeDetector(id string) {
	d.page.Subject, d.page.Detectors = Detectors, DetectorsAt{View: OneDetector, Detector: id}
}

func (d *Desk) SeeWhatIsGiven() { d.page.Subject, d.page.Detectors.View = Detectors, WhatIsGiven }

// SeeObject shows an object's page; SeeObjectsOf the objects of a family or of a kind, chosen
// alone.
func (d *Desk) SeeObject(id string) {
	d.page.Subject, d.page.Collection.View, d.page.Collection.Object = Collection, OneObject, id
}

func (d *Desk) SeeObjectsOf(c Choice) {
	d.page.Subject, d.page.Collection.View, d.page.Collection.Choice = Collection, AllObjects, c
}

// SeeMoment shows a moment's page; SeeStory a story at one of its moments.
func (d *Desk) SeeMoment(id string) {
	d.page.Subject, d.page.Timeline.View, d.page.Timeline.Moment = Timeline, OneMoment, id
}

func (d *Desk) SeeStory(id string, step int) {
	at := &d.page.Timeline
	d.page.Subject, at.View, at.Story, at.Step = Timeline, OneStory, id, step
}

// SeePerson shows the page of a person or an institution.
func (d *Desk) SeePerson(id string) {
	d.page.Subject, d.page.People = People, PeopleAt{View: OnePerson, Person: id}
}

// SeePrinciple shows a principle's page.
func (d *Desk) SeePrinciple(id string) {
	d.page.Subject, d.page.Science = Science, ScienceAt{View: OnePrinciple, Principle: id}
}

// SeeExperiment shows an experiment as it was left (FR-009).
func (d *Desk) SeeExperiment(v LaboratoryView) {
	d.page.Subject, d.page.Laboratory.View = Laboratory, v
}

// SeeOnward follows the button of an experiment to another subject, where it has one.
func (d *Desk) SeeOnward() {
	if see := ofLaboratories[d.page.Laboratory.View].onward.see; see != nil {
		see(d)
	}
}

// Experiment is the page of the one that a principle names; false for none.
func Experiment(id string) (LaboratoryView, bool) {
	for _, e := range experiments {
		if e.id == id {
			return e.view, true
		}
	}
	return AllExperiments, false
}
