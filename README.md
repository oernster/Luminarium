# Luminarium

![The front page in landscape: the object of the day beside the eleven subjects](docs/luminarium-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/luminarium-front-portrait.png).*

A gallery of light for the reMarkable Paper Pro: how it is made, from the oil lamp to the laser, with
how displays make their pictures. Its words, records and photographs are built in, so they need no network.
A full Wikipedia article needs Wi-Fi the first time you open it.

> **Commercial licences available.** Luminarium is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the museums' and
> Wikipedia's words and the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
wonders how a lamp glows, what a laser does that a lamp does not or how a screen makes its colours.

## Who it is not for

- An unmodified tablet.
- Anyone who wants to build, open or point a laser, a high voltage lamp or a source of radiation.
- Anyone who wants a limit of safe exposure: the app says that such limits exist but gives none.
- Anyone who wants to choose a lamp to buy, light a room or calibrate a display.
- Anyone who wants to judge a colour or a brightness: this panel shows neither as it is.

## What it does

- **Light sources:** 59 kinds in 11 families, from the flame to the maser, with cold light and light
  in nature.
- **Displays:** 39 kinds in 8 families by how the picture reaches the eye. A liquid crystal display
  lit by LEDs is not called an LED display. Eight layouts of pixels, each part told by its letter. Put two
  or three kinds side by side: what no source gives is "not known" and none is called the best.
- **Mechanisms:** 32 of them. Fourteen are drawn stage by stage: tap from one to the next.
- **Spectrum:** 8 bands on one axis, the visible part at its true width. Where sources put the
  borders in different places, each is shown with who says so.
- **Masers and lasers:** 18 families. What a wavelength no source gives is said to be not known.
- **Collection:** 207 objects from open museum collections and Wikimedia Commons, each with its
  photograph. Choose them by family, part of the world, century, museum or kind; put two or three side
  by side. What is a model or no museum's piece says so.
- **Timeline:** 110 moments, with four stories to follow: the light nobody sees, the maser before the
  laser, the electric lamp and the displays.
- **People:** 45 lives and 10 institutions. No one of them is called the only inventor of what many made.
- **Science:** 50 principles, 23 of them formulas.
- **Optics:** 24 parts that bend, split, sort or steer light, from the lens to the metasurface, each with a
  drawing, what it is made of, what it does and its limit.
- **Detectors:** 20 of them, from the photographic plate to the counter of single photons, each drawn step by
  step with the bands it serves. One page tells a reading, a finished picture and false colour apart.
- **Laboratory:** a photon, a glowing body, a ray at a border with a prism, a matrix of coloured LEDs,
  light on a surface, the size of a display, one slit and two, a pair of polarisers, an optical fibre, the
  colour of an LED and the modes of a resonator. Set the figures and see the answer.
- **Object of the day** on the front page.
- **Find** any of them by name, accents or not.
- **Notes by hand** about any one of them.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Worked out, Schematic or Made up. What no source gives is
written "not known". A figure of a lamp keeps the conditions its source gives. The objects are what open
collections hold, so they do not stand for the whole world. The laboratory is of ideal bodies, lamps,
panels, slits, polarisers, fibres, diodes and resonators.

It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Objects and their photographs | the open collections of [The Metropolitan Museum of Art](https://www.metmuseum.org/art/collection), the [Smithsonian](https://www.si.edu/openaccess), the [Rijksmuseum](https://www.rijksmuseum.nl/en), the [Cleveland Museum of Art](https://www.clevelandart.org/open-access) and the [J. Paul Getty Museum](https://www.getty.edu/projects/open-content-program/); [Wikimedia Commons](https://commons.wikimedia.org). [SOURCES.md](SOURCES.md) names each maker |
| Kinds, mechanisms, bands, lasers, moments, people, principles, optics and detectors | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; NASA; the US Department of Energy; the Encyclopaedia Britannica of 1911 |
| Polarisers and the fibre | the National Bureau of Standards and the US Navy |
| Figures of lamps and displays | the US Department of Energy, ENERGY STAR, the National Bureau of Standards, Optica and Wikipedia |
| Glasses of the prism | [refractiveindex.info](https://refractiveindex.info) |
| The LED board | the driver [Pimoroni](https://github.com/pimoroni/pimoroni-pico) publishes |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/Luminarium/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick Luminarium and press Install.
4. Open AppLoad on the tablet and start Luminarium.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/Luminarium.git
Set-Location Luminarium
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/Luminarium.git
cd Luminarium
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

Luminarium takes about 47 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

Luminarium is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to Luminarium" width="120"></a>

## Licence

© Oliver Ernster. Luminarium's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The words, the records and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.
