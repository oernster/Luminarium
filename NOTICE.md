# What each licence covers

Luminarium's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses Luminarium.

The files are in `internal/infrastructure/packed/data`.

## Kinds, mechanisms, bands, lasers, moments, people, principles, optics and detectors

`kinds.json`, `mechanisms.json`, `pixels.json`, `bands.json`, `lasers.json`, `talk.json`, `moments.json`,
`people.json`, `principles.json`, `optics.json`, `detectors.json` and `given.json` hold whole sentences of Wikipedia's articles, under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** marks of reference are left out and loose spaces closed. Nothing else within a
  sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

- **NASA and the US Department of Energy:** sentences of their web pages, which are not copyrighted in the
  United States.
- **National Bureau of Standards:** Republished courtesy of the National Institute of Standards and
  Technology.
- **Optica:** sentences under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
- **Encyclopaedia Britannica, 1911:** out of copyright.

The app names the source beside what it gave.

`families.json` and `stories.json` hold names and orders made for Luminarium. `borders.json` holds the borders of
the bands as the pages it names give them.

## Figures and constants

`figures.json` holds figures as their sources print them, each with its conditions: the US Department of
Energy and ENERGY STAR (public domain); the National Bureau of Standards as above; Wikipedia, as above.
The band gaps of four materials, with whether each is direct, are as Wikipedia's articles have them.
The constants of the laboratory are those of CODATA. Republished courtesy of the National Institute of
Standards and Technology.

`glasses.json` holds what refractiveindex.info gives of five glasses, under
[CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). `hues.json` says where the hues that
eyes see begin and end: read by eye off figure 1 of K. L. Kelly, "Color designations for lights", Research Paper
1565 of the National Bureau of Standards (1943). Republished courtesy of the National Institute of Standards
and Technology. Joining its fourteen names into seven hues was done here.

What the LED board does was read in the driver Pimoroni publishes under the MIT licence. None of its code
is here.

## Objects

`objects.json` holds the records of museums and what each says of its objects. The licence of each
record and of its words stands beside it: [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/)
or the public domain for most; CC BY or CC BY-SA for some. The words of the J. Paul Getty Museum are
under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The words of an object from Wikimedia
Commons are its uploader's, whom the app names.

- **Changed here:** marks for slanted letters are left out, as are sentences that tell nothing of
  the object. Loose spaces are closed. Nothing else within a sentence is changed.

## Drawings of mechanisms

The files of `geometry` are drawn for Luminarium. They explain; they are not to scale and are not of
any one maker's lamp or display. `pixels.json` holds layouts drawn for it too.

## Photographs

The folder `photographs` holds pictures from those collections, each under its own licence: CC0,
CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made smaller; one marked "cropped" there shows a part of the picture.

You may use each under its own licence alone, without the GPL.

Luminarium is not connected with any of these bodies, nor with any maker of lamps or displays; it uses no emblem
of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
