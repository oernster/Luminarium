package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"

	. "luminarium/internal/application"
	"luminarium/internal/domain/lasers"
	"luminarium/internal/domain/moments"
	"luminarium/internal/domain/science"
	"luminarium/internal/domain/spectrum"
	"luminarium/testkit"
)

// FR-035: the page opens on what each word stands for and on the story, then has the families; the
// ammonia maser stands before the ruby laser.
func TestTheLasers(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Lasers)
	of := d.TheLasers()
	var word string
	for _, l := range of.Words {
		same(t, "a letter of its word", strings.EqualFold(l.Letter, l.Word[:1]), true)
		word += l.Letter
	}
	same(t, "the letters", word, "MLASER")
	same(t, "where they are from", len(of.Told), 2)
	same(t, "both words", strings.Contains(of.Told[0], "microwave amplification by stimulated emission of radiation") && strings.Contains(of.Told[1], "laser"), true)
	names := map[string]int{}
	for i, tile := range of.Tiles {
		names[tile.Name] = i
		same(t, "a tile says its wavelength or that it is not known", tile.Shown != "", true)
	}
	same(t, "the maser came first", names["Ammonia maser"] < names["Ruby laser"], true)
	story := testkit.Sources().Moments.Stories.One("maser-and-laser").Moments
	same(t, "how the story starts", story[0], "einsteins-theory-of-stimulated-emission")
	same(t, "how it ends", story[len(story)-1], "goulds-first-patent-on-the-laser")
	d.SeeLaserStory()
	same(t, "the story", d.Page().Timeline.Story, "maser-and-laser")
	d.SeeStimulated()
	same(t, "the principle", d.Page().Science.Principle, lasers.Stimulated)
	d.SeeRuby()
	same(t, "how the first laser works", d.Page().Subject != Lasers, true)
}

// FR-036, FR-037, FR-029: each family's page has its words, what it is made of, its wavelength or that
// it is not known, how it is driven, what it serves and its place on the axis; it says that its
// light can harm and who sets the limits, of which it gives none.
func TestEveryLaser(t *testing.T) {
	t.Parallel()
	d := opened()
	src := testkit.Sources()
	for i, f := range src.Lasers.All() {
		d.Show(Lasers)
		d.SeeLaserTile(i)
		of := *d.TheLasers().One
		same(t, "its title", d.Head().Title, f.Name)
		same(t, "its article", d.Article(), f.Article)
		same(t, "it offers it", of.Reads, f.Article != "")
		same(t, f.ID+": words", len(of.Told) > 0, true)
		for _, s := range of.Told {
			same(t, "a whole sentence of its source", slices.ContainsFunc(f.Words, func(w cited.Words) bool { return slices.Contains(w.Sentences, s) }), true)
		}
		for _, row := range of.Facts {
			same(t, f.ID+": "+row.Label, row.Value != "", true)
		}
		for _, p := range of.Passages {
			same(t, f.ID+": "+p.Head, p.Words != "", true)
		}
		same(t, f.ID+": harm", strings.HasPrefix(of.Harm, f.Harm()) && strings.Contains(of.Harm, "IEC 60825"), true)
		same(t, f.ID+": the panel", strings.Contains(of.Panel, "neither the true colour nor the brightness"), true)
		same(t, f.ID+": where it lies", of.Here != "", true)
		same(t, f.ID+": bands", len(of.Bands) > 0, true)
		for n := range of.Links {
			d.SeeLaser(f.ID)
			d.FollowLaser(n)
			same(t, f.ID+": a link leads away", d.Page().Subject != Lasers, true)
		}
		if of.Works {
			d.SeeLaser(f.ID)
			d.SeeLaserWorks()
			same(t, f.ID+": how it works", d.Page().Subject != Lasers, true)
		}
	}
}

// FR-036: the ruby laser as in the approved drawing; what has no figure says so.
func TestSomeLasers(t *testing.T) {
	t.Parallel()
	d := opened()
	one := func(id string) LaserPage { d.SeeLaser(id); return *d.TheLasers().One }
	ruby := one("ruby")
	same(t, "its drawing", ruby.Stage != nil && ruby.Photo == nil, true)
	same(t, "its wavelength", ruby.Here, "694.3 nm: here")
	same(t, "its links", strings.Join(ruby.Links, "; "), "First laser fires; Theodore Maiman; Stimulated emission")
	same(t, "its light", ruby.Facts[2].Value, "in pulses")
	same(t, "a maser has no light", one("ammonia-maser").Facts[2].Label, "Its microwaves come")
	same(t, "nor has a natural one", one("astrophysical-maser").Facts[2].Label, "Its microwaves come")
	same(t, "which has a frequency", one("astrophysical-maser").Facts[1].Label, "Frequency")
	same(t, "no wavelength", one("fibre").Facts[1].Value, NotKnown)
	same(t, "no place", one("fibre").Here, "Where it lies is not known.")
	same(t, "a stretch without figures", one("free-electron").Here, "microwaves to X-ray: no figure is given")
	same(t, "an object of a museum", one("helium-neon").Photo.Notice, "")
	same(t, "a picture that is none", one("diode").Photo.Notice != "", true)
	same(t, "neither", one("chemical").Stage == nil && one("chemical").Photo == nil, true)
	for id, comes := range map[string]string{"diode": "without a break", "dye": "in pulses or without a break", "nitrogen": NotKnown} {
		same(t, id, one(id).Facts[2].Value, comes)
	}
}

// FR-008, FR-014, FR-016: the arrows go round, a family is found under any of its names and may be noted
// on; the way back is the page of them all.
func TestALaserIsFoundAndStepped(t *testing.T) {
	t.Parallel()
	d := opened()
	all := testkit.Sources().Lasers.All()
	d.SeeLaser(all[len(all)-1].ID)
	d.Move(1)
	same(t, "after the last", d.Page().Lasers.Laser, all[0].ID)
	d.Move(-1)
	same(t, "before the first", d.Page().Lasers.Laser, all[len(all)-1].ID)
	same(t, "its notes", d.NotesLabel(), atlas.NotesTitle)
	d.First()
	same(t, "back to all", d.Page().Lasers.View, AllLasers)
	same(t, "the page of them all has none", d.NotesLabel(), "")
	for _, name := range []string{"Ruby laser", "synthetic ruby crystal", "Surface laser"} {
		same(t, "found by "+name, len(d.Find(name).Rows) > 0, true)
	}
}

// What is built in may lose a part: a page then goes without it.
func TestLasersOfPoorerSources(t *testing.T) {
	t.Parallel()
	d := opened()
	src := testkit.Sources()
	src.Spectrum, src.Lasers = spectrum.New(src.Spectrum.All(), nil, src.Spectrum.Hues), lasers.New(src.Lasers.All(), nil)
	src.Moments, src.Science = moments.New(nil, nil), science.New(nil, nil)
	poor := Open(src, d.own.Kept(), d.kept, d.books, d.log)
	poor.Show(Lasers)
	same(t, "no origin", len(poor.TheLasers().Told), 0)
	same(t, "no story", poor.TheLasers().Steps, "")
	behind := len(poor.Figures().Body)
	d.Show(Lasers)
	same(t, "nothing said of the borders", behind < len(d.Figures().Body), true)
	poor.SeeLaser("ruby")
	of := poor.TheLasers().One
	same(t, "no bands", len(of.Bands), 0)
	same(t, "no links", len(of.Links), 0)
	same(t, "the harm still", of.Harm, src.Lasers.One("ruby").Harm())
	same(t, "the credits still", poor.Head().Credit != "", true)

	undated := *src.Lasers.One("ruby")
	undated.Firsts = nil
	src = testkit.Sources()
	src.Lasers = lasers.New([]lasers.Family{undated}, nil)
	poor = Open(src, d.own.Kept(), d.kept, d.books, d.log)
	poor.SeeLaser("ruby")
	same(t, "one with no year leads to its first moment", len(poor.TheLasers().One.Links), 3)
}
