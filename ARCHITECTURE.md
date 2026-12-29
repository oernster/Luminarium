# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-10 | A sentence stands unchanged with its source beside it | `TestTheWordsAreClean` in `internal/infrastructure/sources`; `cmd/packluminarium` against the sources themselves |
| I-11 | What is no original says so; whatever is said to be photographed is | `TestWhatIsBuiltIn` and the tests of clean data in `internal/infrastructure/packed` |
| I-12 | The laboratory's formulas agree with values worked out apart from the app | the tests of `internal/domain/laboratory` |
| I-13 | A photograph that is not the one recorded stops the packing of a release | `TestEachPartFindsItsFault` in `cmd/packluminarium`; `TestTheFilesOfThePhotographs` in the shared `infrastructure/sources` |

## 2. Layers

```
internal/domain/
  kinds                     the light sources and the displays with their families
  mechanisms                the mechanisms; the surfaces, the lines and the names of every stage
  pixels                    the layouts of pixels
  spectrum                  the axis, the bands, whose borders are whose, the hues eyes see
  lasers                    the masers and the lasers; what is said of harm
  collection                the objects and the families they are chosen by
  moments                   the moments by part of the world and by sort of event; the stories
  people                    the lives, the institutions and their portraits
  science                   the principles by group; the figures with their conditions
  optics                    the optical components; the detectors with the bands they serve
  laboratory                every formula, with the limits of each setting
internal/application        what the app does: Desk (the page of each subject and every word
                            it shows) over the shared desk; files for each subject
internal/infrastructure/
  packed                    the data and photographs built in and the reading of them
  sources                   what is quoted of each source and the credits
internal/ui/
  theme                     what each pure hue is used for, beside the shared hues
  layout                    where everything sits in each layout
  paint                     the app's own pages, on the shared painter
  app                       those pages in the shared run loop: what each tap does
  shot                      one of each screen in both layouts
cmd/luminarium              the composition root
cmd/packluminarium          holds the data to its published sources; makes the photographs
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists are kept in `packed/data`. `cmd/packluminarium` holds every sentence in them to its source, at
the version recorded beside it; it makes the photographs and SOURCES.md. The app reads what is built in
once, at its start; `packed.Load` refuses data that points at something Luminarium does not hold.

### 3.2 A subject

Light sources and Displays are two subjects over one list. In every layer the pages stand in files of
their group's name: `kinds`, `pixels`, `spectrum`, `lasers`, `collection`, `object`, `timeline`,
`people`, `science`, `optics`, `detectors`, `laboratory` and `matrix`. What joins them is `application/desk.go`,
`application/page.go`, `application/see.go` (the ways from one subject into another),
`layout/layout.go`, `paint/acts.go`, `paint/front.go` and `app/app.go`.

### 3.3 A mechanism in stages

`packed/data/geometry` holds each stage of a mechanism as surfaces, lines and names, already where they
are. Nothing is worked out on the tablet. `paint/stage.go` draws any of them, each surface in its colour
and in a pattern of its own. A mechanism with no such file shows its words alone; so
does one whose stages no source has a sentence for.

### 3.4 A component or a detector

Its words are data; its drawing is code. `paint/optics_sketch.go` and `paint/detectors.go` hold a drawing under
the name of each, with the same one small on the list and large on its page. The key under it is data, which
`packed.Load` asks for. The orders of the grating are worked out by `domain/laboratory`.

### 3.5 Things side by side

`application/beside.go` keeps up to three things side by side: which stand there, what is asked of them and
what there is to pick from. The objects and the kinds of display are its two users, each with its own rows;
`paint/beside.go` and `ui/app/beside.go` draw them and answer their taps in the same way. A kind is shown by
the last stage of its drawing, else by its photograph; one with neither has no picture and no box for one.

### 3.6 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. A subject's acts are numbered in a block of its own (`paint/acts.go`), by which a
tap finds its way to the subject.

### 3.7 What is kept

| File | Holds |
|---|---|
| `~/.config/luminarium/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/luminarium/experiments.json` | the settings of the experiments, the matrix drawn on it included |
| `~/.config/luminarium/notes/` | one file for each thing written about |
| `~/.cache/luminarium/articles/` | one file an article, with an index |
| `~/.cache/luminarium/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/cited`, `application/credits` | the words and pictures of others with who made them |
| `domain/dates`, `infrastructure/clock` | the day and which object has its turn on it |
| `infrastructure/sources`, `photographs`, `answers`, `pace` | holding the data to its sources and making the photographs |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop`, `ui/atlas/shots` | all that every such app has: bookmarks, notes, moves, the head and foot of a page, the lists, the line of time, the choices, the search, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/atlaskit`, `archtest` | golden images, the fake screen, an app under test, the guards |
| `domain/cutaway`, `domain/outlines` | the drawings in stages and the layouts of pixels |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| The frame of the app | the shared one | a copy of it | one fix reaches every app |
| The page kept in a bookmark | a struct with a part for each subject | a page type for each | a bookmark is plain JSON; a subject adds fields to its own part alone |
| How a mechanism moves | stages, one tap apart | animation | the panel cannot show one |
| Its shapes | outlines made beforehand | outlines worked out on the tablet | each stage was tested part against part before it was built in |
| What tells two surfaces apart | a pattern and a colour | a colour alone | colour alone tells nothing to some eyes and little on this panel |
| A mechanism not set out in stages | its words alone | a still drawing nobody has compared | a wrong drawing teaches whatever is written under it |
| The detectors of a band | read from the detectors | sentences on the band's page | one list, so the two pages cannot disagree |
| Kinds of display side by side | as they were picked | sorted by a figure | the sources measure different things under different conditions |
| The two branches of the kinds | one list, one set of pages | a list for each | a laser and an OLED panel are told in the same way |
| The counts on the front page | counted from the data | written down | a kind left out would make them wrong |
| Somebody without a usable portrait | words that say so | a likeness of doubtful standing | a picture of somebody else is a wrong statement |
| Borders of the bands | each source's own, side by side | one set chosen here | the sources do not agree |
| The settings of the experiments | a file of their own | the bookmarks' file | a drawing on the matrix outlives the app's run, whatever page it was left on |
| The laboratory's starting values | set as the desk opens | zeros in a new bookmark | a photon of no wavelength has no answer |

What each of these choices gains and costs, with those about the subject itself, is in
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md).

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
