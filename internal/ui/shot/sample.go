package shot

import (
	"time"

	"remarkablepro-common/domain/dates"

	"luminarium/internal/application"
)

// nothing keeps no experiment.
type nothing struct{}

func (nothing) Read() (application.LaboratoryAt, error) { return application.LaboratoryAt{}, nil }
func (nothing) Write(application.LaboratoryAt) error    { return nil }

// Sample is the day of the pictures of the screens: the one whose object the approved drawings
// show.
func Sample() application.Own {
	return application.Own{Today: func() dates.Date { return dates.Date{Year: 2026, Month: time.December, Day: 13} }, Experiments: nothing{}}
}
