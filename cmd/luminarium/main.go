// Command luminarium is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"image"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/clock"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium"
	"luminarium/internal/application"
	"luminarium/internal/infrastructure/packed"
	"luminarium/internal/ui/app"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/paint"
)

const (
	appName         = "luminarium"
	stateFile       = "state.json"
	experimentsFile = "experiments.json"
	notesDir        = "notes"
	// stateFormat versions the state file and that of the experiments.
	stateFormat = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	// The window keeps the portrait size, the panel's own shape (FR-008).
	session, ok := launch.Start(appName, luminarium.Version, image.Pt(layout.Portrait.Width, layout.Portrait.Height))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: luminarium.Manifest, Logo: luminarium.Logo, Subtitle: application.Subtitle, Version: luminarium.Version,
		Licence: luminarium.Licence, Address: luminarium.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}

	all, err := packed.Load()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	pictures := atlas.Pictures{Read: packed.Picture, Log: log}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Tablet: loop.Tablet{
			Stock: shelf.Open(session.Cache, luminarium.Agent(), log), Has: atlas.Has(fonts), Log: log, Screen: session.Screen,
			After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
		},
		Desk: application.Open(application.Sources(all), application.Own{Today: clock.Today, Experiments: statefile.New[application.LaboratoryAt](filepath.Join(session.Config, experimentsFile), stateFormat)},
			statefile.New[worded.State[application.Page]](filepath.Join(session.Config, stateFile), stateFormat),
			notebooks.In(filepath.Join(session.Config, notesDir), log), log),
		Painters: loop.Painters[app.Painter]{
			Landscape: paint.New(layout.Landscape, fonts, info.About).Showing(pictures), Portrait: paint.New(layout.Portrait, fonts, info.About).Showing(pictures),
		},
	}).Run(ctx)
	return 0
}
