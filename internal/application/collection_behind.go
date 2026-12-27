package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
)

// collectedOn is the day the sources of the collection, the timeline and the people were read.
const collectedOn = "Everything here was read on 26 December 2026."

// Behind names every source of the subject and says what the records leave out (FR-004). A museum
// shown by an English name has its own here (FR-018).
func (t collectionTopic) Behind() (heading string, words []string) {
	of := t.Desk.Collection
	var told []cited.Words
	var museums, licences, records []string
	once := func(in []string, name string) []string {
		if name == "" || slices.Contains(in, name) {
			return in
		}
		return append(in, name)
	}
	undated, nowhere, kindless, regionless := 0, 0, 0, 0
	for _, o := range of.Objects.All() {
		for count, is := range map[*int]bool{&undated: !o.Dated, &nowhere: o.Museum == "", &kindless: o.Kind == "", &regionless: o.Region == ""} {
			if is {
				*count++
			}
		}
		if o.Words != nil {
			told = append(told, *o.Words)
		}
		name := o.Museum
		if o.Own != "" {
			name += " (" + o.Own + ")"
		}
		museums, records = once(museums, name), once(records, o.Record)
		if o.Picture != nil {
			licences = once(licences, o.Picture.Licence)
		}
	}
	slices.Sort(museums)
	return Collection.String(), []string{
		fmt.Sprintf("The name, maker, date, place, materials and size of each of the %d objects are as its record has them. A day that a record writes in figures is put in words. What a record leaves out is said to be not known. The records are open under these licences: %s.", len(of.Objects.All()), strings.Join(records, ", ")),
		fmt.Sprintf("The museums, each by an English name with its own in brackets: %s. For %d objects the museum is not known or there is none.", strings.Join(museums, "; "), nowhere),
		fmt.Sprintf("The %d families, the parts of the world and the kind each object is put under were set for this app from what the records say. The record of %d does not tell the kind; for %d the part of the world is not known.", len(of.Families.All()), kindless, regionless),
		fmt.Sprintf("Objects stand by the first year their date gives; one dated by a century stands within the part it names. %d have no date in their record and stand last.", undated),
		"The words told of an object are whole sentences of its museum or of whoever published its photograph: " + credits.Line(told) + ".",
		"Each photograph is credited on its object's page. Their licences: " + strings.Join(licences, ", ") + ".",
		collectedOn,
	}
}
