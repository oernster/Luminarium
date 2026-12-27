package packed

import (
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/moments"
	"luminarium/internal/domain/science"
)

// load is what is built in.
func load(t *testing.T) All {
	t.Helper()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// FR-020, FR-024, FR-029, FR-032, FR-035, FR-038, FR-045, FR-053, FR-060, FR-090, FR-091: what is built in reads and
// holds together; whatever is said to be photographed is.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	all := load(t)
	for what, c := range map[string]struct{ got, want int }{
		"families of sources": {len(all.Kinds.FamiliesOf(kinds.Sources)), 11}, "families of displays": {len(all.Kinds.FamiliesOf(kinds.Displays)), 8},
		"kinds of source": {len(all.Kinds.In(kinds.Sources)), 59}, "kinds of display": {len(all.Kinds.In(kinds.Displays)), 39},
		"objects": {len(all.Collection.Objects.All()), 207}, "mechanisms": {len(all.Mechanisms.All()), 32}, "layouts": {len(all.Pixels.All()), 8}, "bands": {len(all.Spectrum.All()), 8},
		"lasers": {len(all.Lasers.All()), 18}, "moments": {len(all.Moments.All()), 110}, "stories": {len(all.Moments.Stories.All()), 4}, "people": {len(all.People.Houses(false)), 45},
		"houses": {len(all.People.Houses(true)), 10}, "principles": {len(all.Science.All()), 50}, "glasses": {len(all.Glasses), 5},
		"components": {len(all.Optics.All()), 24}, "detectors": {len(all.Detectors.All()), 20},
	} {
		if c.got != c.want {
			t.Errorf("%d %s, not %d", c.got, what, c.want)
		}
	}
	waits := lacking(t)
	photographed := func(key string, there bool) {
		if waits[key] {
			return
		}
		for _, small := range []bool{true, false} {
			if _, err := Picture(key, small); there && err != nil {
				t.Errorf("%s: %v", key, err)
			}
		}
	}
	for _, o := range all.Collection.Objects.All() {
		photographed(o.ID, o.Picture != nil)
	}
	for _, k := range all.Kinds.Kinds.All() {
		photographed(k.Photograph(), k.Picture != nil)
	}
	for _, p := range all.People.All() {
		photographed(p.Photograph(), p.Portrait != nil)
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
}

// lacking are the photographs that a working copy still waits for, as packluminarium -lacking names
// them in a folder no repository holds; there are none in a clone.
func lacking(t *testing.T) map[string]bool {
	t.Helper()
	named, err := os.ReadFile("../../../build/lacking.txt")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, key := range strings.Fields(string(named)) {
		out[key] = true
	}
	t.Logf("%d photographs are still waited for", len(out))
	return out
}

// folder is a whole set of empty lists with one file in the place of its own.
func folder(name, body string) fstest.MapFS {
	in := fstest.MapFS{}
	for _, f := range Lists {
		in[f] = &fstest.MapFile{Data: []byte("[]")}
	}
	in[name] = &fstest.MapFile{Data: []byte(body)}
	return in
}

// Files that are missing, no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := Read(folder(MomentsFile, `[{"ID": "a", "Region": "Europe", "Sort": "making"}]`)); err != nil {
		t.Errorf("good data: %v", err)
	}
	drawn := func(steps, stage string) fstest.MapFS {
		in := folder(MechanismsFile, `[{"ID": "led", "Stages": 1, "Steps": [`+steps+`]}]`)
		in[Geometry+"/led.json"] = &fstest.MapFile{Data: []byte(stage)}
		return in
	}
	if _, err := Read(drawn(`{"Stages": [1]}`, `[{"Surfaces": [{"Pattern": "plain"}], "Lines": [{"Style": "wire", "Points": [[0, 0], [1, 1]]}]}]`)); err != nil {
		t.Errorf("a good drawing: %v", err)
	}
	for what, in := range map[string]fstest.MapFS{
		"no files": {}, "no data": folder(ObjectsFile, "{"), "a misspelt field": folder(ObjectsFile, `[{"Nmae": "a"}]`), "a family": folder(KindsFile, `[{"ID": "a", "Family": "b"}]`), "no family": folder(KindsFile, `[{"ID": "a"}]`),
		"a way of a source": folder(FamiliesFile, `[{"ID": "a", "Way": 1}]`), "a display without a way": folder(FamiliesFile, `[{"ID": "a", "Branch": 1}]`), "an object": folder(FamiliesFile, `[{"ID": "a", "Object": "b"}]`),
		"an object of a family": folder(GroupsFile, `[{"ID": "a", "Object": "b"}]`), "an object of no family": folder(ObjectsFile, `[{"ID": "a"}]`),
		"a sort of event": folder(MomentsFile, `[{"ID": "a", "Region": "Europe", "Sort": "dreamt"}]`), "no sort": folder(MomentsFile, `[{"ID": "a", "Region": "Europe"}]`),
		"a moment": folder(StoriesFile, `[{"ID": "a", "Moments": ["b"]}]`), "an empty story": folder(StoriesFile, `[{"ID": "a"}]`), "an experiment": folder(PrinciplesFile, `[{"ID": "a", "Experiment": "b"}]`),
		"a group": folder(PrinciplesFile, `[{"ID": "a", "Group": 9}]`), "a mechanism": folder(LasersFile, `[{"ID": "a", "Mechanism": "b"}]`), "a laser off the axis": folder(LasersFile, `[{"ID": "a", "Lies": [{}]}]`),
		"a band off the axis": folder(BandsFile, `[{"ID": "a"}]`), "a band": folder(BordersFile, `[{"ID": "a", "Of": [{"Band": "b"}]}]`), "a pattern of a pixel": folder(PixelsFile, `[{"ID": "a", "Parts": [{"Name": "red", "Pattern": "stars"}]}]`),
		"a component without a principle": folder(OpticsFile, `[{"ID": "a", "Key": "k"}]`), "a principle of a component": folder(OpticsFile, `[{"ID": "a", "Key": "k", "Principles": ["b"]}]`), "a formula that is not there": folder(OpticsFile, `[{"ID": "a", "Key": "k", "Principles": [""], "Shows": "b"}]`),
		"a component without a key": folder(OpticsFile, `[{"ID": "a", "Principles": [""]}]`),
		"a detector without a band": folder(DetectorsFile, `[{"ID": "a", "Key": "k"}]`), "a band of a detector": folder(DetectorsFile, `[{"ID": "a", "Key": "k", "Bands": ["b"]}]`), "a detector without a key": folder(DetectorsFile, `[{"ID": "a", "Bands": [""]}]`),
		"no drawing": folder(MechanismsFile, `[{"ID": "a", "Stages": 1}]`), "too few stages": drawn("", "[]"), "no such stage": drawn(`{"Stages": [2]}`, "[{}]"),
		"a pattern": drawn("", `[{"Surfaces": [{"Pattern": "stars"}]}]`), "a style": drawn("", `[{"Lines": [{"Style": "rope", "Points": [[0, 0], [1, 1]]}]}]`), "a line of one point": drawn("", `[{"Lines": [{"Style": "wire", "Points": [[0, 0]]}]}]`),
	} {
		if _, err := Read(in); !errors.Is(err, ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
	}
}

// FR-024, FR-028: fifteen mechanisms are drawn by stages, each with what a page of it needs. The
// sentence that misfits its stage is nowhere.
func TestTheDrawings(t *testing.T) {
	t.Parallel()
	all, staged := load(t), 0
	for _, m := range all.Mechanisms.All() {
		drawn := all.Mechanisms.Drawn(m.ID)
		if drawn != nil {
			staged++
		}
		for _, s := range drawn {
			if s.Name == "" || len(s.Surfaces) == 0 || len(s.Labels) == 0 {
				t.Errorf("%s: stage %q has %d surfaces and %d labels", m.ID, s.Name, len(s.Surfaces), len(s.Labels))
			}
			for _, p := range s.Surfaces {
				if raw, err := hex.DecodeString(p.Colour); err != nil || len(raw) != 3 {
					t.Errorf("%s: %s is %q", m.ID, p.Name, p.Colour)
				}
			}
		}
	}
	if staged != 15 {
		t.Errorf("%d are drawn by stages", staged)
	}
	for _, s := range all.Mechanisms.One("twisted_nematic").At(2) {
		if slices.ContainsFunc(s.Words.Sentences, func(w string) bool {
			return w == "This induces the rotation of the polarization of the incident light, and the device appears gray."
		}) {
			t.Error("the drawing shows light come out beside words that call the device gray")
		}
	}
}

// FR-046, FR-048, FR-050, FR-051: the moments stand by date; each sort of event has one; the maser
// is before the laser; two dates are two.
func TestTheMoments(t *testing.T) {
	t.Parallel()
	all := load(t).Moments
	seen, other := map[string]bool{}, 0
	for _, m := range all.All() {
		if seen[m.Sort] = true; m.Date == "" {
			t.Errorf("%s has no date", m.ID)
		}
		for _, o := range m.Others {
			other++
			if o.Date == "" || o.Date == m.Date || o.Words.From.Name == "" {
				t.Errorf("%s: the other date is %q of %q", m.ID, o.Date, o.Words.From.Name)
			}
		}
	}
	for _, s := range moments.Sorts {
		if !seen[s] {
			t.Errorf("there is no %s", s)
		}
	}
	maser := all.One("first-ammonia-maser")
	if other == 0 || maser == nil || maser.Date != "1953" || len(maser.Others) != 1 || maser.Others[0].Date != "1954" {
		t.Errorf("the first maser is %+v", maser)
	}
	for _, s := range all.Stories.All() {
		last := -10000
		for _, id := range s.Moments {
			if m := all.One(id); m.Year < last {
				t.Errorf("%s: %s is of %d, after %d", s.ID, id, m.Year, last)
			} else {
				last = m.Year
			}
		}
	}
	first := slices.Index(all.Stories.One("maser-and-laser").Moments, "first-ammonia-maser")
	if first < 0 || first > slices.Index(all.Stories.One("maser-and-laser").Moments, "first-laser-fires") {
		t.Error("the laser is told before the maser")
	}
}

// FR-025, FR-062: no figure stands without what it is of, what it was measured at and by whom; none
// of light for each watt is called an efficiency.
func TestAFigureIsNeverAlone(t *testing.T) {
	t.Parallel()
	efficacy := 0
	for _, f := range load(t).Science.Figures.All() {
		if f.Thing == "" || f.Quantity == "" || f.Value == "" || f.Of == "" || f.Given == "" || f.From.Name == "" || f.From.Licence == "" {
			t.Errorf("%s: %+v", f.ID, f)
		}
		if f.Quantity == science.Efficacy {
			efficacy++
			if f.Unit != "lm/W" {
				t.Errorf("%s is in %q", f.ID, f.Unit)
			}
		}
	}
	if efficacy == 0 {
		t.Error("no figure is of light for each watt")
	}
}
