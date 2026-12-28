# Luminarium: Requirements

Written on 2026-12-26 from the user's plan of the same day. The drawings of phase 1, 34 pages in
both layouts, were approved on 2026-12-27; so were the 13 of phase 2. The ten of phase 3 were approved on
2026-12-28.

## 1. Introduction

### 1.1 Purpose

A gallery of light for the reMarkable Paper Pro. It lets the reader go from a lamp in a museum to the
kind of lamp it is, to the way it gives light, to the people behind it and to the light nobody sees;
displays are a branch of their own and a laboratory lets the reader work the figures. Each statement
says who makes it. Everything but the full articles is built in, so it needs no network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Three phases. **All are in scope.** Each phase ends in a release; work on the next one starts
after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | Light sources, Displays, Spectrum, Masers and lasers, Collection, Timeline with its four stories, People, Science, Laboratory (photons, glowing bodies, refraction with the prism, the RGB matrix, light on a surface, the size of a display), handwritten notes, an object of the day |
| 2 | 1.1.0 | Optics and detectors; Laboratory: slits, polarisers, optical fibre |
| 3 | 1.2.0 | Laboratory: band gap and the colour of an LED, modes of a resonator; kinds of display side by side |

Won't this time:

- Newer data by download: newer data comes with a new version of the app.
- A list of what was read lately: Bookmarks serve that.
- Links to InkMatter, InkGem or Chronarium: none of them has to be there.

Out of scope (decided, not deferred):

- Driving a real lamp, laser or LED board; writing to its firmware.
- How to build, open, align or point a laser, a high voltage lamp or a source of radiation.
- A limit of safe exposure: Luminarium says that such limits exist and who sets them.
- Planning the light of a real room; calibrating or judging a real display.
- Prices, shops and which product to buy.
- Text written or summarised by AI.
- Animation, flashing, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the app, with a tile of its own on the front page |
| Label | What stands behind what is showing: Sources (words and figures of a named source), Measured (values a named laboratory published), Worked out (the app's own arithmetic), Schematic (a drawing that explains, not to scale) or Made up (numbers of no real reading, on the page that tells what a detector gives) |
| Object | One thing with a photograph and a record of its own: most are held by a museum, the others are marked as not a museum piece |
| Mark | The words that say a photograph is of no ordinary original: Not a museum piece, Patent model, Tomb model, Experimental model, Prototype, Mock-up, Modern craft, Modern make or Replica |
| Kind | A kind of light source or of display, such as the Nixie tube. It is never an object |
| Family | The kinds that give light in the same way; for displays those that make a picture in the same way |
| Replica | An object made later to be like another; always called one |
| Moment | One dated event: an experiment, a publication, a patent filed, a patent granted, a demonstration, a making, a sale, an award, a founding, an adoption, a ruling or a proposal |
| Story | Moments told in order, one leading to the next |
| Stage | One of the positions a mechanism passes through, in order |
| Band | A part of the electromagnetic spectrum with a name. Its ends are a convention |
| Vacuum wavelength | The wavelength in empty space. The app means this one unless it says otherwise |
| Luminous efficacy | Lumens for each watt of electricity (lm/W). It is not an efficiency |
| Radiant efficiency | Watts of light for each watt of electricity |
| Lamp, fitting | The lamp gives the light; the fitting holds it and keeps some of it |
| Duty | The share of the time a lamp of a matrix is lit |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- CODATA 2022 values of the constants: <https://physics.nist.gov/cuu/Constants/>
- CIE 1931 colour matching functions, 2 degree observer: <https://doi.org/10.25039/CIE.DS.xvudnb9b>
- National Bureau of Standards, Technical Note 910-8 (radiation of a black body)
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- Chronarium: REQUIREMENTS.md, the nearest app in shape
- WildFolio: REQUIREMENTS.md (notebook), InkMatter: REQUIREMENTS.md (figures worked by the app)
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside InkBoard, Inkquirer, CurioVault, InkEpoch, WildFolio, InkCosmos,
InkMatter, InkGem, InkFromage, Chronarium and Scribarium, sharing their code through the
`reMarkablePro-common` module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one
1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a rotation code on connecting
and on every turn. The marker's own device gives position, pressure and tilt, as WildFolio's
notebook reads them.

The sources, measured on a computer on 2026-12-26:

| Source | What it gives | Measured |
|---|---|---|
| Open museum collections and Wikimedia Commons | Objects with their record and a photograph | 210 objects: 163 of 44 named museums and collections, 47 with none named; 63 carry a mark |
| Wikipedia, patents | Moments, people, kinds | 110 moments in 4 stories; 45 people and 10 institutions; 59 kinds of light source in 11 families and 39 kinds of display in 8 |
| Wikipedia | How lamps and displays work | 32 mechanisms in 325 sentences |
| Drawings set out for this app | Mechanisms stage by stage; the layouts of pixels | 15 drawings in 64 stages, each checked for parts that lie over one another; 8 layouts |
| Wikipedia, NASA | The bands of the spectrum | 8 |
| Wikipedia | Masers and lasers | 18 families |
| The same | Principles | 50, of which 23 formulas |
| US Department of Energy, ENERGY STAR, National Bureau of Standards | Figures of lamps, fittings and displays | 89, each with the conditions its source gives |
| CODATA, CIE, makers' data of glasses | The laboratory | 11 experiments worked in 60 digits, each in two ways |
| The driver Pimoroni publishes for its board | What the 53 × 11 board does | Read in the code; no board was measured |

The counts are those of the research. The app ships 207 of the objects: three from Wikimedia Commons are held by
the Science Museum in London, whose own licence of their pictures was not seen. It ships 92 figures.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "Luminarium";
  its folder is `/home/root/xovi/exthome/appload/luminarium`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace`
  directive to the sibling folder; a piece a second app needs moves there rather than being
  copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from
  named versions of the sources, each checked by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on,
  commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | Photographs of dark glass and lit tubes read well on the panel | The user, on the tablet | The first build shown on the tablet |
| A-2 | Changing one lamp of a 53 × 11 grid by touch is easy to aim | The user, on the tablet | The first build shown on the tablet |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is
needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
Luminarium shall show a front page with one tile for each subject in that release; a tap on a
tile opens its subject.
Acceptance: 1.0.0 shows nine tiles, 1.1.0 eleven.

**FR-002 Label of a page** (Must, phase 1)
Luminarium shall show on every subject's page the word Sources, Measured, Worked out or Schematic
for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
Luminarium shall name on every subject's page the source of its figures, words and pictures with
their licence; a photograph also names its maker or the museum that gives it.
Acceptance: inspection of the golden images.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, Luminarium shall show the subject's
sources, their versions and licences, what they leave out and the day they were read.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then Luminarium shall write "not known" in its place.
Acceptance: an object whose record names no maker shows "not known".

**FR-006 Bookmarks** (Must, phase 1)
Luminarium shall list the bookmarks, the latest first, offer "Keep this page" above them and a
cross on each that removes it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then Luminarium shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, Luminarium shall draw whatever is showing again in the
landscape layout for codes 1 and 2 and in the portrait layout for codes 0 and 3, keeping the
object, the choices, the stage, the settings of an experiment and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new
layout.

**FR-009 Start on the front page** (Must, phase 1)
When Luminarium starts, it shall show the front page. When the reader taps a subject's tile,
Luminarium shall show the page that subject opens on. Until it is closed, the choices made in
the Collection and the settings of each experiment stay as they were left.
Acceptance: set the glowing body to 4,000 K, go to the front page, open it: it is still 4,000 K.

**FR-010 Corner menu** (Must, phase 1)
Luminarium shall offer in the shared corner menu: About these figures, About, Licence, Close
Luminarium and Back.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
Luminarium shall describe each object, kind, band, laser, person, moment and principle with whole
sentences of its source, unchanged, taken from a revision or a page that is recorded.
Acceptance: a test compares every built-in sentence with its recorded source.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", Luminarium shall show the Wikipedia article of what is
showing in the shared reader (its credits at the end) and keep it with its pictures. A page with
no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then Luminarium shall say on the page whether
Wi-Fi is needed, Wikipedia is busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, Luminarium shall list the objects, kinds,
bands, lasers, people, moments and principles that match: a word of the name starting with them, of
another name it goes by, of a maker or of a museum's own number. Accents count for nothing.
Acceptance: "nixi" lists the Nixie tube; "swan" lists Joseph Swan.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then Luminarium shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one object, kind, band, laser, person, moment
or principle, Luminarium shall open the shared notebook for it; everything written is listed from
Bookmarks. A page about no one of them offers no Notes.
Acceptance: a note on an object is there after a restart; the list of objects has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then Luminarium shall say so on the notebook's page and keep the ink
on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Words in English** (Must, phase 1)
Luminarium shall show everything in English but proper names; a museum whose own name is in another language
is shown by an English one, with its own name in About these figures. Writing on an old object stays as it is. If Wikimedia's record of a drawing
in an article says that its words are in another language, then Luminarium shall leave it out.
Acceptance: no figure's words are in another language.

**FR-019 Object of the day** (Must, phase 1)
Luminarium shall show on the front page one object that has a strong photograph. It shall be the
same one all day, change at midnight by the tablet's clock and need no network.
Acceptance: the same date gives the same object on every start; none comes twice before each has
come once.

### 3.2 Phase 1: Light sources and Displays

**FR-020 The families** (Must)
Light sources shall open on its families from the flame to the maser, whose page says that it gives
microwaves and no light, with cold light and light in nature after them;
Displays shall open on its families by whether they give light, let it through, send it back or throw
it on a screen. Each family shows a photograph, its name, how it gives light or makes its picture and its
number of kinds. Where no free photograph is held, a drawing of this app marked Schematic stands in; else
the words "no photograph". A tap on a family opens its kinds.
Acceptance: the numbers equal those a test counts in the data; every kind is reached from one family.

**FR-021 One kind** (Must)
Luminarium shall show for a kind its words, a photograph where a free one is held, how it gives light or
makes its picture, its figures, its mechanism and the objects, people, moments and principles joined to
it, each of which a tap opens.
Acceptance: OLED leads to electroluminescence and to the OLED stack.

**FR-022 A kind with no object** (Must; the failure path of FR-021)
If the collection holds no object of a kind, then Luminarium shall say "no object of this kind here"; a
photograph that is of no museum's piece carries its mark on the page of the kind (FR-042).
Acceptance: a test finds either an object of the kind or those words for every kind.

**FR-023 Drawn stage by stage** (Must)
Where a mechanism was set out in stages, Luminarium shall show them one at a time under the label
Schematic, the parts numbered and named beside it or below; two arrows step to the one after and the one before, the
last leading to the first. A stage no source has a sentence for shows its title alone.
Acceptance: the twisted cell with its field off lets light out; with its full field it lets none out.

**FR-024 No stages held** (Must; the failure path of FR-023)
If a mechanism was not set out in stages, then Luminarium shall show its words with no arrows to step. A
still drawing is shown only when it was compared with a published figure or description named in the data.
Acceptance: electronic paper with several pigments shows no stages.

**FR-025 A figure keeps its conditions** (Must)
Luminarium shall show each figure as printed, with its unit, with whether it is of a lamp, a fitting, a
panel or a whole system and with the conditions its source gives.
Acceptance: no figure in lm/W is called an efficiency; a test finds the scope of every figure.

**FR-026 No figure** (Must; the failure path of FR-025)
If no free source gives a figure for a kind, then Luminarium shall write "not known"; it shall not put a
figure of another kind or a maker's claim in its place.
Acceptance: the efficacy of limelight reads "not known".

**FR-027 What gives the light** (Must)
Luminarium shall say of a liquid crystal display lit by LEDs that its light comes from behind; it shall
not call it an LED display. It shall keep quantum dots in a film apart from a QD-OLED.
Acceptance: a person reads the words of these kinds before release.

**FR-028 Layouts of pixels** (Must)
Luminarium shall draw the layouts of pixels with their parts told apart by pattern and letter as well as
by colour, each with what a source says of it; it shall say which parts of a drawing were chosen here.
Acceptance: eight layouts; in grey each part is still told by its letter.

**FR-029 Not how it looks** (Must)
Luminarium shall say on every drawing of a lit display and of light that this panel shows neither its
true colour nor its brightness.
Acceptance: inspection of the golden images.

### 3.3 Phase 1: Spectrum

**FR-030 The whole axis** (Must)
Luminarium shall draw the electromagnetic spectrum on one axis in powers of ten from 1 pm to 1 km, the
visible part at its true width, with its ends written on it and a magnified strip of the visible beside it
that says it is magnified. The words "not all there is" stand by the ends.
Acceptance: 380 to 780 nm takes 2.08% of the axis.

**FR-031 Three ways to read it** (Must)
When the reader taps the axis or steps along it, Luminarium shall show the vacuum wavelength, the
frequency and the energy of one photon at that place; the reader chooses which of the three the axis is
marked in.
Acceptance: marked in frequency the numbers grow the other way than in wavelength; the place stays.

**FR-032 The bands** (Must)
Luminarium shall show the eight bands with where each begins and ends, what gives such radiation, what
detects it and what it serves, as sources say; it leads to the people and moments joined to it.
Acceptance: Infrared leads to William Herschel.

**FR-033 Borders are a convention** (Must)
Where sources put a border in different places, Luminarium shall show each with its source.
Acceptance: the border of X-rays and gamma rays shows both ends of what the sources say; its page says that
the name may depend on where the radiation comes from. A band to which no source gives an end is drawn open there.

**FR-034 Colour of a wavelength** (Must)
Luminarium shall name the colour of a visible wavelength in words and draw the strip in the panel's pure
colours; it shall say that these are not the colours of the light.
Acceptance: 550 nm reads "green"; the borders of the names carry their source.

### 3.4 Phase 1: Masers and lasers

**FR-035 Which came first** (Must)
Masers and lasers shall open on what each word stands for and on the story of FR-046, then on the families.
Acceptance: the ammonia maser stands before the ruby laser.

**FR-036 One family** (Must)
Luminarium shall show for a family its words, what it is made of, its wavelengths as a source gives them, how
it is driven, what it serves and its place on the axis of the spectrum; it leads to its mechanism, its
people and its moments.
Acceptance: at least 15 families; one whose source gives no wavelength shows "not known".

**FR-037 Harm that is not seen** (Must)
Luminarium shall say on the pages of lasers and of radiation past the visible that light nobody sees can
still harm, that classes and limits exist and who sets them; it shall give no limit and no way to measure one.
Where every wavelength given for a laser lies outside 380 to 780 nm, its page says that light nobody sees can
harm; on every other laser's page, one of unknown wavelength included, it says that laser light can harm, seen
or not.
Acceptance: a person reads every sentence of these pages before release.

### 3.5 Phase 1: Collection

**FR-038 The objects** (Must)
Luminarium shall show objects by date, twelve to a page, each with its photograph, its name, its
date as its record gives it and its museum. A day the record writes in figures is put in words. An object
with no date comes after all that have one.
Acceptance: 207 objects on 18 pages; 1843-04-06 reads "6 April 1843".

**FR-039 Choosing** (Must)
When the reader taps Choose, Luminarium shall offer family, part of the world, century and
museum. Within one of them an object has to fit any of the choices made; between them it has to
fit all. The number that fit shows before the list is opened.
An object whose record does not tell stands under "Not known".
Acceptance: Flame and oil with Africa lists only what fits both.

**FR-040 Nothing fits** (Must; the failure path of FR-039)
If no object fits, then Luminarium shall say so, keep the choices and offer to clear them.
Acceptance: Masers and lasers with the 15th century shows the words.

**FR-041 One object** (Must)
Luminarium shall show an object's photograph whole, its maker, its date, where it was made, its
materials, its size, its museum and the museum's own number as the record gives them, its words
where a source has any and its kind, mechanism and people, each of which a tap opens. Where it was made
comes only from the museum's own record; where it was found or used is not given as the place of making.
Acceptance: every object names its museum or says "not known"; its date reads as the record's; a
maker the record doubts is shown with the record's own words of doubt; an object whose part of the world was
guessed in the research reads "not known" for where it was made.

**FR-042 A mark says so** (Must)
Where one of the marks of section 1.4 fits an object or its photograph, Luminarium shall write that mark beside
the object's name on its own page and with its photograph wherever that is shown larger than a tile of the
front page.
Acceptance: a test finds the mark for each of the 63 objects that need one and for no other.

**FR-043 Where it is now** (Must)
Luminarium shall name the museum that holds an object as the holder and shall never say that it
is on display.
Acceptance: a test finds no such words in the data.

**FR-044 Side by side** (Must)
When the reader taps Compare, Luminarium shall show two or three objects side by side in rows of
one order: date, made in, maker, family, materials, size, museum.
Acceptance: three objects in both layouts.

### 3.6 Phase 1: Timeline

**FR-045 Through time** (Must)
Luminarium shall list the moments in order, each with its date as its source writes it, what sort
of event it is and where; the reader may choose a part of the world or a sort of event.
Acceptance: "about 1500 BC" stays as it is.

**FR-046 The four stories** (Must)
Luminarium shall offer four stories, each a line of moments stepped through one at a time: the light nobody
sees, the maser before the laser, the electric lamp and the displays. Each is reached from the Timeline and
from its own subject too.
Acceptance: a test finds Herschel's infrared of 1800 before Ritter's ultraviolet of 1801 and the ammonia maser
before the ruby laser.

**FR-047 Nobody alone** (Must)
The story of the electric lamp shall name de la Rue, de Moleyns, Swan and Edison, each with what a source says
was shown, made or patented and when; it shall call none of them the only inventor. The founding of the
Edison and Swan company is a moment apart from every patent.
Acceptance: a test finds the four names and the company; a person reads the story before release.

**FR-048 Parts of the world side by side** (Must)
Luminarium shall draw above the list one line of time for each part of the world with a mark for
each moment, so that what happened at once in two places stands one above the other. The scale of
the line is written on it.
Acceptance: a tap on a line chooses that part of the world.

**FR-049 One moment** (Must)
Luminarium shall show a moment's date, place, sort, words and source; it leads to the kind, the
people and the object it is about where one is held.
Acceptance: the discovery of infrared leads to William Herschel.

**FR-050 Sources that differ** (Must)
Where two sources give a moment different dates, Luminarium shall show both, each with its source. A list
shows the date of the source its words come from and stands in the order of that date.
Acceptance: the first ammonia maser shows 1953 and 1954.

**FR-051 One sort of event is not another** (Must)
Luminarium shall show for a moment whether it was an experiment, a publication, a patent filed, a patent
granted, a demonstration, a making, a sale, an award, a founding, an adoption, a ruling or a proposal; it shall not write that
something was invented where its source says one of these.
Acceptance: a test finds the sort of every moment in its data and none left out.

### 3.7 Phase 1: People

**FR-052 The people** (Must)
Luminarium shall list the people in the order they lived, with the institutions after them.
Acceptance: at least 25 people from at least three parts of the world.

**FR-053 One person** (Must)
Luminarium shall show a person's portrait where a free one is held, dates as printed and words; it
leads to the kinds, moments, stories, mechanisms and objects joined to them, each of which a tap opens. An
object is joined to a person only if its record names them as its maker, in the maker's field or in
the object's own title, with no doubt. A replica is never joined as the person's own work.
Acceptance: a test compares every object joined to a person with the maker in its record.

**FR-054 No portrait** (Must; the failure path of FR-053)
If no free portrait of a person is held, then Luminarium shall write "no portrait"; it shall draw
no likeness. A picture whose sitter or whose licence is in doubt counts as none. One made after
anyone could remember the person carries the words "imagined later".
Acceptance: a test finds either a licensed portrait or those words for every person.

**FR-055 Credit that is disputed** (Must)
Where a source says that an invention is claimed for more than one person, Luminarium shall show
that sentence on the page of each of them.
Acceptance: the laser's disputed credit stands on the pages of Townes and of Gordon Gould.

### 3.8 Phase 1: Science

**FR-060 The principles** (Must)
Luminarium shall list the principles in seven groups: waves and photons, giving light, bending and
spreading, polarisation, seeing and colour, measuring light, detecting light.
Acceptance: at least 40 principles, each in one group.

**FR-061 One principle** (Must)
Luminarium shall show a principle's words, its formula where it has one with each letter explained and a
drawing marked Schematic where one is made; it leads to the experiment, the kinds and the people that go
with it.
Acceptance: total reflection leads to the experiment on refraction.

**FR-062 Seen light and all light** (Must)
Luminarium shall keep watts of radiation apart from lumens and shall say which of the two a figure is of.
Acceptance: a test finds no unit of the one on a quantity of the other.

### 3.9 Phase 1: Laboratory

**FR-070 The experiments** (Must)
Luminarium shall list the experiments of that release, each with a small drawing and one line on
what it answers.
Acceptance: 1.0.0 shows six, 1.1.0 nine, 1.2.0 eleven.

**FR-071 Every experiment** (Must)
Luminarium shall show on every experiment its settings with their units, its result, a chart or a
drawing, its formula, what it takes for granted, its source and Reset; what it shows is labelled
Worked out.
Acceptance: Reset gives the settings of the first start.

**FR-072 Limits of a setting** (Must; the failure path of FR-071)
If a step would take a setting past its limit, then Luminarium shall leave it at the limit and
write the limit beside it.
Acceptance: a wavelength never reaches 0.

**FR-073 One photon** (Must)
When the reader sets a vacuum wavelength, Luminarium shall show its frequency, the energy of one photon in
joules and electronvolts and its place on the spectrum.
Acceptance: 500 nm gives 5.9958 × 10¹⁴ Hz and 2.4797 eV.

**FR-074 A glowing body** (Must)
When the reader sets a temperature, Luminarium shall chart what an ideal black body gives off at each
wavelength with the visible part marked, where the peak lies and the power from each square metre in watts.
Acceptance: 3,000 K peaks at 965.92 nm and gives 4.593 MW from each square metre.

**FR-075 The far ends of the curve** (Must; the failure path of FR-074)
If the curve's value is too small to draw, then Luminarium shall still work it out and shall not show 0.
Acceptance: 100 K at 200 nm gives about 1.4 × 10⁻²⁹⁵ in the domain's test.

**FR-076 Refraction** (Must)
When the reader sets two materials and the angle to the normal, Luminarium shall draw the ray that comes in,
the one sent back and the one that goes on with their angles. A material is set by its refractive index,
from 1.00 to 2.50 in steps of 0.01 with water at 1.333 as a stop of its own; a material it knows is named.
Acceptance: from air into 1.5 at 30 degrees gives 19.471 degrees.

**FR-077 Total reflection** (Must; the failure path of FR-076)
If no ray goes on, then Luminarium shall say "total reflection", give the critical angle and draw no ray
beyond the border.
Acceptance: from 1.5 into air the critical angle is 41.81 degrees; 41.8 degrees lets a ray out and 41.9 does
not; at the critical angle itself no result is missing.

**FR-078 The prism** (Must)
Luminarium shall draw the path of several wavelengths through a prism of a named glass, both borders and
both normals shown, at its true angles; a magnified fan beside it says how much it is magnified.
Acceptance: from 650 to 420 nm N-BK7 spreads light by 1.23 degrees and N-SF11 by 8.01; red bends least.

**FR-079 Outside the glass's figures** (Must; the failure path of FR-078)
If a wavelength lies outside the range the glass was measured over, then Luminarium shall not offer it.
Acceptance: a test at both ends of each glass.

**FR-080 Mixing red, green and blue** (Must)
When the reader sets three channels from 0 to 255, Luminarium shall show the share of the light each stands for
as numbers and bars and what the sum of two such colours is, added as light.
Acceptance: half the light is code 188; code 128 is 21.586% of it.

**FR-081 The matrix** (Must)
When the reader taps a lamp of a grid, Luminarium shall set it to the chosen channels; it offers a grid of 8 × 8
and one of 53 × 11, a few glyphs drawn for this app and Clear.
Acceptance: the larger grid has 583 lamps, each of which a finger reaches: a tap frames the nearest lamp and sets it,
four arrows move the frame by one lamp and a button sets the framed one; with a glyph
chosen the button places it there; what was drawn is there after a restart.

**FR-082 Row by row** (Must)
Luminarium shall step through one frame of an ideal matrix, row by row and bit by bit, one step for each tap,
with the row lit, the bit shown and the duty; nothing moves without a tap.
Acceptance: eight rows give a duty of an eighth; no step follows another by itself.

**FR-083 The real board** (Must)
Luminarium shall tell what Pimoroni's published driver does for its Galactic Unicorn on a page apart from the
ideal matrix, each fact marked as read in the code or counted from it; it shall name the version of the board
and say that none was measured. It has no settings, so no Reset; it is labelled Sources.
Acceptance: the refresh rate the maker states and the one counted from the code stand side by side, each
with where it comes from.

**FR-084 Light on a surface** (Must)
When the reader sets a source's intensity, its distance and the tilt, Luminarium shall show the light that falls
on the surface in lux.
Acceptance: 100 cd at 2 m gives 25 lx; tilted 60 degrees it gives 12.5.

**FR-085 The size of a display** (Must)
When the reader sets a display's pixels, its diagonal and a distance, Luminarium shall show its pixels to the
inch, the pitch in millimetres and the angle one pixel takes up; with an opening and a wavelength it shows the
smallest angle an ideal lens tells apart.
Acceptance: 1,620 by 2,160 on 11.8 inches gives 228.81 to the inch and 0.11101 mm.

**FR-086 Not a real lamp** (Must)
Luminarium shall say on every experiment what it leaves out: a glowing body is no lamp, a point of light is no
room and a small angle does not tell what an eye can see.
Acceptance: inspection of the golden images.

### 3.10 Phases 2 and 3

Each page is drawn in both layouts for the user's approval before it is built. FR-002 to
FR-005, FR-011 to FR-018, FR-071, FR-072 and FR-086 hold for each.

**FR-090 Optics** (Must, phase 2)
Luminarium shall show lenses, mirrors, prisms, gratings, filters, polarisers, fibres and what steers light, each
with its words, its principle and a drawing marked Schematic.
Acceptance: each leads to one principle at least.

**FR-091 Detectors** (Must, phase 2)
Luminarium shall show what detects light and its neighbours, from the photographic plate to the single photon
counter, each with the bands it serves; a reading, a finished picture and false colour are told apart.
Acceptance: each stands on the page of one band at least.

**FR-092 Slits** (Must, phase 2)
When the reader sets the width of a slit, a second slit's distance and a wavelength, Luminarium shall chart the
light on a far screen against the angle.
Acceptance: 0.1 mm and 500 nm give the first dark place at 0.28648 degrees; straight ahead is exactly 1.

**FR-093 Polarisers** (Must, phase 2)
When the reader turns a second polariser, Luminarium shall show how much light passes, for light that was
polarised and for light that was not.
Acceptance: 60 degrees passes a quarter of polarised light and an eighth of the other; 90 passes none.

**FR-094 An optical fibre** (Must, phase 2)
When the reader sets the core, the cladding and what is outside, Luminarium shall show the widest angle the fibre
takes light in at.
Acceptance: 1.48 in 1.46 in air gives 14.033 degrees.

**FR-095 No fibre** (Must, phase 2; the failure path of FR-094)
If the core's index is not above the cladding's, then Luminarium shall say that the light is not kept in.
Acceptance: equal indices show the words.

**FR-096 Colour of an LED** (Must, phase 3)
When the reader sets a band gap, Luminarium shall show the wavelength that goes with it and say that a real LED
lies a little off, has a width and that a gap alone does not make a material shine.
Acceptance: 2 eV gives 619.92 nm; 0.5 eV gives the word "infrared" and no colour.

**FR-097 Modes of a resonator** (Must, phase 3)
When the reader sets a length and a group index, Luminarium shall show how far apart the modes lie; it shall name
no power, no mirror and no way to build one.
Acceptance: 0.3 m in vacuum gives 499.65 MHz.

**FR-098 Kinds of display side by side** (Must, phase 3)
When the reader chooses two or three kinds of display, Luminarium shall show them in rows of one order; a figure
stands there only with its conditions and there is no order of merit.
Acceptance: a kind with no figure shows "not known".

### 3.11 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| FR-096 | `application`: `TestTheColourOfAnLED`, `TestTheGapsOfRealMaterials`; `domain/laboratory`: `TestTheLightOfABandGap`; `ui/app`: `TestTheExperimentsAnswerTaps`; `tests/fit`: `TestEveryStepOfTheExperimentsFits` |
| FR-097 | `application`: `TestEveryResonatorHasItsScale`, `TestTheModesOfAResonator`; `domain/laboratory`: `TestTheModesOfAResonator`; `tests/fit`: `TestTheLimitsOfTheExperimentsFit` |
| FR-098 | `application`: `TestEveryFigureHasItsConditions`, `TestKindsSideBySide`, `TestKindsSideBySideKept`, `TestTheFirstKindIsAskedFor`; `ui/app`: `TestComparingKinds`, `TestTheFirstKindIsPicked`; `tests/fit`: `TestKindsSideBySideFit`, `TestPickKindsFits` |
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with the reference values, worked out apart from the app in 60 digits, to 1 part in 10,000,000,000 | A table of cases in the domain's tests |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most five | A test over every value shown |
| NFR-GEOMETRY-001 | In every stage of a drawing no part lies over another by more than the width of a drawn line. A pair that is made to pass into one another is named in the data | A test that steps each through its stages |
| NFR-STILL-001 | Nothing on the screen changes without a tap, a stroke of the pen or a turn of the tablet, an article that arrives aside | A test counting frames |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: parts carry numbers, lines differ in their dashes | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every important lamp or display or that its objects stand for the whole world.
Both are said in About these figures.

### 3.12 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol and the marker's device through the shared module.

### 3.13 Data requirements

- **Objects:** the museum, its number, name, maker, date, place, materials and size as the record
  writes them; its mark, if any; family, kind, part of the world with what that rests on, words,
  photograph.
- **Kinds, bands, families of lasers, people, moments, principles:** a stable name, words with their
  source, what each leads to. A moment also has its date as printed, a year to sort by, how exact it
  is, its sort and its place.
- **Figures:** the figure as printed, its unit, what it is of and its conditions. What is missing stays
  missing.
- **Drawings in stages:** the outline of every part and its place at every stage.
- **Data of the laboratory:** the constants, the CIE table at 5 nm, the glasses with the range each was
  measured over, each with its source.
- **Photographs:** each with its maker or museum, its page and its licence.
- **State kept on the tablet:** bookmarks, notes, the experiments as last left, the matrix as drawn and
  articles. They stay until the reader deletes them; no update removes them and there is no storage
  limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| [The Metropolitan Museum of Art](https://github.com/metmuseum/openaccess) | CC0 | Records and photographs of 35 objects |
| [Smithsonian Open Access](https://registry.opendata.aws/smithsonian-open-access/) | CC0 | Records and photographs of 52 objects from the National Museum of American History, Cooper Hewitt, the National Museum of Asian Art, the National Museum of African American History and Culture and the National Air and Space Museum |
| [Rijksmuseum](https://data.rijksmuseum.nl/policy/information-and-data-policy) | CC0 for records, public domain for photographs | Records and photographs of 11 objects |
| [Cleveland Museum of Art](https://www.clevelandart.org/open-access) | CC0 | Records and photographs of 7 objects |
| [J. Paul Getty Museum](https://www.getty.edu/projects/open-content-program/) | CC0 for photographs, CC BY 4.0 for words | Records and photographs of 4 objects |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |
| Wikipedia | CC BY-SA 4.0 | Sentences, formulas and articles, each from a recorded revision |
| US Department of Energy web pages, ENERGY STAR | Public domain | Figures of lamps, fittings and displays |
| National Bureau of Standards and NIST | Free to reprint with the credit "Republished courtesy of the National Institute of Standards and Technology" | Constants, the black body, figures of early lamps |
| NASA web pages | Not copyrighted in the United States; NASA asks to be named | Where bands begin and end; no emblem and no picture that names a person |
| CIE 1931 colour matching functions | CC BY-SA 4.0 | The table of the standard observer |
| refractiveindex.info | CC0 | The glasses of the prism |
| Pimoroni's published driver | MIT | Facts about the board; no picture of theirs |

Of the 207 photographs of objects 122 are CC0, 20 public domain, 13 CC BY and 52 CC BY-SA. Two that are in the public domain
only in the United States were left out, as were two whose main subject is people.

Left out: reports of the Department of Energy that forbid commercial use; OpenStax, whose books are for
non-commercial use only; the shop pages and drawings of Pimoroni and of E Ink, whose terms do not allow copying.

Luminarium is not connected with any of them, nor with any maker of lamps or displays; it uses no emblem of theirs.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling. Years are written
BC and AD but in a source's own words. Find ignores accents.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a sentence that helps somebody hurt themselves
with a laser, a high voltage or radiation; section 1.3 and FR-037 answer it. The next is a figure without its
conditions; FR-025 and FR-026 answer that. The third is one inventor where there were many; FR-047, FR-051 and
FR-055 answer it.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Parchment, brass, burgundy and navy | Pure colours on white | Muted shades read as grey on this panel |
| Five destinations, one of them Discover | A tile for each subject on a front page with the object of the day | As the other apps |
| Four experiments first | Six first | Light on a surface and the size of a display were ready and checked |
| Optics and detectors from the start | The second release | The first already holds four stories and the displays |
| An axis that scrolls and zooms | One axis with a magnified strip | There is no scrolling on this panel |
| Original explanations | Sentences of the sources, unchanged | No text written by AI |
| Reading history | Not kept | Bookmarks serve that |
| Content packs, downloaded and installed | Built into the app | Nothing can be half installed |
| Blackbody worked with expm1 of the exponent | The same formula written with a falling exponential | The plan's form gives 0 where the true value is only very small |

## Appendix B: Open questions

None. Q-1, how much the sources give and which museums they come from, is answered in sections 2.3 and 4.1.

## Appendix C: Traceability

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestTheSubjects`, `TestWhatTheTilesShow`; `ui/app`: `TestCollectionOpens`, `TestKindsOpens`, `TestLaboratoryOpens`, `TestLasersOpens`, `TestPeopleOpens`, `TestScienceOpens`, `TestSpectrumOpens`, `TestTimelineOpens`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestLaboratoryFits`, `TestTheFrontPageFits` |
| FR-002 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestEachSubjectsPage` |
| FR-003 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestEachBand`, `TestEachPrinciple`, `TestEachSubjectsPage`, `TestTheCreditOfWhatIsFromCommons`, `TestWhatEveryExperimentShows`; `infrastructure/sources`: `TestTheWordsAreClean` |
| FR-004 | `cmd/packluminarium`: `TestAGoodListPasses`, `TestTheFontsHaveEveryLetter`; `application`: `TestAboutTheMoments`, `TestAboutTheObjects`, `TestAboutTheseFigures`, `TestTheSourcesOfTheLaboratory`; `infrastructure/sources`: `TestTheCreditsNameEverySource`, `TestTheWordsAreClean` |
| FR-005 | `application`: `TestAKindOfWhichNothingIsHeld`, `TestAnObjectOfWhichNothingIsTold`, `TestFindingAPerson`, `TestWhatIsToldOfTheDay` |
| FR-006 | `application`: `TestABookmarkOfNothing`, `TestAKeptExperiment`, `TestAKeptLayoutThatIsGone`, `TestBookmarks`, `TestWhatABookmarkOfAnExperimentIsCalled`; `ui/app`: `TestBookmarks`, `TestMatrixOpens`, `TestPixelsOpens` |
| FR-007 | `application`: `TestABookmarkThatCannotBeSaved`, `TestACollectionPageKept`, `TestATimelineKept`, `TestObjectsSideBySideKept`; `ui/app`: `TestBookmarks` |
| FR-008 | `application`: `TestAComponentIsFoundAndStepped`, `TestADetectorIsFoundAndStepped`, `TestALaserIsFoundAndStepped`; `ui/app`: `TestCollectionOpens`, `TestKindsOpens`, `TestLaboratoryOpens`, `TestLasersOpens`, `TestMatrixOpens`, `TestPeopleOpens`, `TestPixelsOpens`, `TestScienceOpens`, `TestSpectrumOpens`, `TestTheObjectOfTheDayOpens`, `TestTimelineOpens` |
| FR-009 | `application`: `TestACollectionPageKept`, `TestAFoundExperimentIsAsItWasLeft`, `TestAroundTheBands`, `TestAroundTheObjects`, `TestOpensOnTheFrontPage`, `TestWhatStaysWithAnotherPage`; `ui/app`: `TestBookmarks` |
| FR-010 | `ui/app`: `TestTheMenu`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-011 | `cmd/packluminarium`: `TestAGoodListPasses`, `TestTheFontsHaveEveryLetter`; `infrastructure/packed`: `TestWhateverHasAPageIsToldOf`; `infrastructure/sources`: `TestEverythingBuiltInIsChecked`, `TestTheWordsAreClean` |
| FR-012 | `application`: `TestAroundTheBands`, `TestAroundThePrinciples`, `TestEachBand`, `TestEachPrinciple`, `TestEachSubjectsPage`, `TestWhatStandsBehindAKind`; `ui/app`: `TestFromAFamilyToAKind` |
| FR-013 | `application`: `TestAroundTheBands`, `TestAroundThePrinciples` |
| FR-014 | `application`: `TestAComponentIsFoundAndStepped`, `TestADetectorIsFoundAndStepped`, `TestAFoundExperimentIsAsItWasLeft`, `TestALaserIsFoundAndStepped`, `TestAboutTheMoments`, `TestFindingAKind`, `TestFindingAPerson`, `TestFindingAnObject`; `ui/app`: `TestFinding` |
| FR-015 | `application`: `TestNothingFound`; `ui/app`: `TestFinding` |
| FR-016 | `application`: `TestAComponentIsFoundAndStepped`, `TestADetectorIsFoundAndStepped`, `TestALaserIsFoundAndStepped`, `TestAroundTheBands`, `TestAroundTheObjects`, `TestAroundThePrinciples`, `TestWhatStandsBehindAKind` |
| FR-017 | the `ui/writing` tests, in reMarkablePro-common (`TestInkThatCannotBeSaved`) |
| FR-018 | `application`: `TestAboutTheObjects`, `TestTheArrowsGoRound`, `TestTheWaysFromOneToAnother`; `ui/app`: `TestFromAFamilyToAKind`; the `wikipedia` tests, in reMarkablePro-common (`TestADrawingInAnotherLanguageIsLeftOut`) |
| FR-019 | `application`: `TestTheObjectOfTheDay`, `TestWhatIsToldOfTheDay`; `ui/app`: `TestTheObjectOfTheDayOpens`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestTheFrontPageFits` |
| FR-020 | `application`: `TestAMaserGivesNoLight`, `TestEveryKindIsReachedFromOneFamily`, `TestNoTileIsEmpty`, `TestTheArrowsGoRound`, `TestTheFamilies`; `domain/kinds`: `TestTheKinds`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestFromAFamilyToAKind`; `tests/fit`: `TestFamiliesFit`, `TestThePhotographsOfTheKindsAreHeld` |
| FR-021 | `application`: `TestTheOLED`, `TestWhatElseAKindLeadsTo`, `TestWhereTheWaysLead`; `domain/kinds`: `TestTheKinds`; `ui/app`: `TestFromAFamilyToAKind`, `TestLeavingAKind`, `TestMoreOfAKind`; `tests/fit`: `TestEveryKindFits` |
| FR-022 | `application`: `TestAKindOfWhichNothingIsHeld`, `TestAnObjectOrTheWords`, `TestNoTileIsEmpty`; `domain/collection`: `TestTheCollection`; `infrastructure/packed`: `TestWhatIsNotHeld`; `ui/app`: `TestLeavingAKind`; `tests/fit`: `TestThePhotographsOfTheKindsAreHeld` |
| FR-023 | `application`: `TestEveryStage`, `TestTheTwistedCell`; `ui/app`: `TestTheStages`; `ui/paint`: `TestEveryDrawingKeepsToItsRoom`; `tests/fit`: `TestEveryMechanismFits` |
| FR-024 | `application`: `TestTheWaysFromOneToAnother`, `TestWhereTheWaysLead`, `TestWithoutStages`; `domain/mechanisms`: `TestAMechanism`; `infrastructure/packed`: `TestTheDrawings`, `TestWhatIsBuiltIn`; `tests/fit`: `TestEveryMechanismFits` |
| FR-025 | `application`: `TestAFigureHasItsConditions`, `TestHowAFigureIsWritten`; `infrastructure/packed`: `TestAFigureIsNeverAlone`; `tests/fit`: `TestEveryKindFits` |
| FR-026 | `application`: `TestAFigureThatIsNotKnown` |
| FR-027 | `application`: `TestALiquidCrystalGivesNoLight`; `domain/kinds`: `TestTheKinds` |
| FR-028 | `application`: `TestTheLayoutsOfPixels`; `domain/mechanisms`: `TestAMechanism`; `domain/pixels`: `TestWhatTheOutlineGoesRound`; `infrastructure/packed`: `TestTheDrawings`; `infrastructure/sources`: `TestTheWordsAreClean`; `ui/app`: `TestPixelsOpens`; `ui/layout`: `TestThePartsOfPixelsAndLasersStandApart`; `tests/fit`: `TestPixelsFits` |
| FR-029 | `application`: `TestEveryLaser`, `TestTheLayoutsOfPixels`, `TestTheWaysFromOneToAnother`; `domain/pixels`: `TestTheColoursOfALayout`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/paint`: `TestEveryDrawingKeepsToItsRoom`; `tests/fit`: `TestPixelsFits` |
| FR-030 | `application`: `TestTheWholeAxis`; `domain/spectrum`: `TestPlacesAlongTheAxis`, `TestTheAxis`; `infrastructure/packed`: `TestTheSpectrum`; `ui/app`: `TestAlongTheSpectrum`; `tests/fit`: `TestSpectrumFits` |
| FR-031 | `application`: `TestAPlaceOnTheAxis`; `domain/spectrum`: `TestPlacesAlongTheAxis`, `TestTheAxis`, `TestTheMarksOfTheAxis`; `ui/app`: `TestAlongTheSpectrum`; `tests/fit`: `TestSpectrumFits` |
| FR-032 | `application`: `TestEachBand`, `TestTheFaceOfABand`, `TestTheHarmOfABand`, `TestTheWaysFromOneToAnother`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestABandOpens`; `tests/fit`: `TestNoEmptyPictureBox`, `TestTheBandsFit` |
| FR-033 | `application`: `TestWhereABandBegins`; `domain/spectrum`: `TestBordersAndColours`, `TestHowFarTheSourcesDiffer`; `infrastructure/packed`: `TestTheSpectrum`; `tests/fit`: `TestTheBandsFit` |
| FR-034 | `application`: `TestEveryKindIsReachedFromOneFamily`, `TestTheExperimentsSpeakOfThePanel`, `TestTheNamesOfTheColours`, `TestWhatTheTilesShow`; `domain/spectrum`: `TestBordersAndColours`; `infrastructure/packed`: `TestTheSpectrum`; `ui/app`: `TestAlongTheSpectrum`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestSpectrumFits` |
| FR-035 | `application`: `TestTheLasers`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestLasersLeadsOn`, `TestLasersOpens`; `ui/layout`: `TestThePartsOfPixelsAndLasersStandApart`; `tests/fit`: `TestLasersFits` |
| FR-036 | `application`: `TestEveryLaser`, `TestSomeLasers`, `TestTheWaysFromOneToAnother`; `ui/app`: `TestLasersLeadsOn`, `TestLasersOpens`; `ui/layout`: `TestThePartsOfPixelsAndLasersStandApart`; `tests/fit`: `TestLasersFits` |
| FR-037 | `application`: `TestEveryLaser`; `domain/lasers`: `TestTheLineOnHarm`; `tests/fit`: `TestLasersFits` |
| FR-038 | `application`: `TestTheObjectsByDate`, `TestTheWaysFromOneToAnother`; `infrastructure/packed`: `TestTheObjectsAreClean`, `TestWhatIsBuiltIn`; `tests/fit`: `TestCollectionFits`, `TestEveryCardHasItsPicture` |
| FR-039 | `application`: `TestChoosingObjects`, `TestWhatIsNotKnownIsAChoice`; `ui/app`: `TestChoosingInTheCollection`; `tests/fit`: `TestChoosingFits` |
| FR-040 | `application`: `TestNoObjectFits`; `domain/collection`: `TestTheCollection`; `ui/app`: `TestChoosingInTheCollection`; `tests/fit`: `TestCollectionFits` |
| FR-041 | `application`: `TestAnObjectsPage`, `TestWhatIsNotKnownIsAChoice`; `infrastructure/packed`: `TestTheObjectsAreClean`; `ui/app`: `TestAnObjectLeadsOn`; `tests/fit`: `TestNoPictureBoxIsEmpty`, `TestObjectFits` |
| FR-042 | `application`: `TestWhatIsNoOriginal`; `infrastructure/packed`: `TestTheObjectsAreClean`; `tests/fit`: `TestCollectionFits`, `TestObjectFits` |
| FR-043 | `infrastructure/packed`: `TestTheObjectsAreClean` |
| FR-044 | `application`: `TestNothingLeftToPick`, `TestObjectsSideBySideKept`, `TestSideBySide`; `infrastructure/packed`: `TestTheObjectsAreClean`; `ui/app`: `TestComparing`; `tests/fit`: `TestCompareFits`, `TestPickFits` |
| FR-045 | `application`: `TestTheMoments`, `TestTheWaysFromOneToAnother`, `TestTheYearsMagnified`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `tests/fit`: `TestTimelineFits` |
| FR-046 | `application`: `TestTheStories`; `domain/moments`: `TestTheMoments`; `infrastructure/packed`: `TestTheMoments`; `ui/app`: `TestAStoryLeadsOn`; `tests/fit`: `TestEveryStoryFits` |
| FR-047 | `application`: `TestTheElectricLampHasFourNames`; `ui/app`: `TestAStoryLeadsOn`; `tests/fit`: `TestEveryCardHasItsPicture`, `TestEveryStoryFits` |
| FR-048 | `application`: `TestATimelineKept`, `TestChoosingALine`; `domain/moments`: `TestTheMoments`; `infrastructure/packed`: `TestTheMoments`; `ui/app`: `TestTheLinesOfTime`; `tests/fit`: `TestTimelineFits` |
| FR-049 | `application`: `TestAMomentsPage`; `domain/moments`: `TestTheMoments`; `ui/app`: `TestAStoryLeadsOn`; `tests/fit`: `TestEveryMomentFits`, `TestNoPictureBoxIsEmpty` |
| FR-050 | `application`: `TestTwoDates`; `infrastructure/packed`: `TestTheMoments`; `tests/fit`: `TestEveryMomentFits` |
| FR-051 | `application`: `TestTheMoments`; `infrastructure/packed`: `TestTheMoments`; `tests/fit`: `TestEveryMomentFits` |
| FR-052 | `application`: `TestThePeopleAndTheInstitutions`; `domain/moments`: `TestTheMoments`; `infrastructure/sources`: `TestTheWordsAreClean`; `tests/fit`: `TestEveryCardHasItsPicture`, `TestPeopleFits` |
| FR-053 | `application`: `TestAPersonsPage`, `TestTheWaysFromOneToAnother`; `domain/collection`: `TestTheCollection`; `domain/people`: `TestThePeople`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhatIsNotHeld`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestAPersonLeadsOn`; `tests/fit`: `TestEverybodyFits`, `TestNoPictureBoxIsEmpty` |
| FR-054 | `application`: `TestTheFaceOfABand`, `TestWhatIsSaidOfAPortrait`; `tests/fit`: `TestEverybodyFits`, `TestPeopleFits` |
| FR-055 | `application`: `TestWhatIsDisputed`; `infrastructure/packed`: `TestWhatIsNotHeld`; `tests/fit`: `TestEverybodyFits` |
| FR-060 | `application`: `TestTheScience`; `domain/science`: `TestThePrinciples`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestAPrincipleOpens`; `ui/paint`: `TestEveryPrincipleHasADrawing`; `tests/fit`: `TestScienceFits` |
| FR-061 | `application`: `TestEachPrinciple`, `TestTheWaysFromOneToAnother`, `TestTotalInternalReflection`, `TestWhoAndWhatAPrincipleLeadsTo`; `domain/science`: `TestAFormulaInItsPieces`, `TestThePrinciples`; `ui/app`: `TestAPrincipleOpens`; `tests/fit`: `TestThePrinciplesFit` |
| FR-062 | `application`: `TestWattsAreNotLumens`; `infrastructure/packed`: `TestAFigureIsNeverAlone`; `tests/fit`: `TestThePrinciplesFit` |
| FR-070 | `application`: `TestTheCardsOfTheLaboratory`, `TestTheWaysFromOneToAnother`; `ui/app`: `TestTheExperimentsAnswerTaps`; `tests/fit`: `TestLaboratoryFits` |
| FR-071 | `application`: `TestHowASettingOfAnExperimentReads`, `TestResetOfAnExperiment`, `TestTheMatrixPagesSayWhatTheyRestOn`, `TestWhatEveryExperimentShows`; `domain/laboratory`: `TestResettingOneOfTheTwo`, `TestTheSettings`; `ui/app`: `TestEveryButtonOfTheMatrix`, `TestMatrixOpens`, `TestTheExperimentsAnswerTaps`; `tests/fit`: `TestEveryStepOfTheExperimentsFits`, `TestMixingFits` |
| FR-072 | `application`: `TestAKeptExperiment`, `TestTheLimitsOfTheExperiments`; `domain/laboratory`: `TestAChannelIsTapped`, `TestATapOnAChannel`, `TestTheSettings`, `TestTheSettingsOfTheFrameHold`, `TestTheSettingsOfTheRays`; `ui/app`: `TestEveryButtonOfTheMatrix`, `TestTheExperimentsAnswerTaps`; `tests/fit`: `TestEveryStepOfTheExperimentsFits`, `TestMixingFits`, `TestTheLimitsOfTheExperimentsFit` |
| FR-073 | `application`: `TestTheExperimentsSpeakOfThePanel`, `TestThePhotonPage`; `domain/laboratory`: `TestOnePhoton` |
| FR-074 | `application`: `TestTheExperimentsSpeakOfThePanel`, `TestThePhotonPage`; `domain/laboratory`: `TestAGlowingBody` |
| FR-075 | `application`: `TestTheBodyPage`, `TestTheExperimentsSpeakOfThePanel`; `domain/laboratory`: `TestAGlowingBody`; `tests/fit`: `TestTheLimitsOfTheExperimentsFit` |
| FR-076 | `application`: `TestTheBorderPage`, `TestTheExperimentsSpeakOfThePanel`; `domain/laboratory`: `TestABorder` |
| FR-077 | `application`: `TestTheBorderPage`, `TestTheExperimentsSpeakOfThePanel`; `domain/laboratory`: `TestABorder` |
| FR-078 | `application`: `TestTheExperimentsSpeakOfThePanel`, `TestThePrismPage`; `domain/laboratory`: `TestAPrism` |
| FR-079 | `application`: `TestTheExperimentsSpeakOfThePanel`, `TestThePrismPage`; `domain/laboratory`: `TestAPrism`, `TestWhatAGlassOffers`; `ui/app`: `TestTheExperimentsAnswerTaps`; `tests/fit`: `TestTheLimitsOfTheExperimentsFit` |
| FR-080 | `application`: `TestMixing`, `TestTheExperimentsSpeakOfThePanel`; `domain/laboratory`: `TestAChannelIsTapped`, `TestATapOnAChannel`, `TestThreeChannels`; `tests/fit`: `TestMixingFits` |
| FR-081 | `application`: `TestTheExperimentsSpeakOfThePanel`, `TestTheExperimentsStayOverARestart`, `TestTheMatrix`; `domain/laboratory`: `TestAPictureOnABoard`, `TestSettingALamp`, `TestTheHueOfALamp`; `ui/app`: `TestATapFindsTheNearestLamp`, `TestEveryButtonOfTheMatrix`; `ui/layout`: `TestTheBoardsStayInTheirRoom`; `tests/fit`: `TestTheMatrixFits` |
| FR-082 | `application`: `TestRowByRow`, `TestTheExperimentsSpeakOfThePanel`; `domain/laboratory`: `TestAFrameRowByRow`, `TestTheSettingsOfTheFrameHold`; `ui/app`: `TestEveryButtonOfTheMatrix`; `ui/layout`: `TestTheBoardsStayInTheirRoom`; `tests/fit`: `TestRowByRowFits` |
| FR-083 | `application`: `TestEachSubjectsPage`, `TestTheExperimentsSpeakOfThePanel`, `TestTheRealBoard`, `TestWhatStandsBehindAKind`; `domain/laboratory`: `TestTheTurnOfARow`, `TestWhatIsCountedOfTheRealBoard`; `tests/fit`: `TestTheRealBoardFits` |
| FR-084 | `application`: `TestTheExperimentsSpeakOfThePanel`, `TestTheSurfacePage`; `domain/laboratory`: `TestLightOnASurface` |
| FR-085 | `application`: `TestTheSizePage`; `domain/laboratory`: `TestTheSizeOfADisplay` |
| FR-086 | `application`: `TestTheMatrixPagesSayWhatTheyRestOn`, `TestWhatEveryExperimentShows` |
| FR-090 | `application`: `TestEveryComponent`, `TestTheGratingsPage`; `domain/laboratory`: `TestTheOrdersOfAGrating`; `domain/optics`: `TestTheFormulaOfAComponent`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestAComponentOpens`; `ui/paint`: `TestEveryComponentHasADrawing`; `tests/fit`: `TestTheOpticsFit` |
| FR-091 | `application`: `TestEveryDetector`, `TestTheDetectors`, `TestWhatADetectorGives`; `domain/optics`: `TestTheDetectorsOfABand`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestADetectorOpens`; `ui/paint`: `TestEveryDetectorHasADrawing`; `tests/fit`: `TestTheDetectorsFit` |
| FR-092 | `application`: `TestTheChartOfTheSlits`, `TestTheSlitsPages`; `domain/laboratory`: `TestTheLightBehindASlit`, `TestTheSettingsOfTheRays` |
| FR-093 | `application`: `TestThePolarisersPage`; `domain/laboratory`: `TestThePolarisers` |
| FR-094 | `application`: `TestTheFibrePage`; `domain/laboratory`: `TestAFibre` |
| FR-095 | `application`: `TestNoFibre`; `domain/laboratory`: `TestAFibre`; `ui/app`: `TestABandLeadsToItsDetectors` |
| FR-096 | `application`: `TestTheColourOfAnLED`, `TestTheGapsOfRealMaterials`; `domain/laboratory`: `TestTheLightOfABandGap`; `ui/app`: `TestTheExperimentsAnswerTaps`; `tests/fit`: `TestEveryStepOfTheExperimentsFits` |
| FR-097 | `application`: `TestEveryResonatorHasItsScale`, `TestTheModesOfAResonator`; `domain/laboratory`: `TestTheModesOfAResonator`; `tests/fit`: `TestTheLimitsOfTheExperimentsFit` |
| FR-098 | `application`: `TestEveryFigureHasItsConditions`, `TestKindsSideBySide`, `TestKindsSideBySideKept`, `TestTheFirstKindIsAskedFor`; `ui/app`: `TestComparingKinds`, `TestTheFirstKindIsPicked`; `tests/fit`: `TestKindsSideBySideFit`, `TestPickKindsFits` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-START-001 | by hand on the tablet |
| NFR-ACCURATE-001 | `cmd/packluminarium` against the sources themselves |
| NFR-ACCURATE-002 | `domain/laboratory`: every test |
| NFR-DIGITS-001 | `application`: `TestAPlaceOnTheAxis`, `TestThePhotonPage` |
| NFR-GEOMETRY-001 | `tests/fit`: `TestAPartInAnotherIsFound`, `TestNoPartLiesOverAnother` |
| NFR-STILL-001 | `ui/app`: `TestNothingMovesByItself` |
| NFR-COLOUR-001 | `ui/theme`: `TestOnlyPureHuesAndGreys`, `TestShade` |
| NFR-COLOUR-002 | the `ui/theme` tests, in reMarkablePro-common (`TestTextOnAHueIsTheOneThatReadsBest`) |
| NFR-COLOUR-003 | the `qtfb` tests, in reMarkablePro-common |
| NFR-COLOUR-004 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `ui/paint`: `TestEveryPatternIsItsOwn`; `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| NFR-LEGIBLE-001 | the golden images |
| NFR-NET-001 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| NFR-AWAKE-001 | the `awake` tests, in reMarkablePro-common |
| NFR-DATA-001 | `application`: `TestTheExperimentsStayOverARestart`; the `statefile` and `notebooks` tests, in reMarkablePro-common |
| NFR-PRIV-001 | `.`: `TestTheAppNamesItselfAndItsPage` |
| NFR-LOG-001 | the `runtimelog` tests, in reMarkablePro-common |
