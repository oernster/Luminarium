// Package packed holds the data built into the app. The files in data are the lists kept by
// hand; cmd/packluminarium holds each to the published sources and makes the photographs
// (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"path"

	"remarkablepro-common/infrastructure/photographs"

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

// The files, then the folders of the drawings and the photographs, where each is kept by the ID of
// what it is of.
const (
	FamiliesFile   = "families.json"
	KindsFile      = "kinds.json"
	GroupsFile     = "groups.json" // the families of the objects
	ObjectsFile    = "objects.json"
	MechanismsFile = "mechanisms.json"
	PixelsFile     = "pixels.json"
	BandsFile      = "bands.json"
	BordersFile    = "borders.json"
	HuesFile       = "hues.json"
	LasersFile     = "lasers.json"
	TalkFile       = "talk.json" // what is told of all the lasers
	MomentsFile    = "moments.json"
	StoriesFile    = "stories.json"
	PeopleFile     = "people.json"
	PrinciplesFile = "principles.json"
	FiguresFile    = "figures.json"
	GlassesFile    = "glasses.json"
	OpticsFile     = "optics.json"
	DetectorsFile  = "detectors.json"
	GivenFile      = "given.json" // what is said of what the detectors give
	Geometry       = "geometry"
	Photographs    = "photographs"

	under  = "data"
	ending = ".json"
)

// Lists are the files of which each holds one list.
var Lists = []string{
	FamiliesFile, KindsFile, GroupsFile, ObjectsFile, MechanismsFile, PixelsFile, BandsFile, BordersFile, HuesFile, LasersFile, TalkFile, MomentsFile, StoriesFile, PeopleFile, PrinciplesFile, FiguresFile, GlassesFile, OpticsFile, DetectorsFile, GivenFile,
}

//go:embed data
var files embed.FS

// ErrData is data that is not that of this app.
var ErrData = errors.New("not the data of Luminarium")

// Experiments are the IDs of those of the laboratory, in the order they are listed.
var Experiments = []string{"photon", "body", "refraction", "matrix", "surface", "size", "slits", "polarisers", "fibre", "led", "resonator"}

// All is everything built in but the photographs.
type All struct {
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

// lists are what the files hold.
type lists struct {
	families   []kinds.Family
	kinds      []kinds.Kind
	groups     []collection.Family
	objects    []collection.Object
	mechanisms []mechanisms.Mechanism
	pixels     []pixels.Layout
	bands      []spectrum.Band
	borders    []spectrum.Borders
	hues       []spectrum.Hue
	lasers     []lasers.Family
	talk       []lasers.Talk
	moments    []moments.Moment
	stories    []moments.Story
	people     []people.Person
	principles []science.Principle
	figures    []science.Figure
	glasses    []laboratory.Glass
	optics     []optics.Part
	detectors  []optics.Detector
	given      []optics.Saying
	drawings   map[string][]mechanisms.Stage
}

// Load reads what is built in. A failure is a build defect, since the files are part of the
// binary.
func Load() (All, error) {
	in, err := fs.Sub(files, under)
	if err != nil {
		return All{}, err
	}
	return Read(in)
}

// Read reads the data in a folder. Whatever names another thing has to name one that is there.
func Read(in fs.FS) (All, error) {
	l := lists{drawings: map[string][]mechanisms.Stage{}}
	var wrong error
	for i, into := range []any{
		&l.families, &l.kinds, &l.groups, &l.objects, &l.mechanisms, &l.pixels, &l.bands, &l.borders, &l.hues, &l.lasers, &l.talk, &l.moments, &l.stories, &l.people, &l.principles, &l.figures, &l.glasses, &l.optics, &l.detectors, &l.given,
	} {
		wrong = errors.Join(wrong, read(in, Lists[i], into))
	}
	for _, m := range l.mechanisms {
		if m.Stages > 0 {
			var drawn []mechanisms.Stage
			wrong = errors.Join(wrong, read(in, path.Join(Geometry, m.ID+ending), &drawn))
			l.drawings[m.ID] = drawn
		}
	}
	if wrong != nil {
		return All{}, wrong
	}
	if err := l.check(); err != nil {
		return All{}, err
	}
	return All{
		Kinds: kinds.New(l.families, l.kinds), Collection: collection.New(l.groups, l.objects), Mechanisms: mechanisms.New(l.mechanisms, l.drawings), Pixels: pixels.New(l.pixels),
		Spectrum: spectrum.New(l.bands, l.borders, l.hues), Lasers: lasers.New(l.lasers, l.talk), Moments: moments.New(l.moments, l.stories), People: people.New(l.people),
		Science: science.New(l.principles, l.figures), Glasses: l.glasses, Optics: optics.New(l.optics), Detectors: optics.NewDetectors(l.detectors, l.given),
	}, nil
}

// read takes no field that the app does not know: one misspelt would be lost without a word.
func read(in fs.FS, name string, into any) error {
	f, err := in.Open(name)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrData, err)
	}
	defer f.Close()
	from := json.NewDecoder(f)
	from.DisallowUnknownFields()
	if err := from.Decode(into); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrData, name, err)
	}
	return nil
}

// Picture is a photograph by its key, the ID of an object or what a kind or a person says it is, whole for its page or small for a list.
func Picture(key string, small bool) (image.Image, error) {
	in, err := fs.Sub(files, path.Join(under, Photographs))
	if err != nil {
		return nil, err
	}
	return photographs.Read(in, key, small)
}
