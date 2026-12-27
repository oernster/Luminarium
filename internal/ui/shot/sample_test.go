package shot

import (
	"testing"

	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas/shots"

	"luminarium/internal/application"
	kit "luminarium/testkit"
)

// The day of the pictures is one whose object the approved drawings show.
func TestTheDayOfThePictures(t *testing.T) {
	t.Parallel()
	d := application.Open(kit.Sources(), Sample(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, &testkit.Log{})
	if got := d.TheFront().Day.ID; got != shown {
		t.Errorf("%s is drawn, not %s", got, shown)
	}
}
