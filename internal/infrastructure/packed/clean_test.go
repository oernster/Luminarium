package packed

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"luminarium/internal/domain/collection"
	"luminarium/internal/domain/kinds"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/science"
)

// notices are the words that every page of an object has for what its record says it is: none
// for an original.
var notices = map[string]string{
	"original": "", "a type, not a museum piece": "Not a museum piece", "a lamp in use, not a museum piece": "Not a museum piece", "patent model": "Patent model", "tomb model": "Tomb model", "model": "Mock-up",
	"original experimental model": "Experimental model", "prototype": "Prototype", "modern craft, not a museum piece": "Modern craft", "modern make of an old type": "Modern make",
}

// faultyObject is what is wrong with how an object is told (FR-041 to FR-044).
func faultyObject(o collection.Object) (wrong []string) {
	say := func(form string, of ...any) { wrong = append(wrong, fmt.Sprintf(form, of...)) }
	if o.Name == "" || o.Record == "" || o.Picture == nil || !strings.HasPrefix(o.Page, "http") {
		say("its record is %q, %q at %q", o.Name, o.Record, o.Page)
	}
	if o.Dated && o.Date == "" {
		say("it is dated %d and has no date", o.Year)
	}
	if word, known := notices[o.Is]; !known || o.Notice != word {
		say("it is %q and says %q", o.Is, o.Notice)
	}
	if strings.Contains(o.Is, "not a museum piece") && o.Museum != "" {
		say("it is no museum's and is in %q", o.Museum)
	}
	for _, s := range []string{o.Name, o.Maker, o.Date, o.Place, o.Materials, o.Size, o.Museum, o.Number} {
		if s != strings.TrimSpace(s) || strings.ContainsAny(s, "<>\n") || strings.Contains(s, "  ") {
			say("a box says %q", s)
		}
	}
	if o.Words != nil {
		for _, s := range o.Words.Sentences {
			if strings.Contains(s, "on view") || strings.Contains(s, "on display") {
				say("it is said to be shown now: %q", s)
			}
		}
	}
	return wrong
}

// FR-038, FR-041 to FR-044: every object is told as its record has it, in the order of the dates; 63
// carry the word for what is no original.
func TestTheObjectsAreClean(t *testing.T) {
	t.Parallel()
	said, last, marked := map[string]bool{}, -100000, 0
	for _, o := range load(t).Collection.Objects.All() {
		for _, w := range faultyObject(o) {
			t.Errorf("%s: %s", o.ID, w)
		}
		if o.Dated && o.Year < last {
			t.Errorf("%s is of %d, after %d", o.ID, o.Year, last)
		}
		if said[o.Is] = true; o.Dated {
			last = o.Year
		}
		if o.Notice != "" {
			marked++
		}
	}
	for is := range notices {
		if !said[is] {
			t.Errorf("none is %q", is)
		}
	}
	if marked != 63 {
		t.Errorf("%d carry a word", marked)
	}
}

// Each fault is found where it is planted.
func TestAFaultInAnObjectIsFound(t *testing.T) {
	t.Parallel()
	good := *load(t).Collection.Objects.One("cleveland-museum-of-art-2017-13")
	if wrong := faultyObject(good); len(wrong) != 0 || !good.Dated {
		t.Fatalf("it has a fault to begin with: %q", wrong)
	}
	for name, plant := range map[string]func(*collection.Object){
		"no terms":         func(o *collection.Object) { o.Record = "" },
		"no page":          func(o *collection.Object) { o.Page = "" },
		"no date":          func(o *collection.Object) { o.Date = "" },
		"a model":          func(o *collection.Object) { o.Is = "patent model" },
		"a word alone":     func(o *collection.Object) { o.Notice = "Mock-up" },
		"no photograph":    func(o *collection.Object) { o.Picture = nil },
		"a mark":           func(o *collection.Object) { o.Materials = "<i>glass</i>" },
		"a loose end":      func(o *collection.Object) { o.Size = "3 cm " },
		"no museum's":      func(o *collection.Object) { o.Is, o.Notice = "a type, not a museum piece", "Not a museum piece" },
		"said to be shown": func(o *collection.Object) { w := *o.Words; w.Sentences = []string{"It is on view."}; o.Words = &w },
	} {
		bad := good
		plant(&bad)
		if len(faultyObject(bad)) == 0 {
			t.Errorf("%s goes unseen", name)
		}
	}
}

// FR-011, FR-020, FR-032, FR-035, FR-045, FR-053, FR-060: whatever has a page has something told on it
// with its source; each group has something in it.
func TestWhateverHasAPageIsToldOf(t *testing.T) {
	t.Parallel()
	all := load(t)
	told := map[string]int{}
	for _, k := range all.Kinds.Kinds.All() {
		if told[k.ID] = len(k.Words); k.Driven == "" || k.From == "" || k.Line == "" || (len(k.Ways) == 0) != (all.Kinds.BranchOf(k.ID) == kinds.Sources) {
			t.Errorf("%s is driven by %q, its light is from %q and it has %d ways", k.ID, k.Driven, k.From, len(k.Ways))
		}
	}
	for _, m := range all.Mechanisms.All() {
		told["how "+m.ID] = len(m.Explains)
	}
	for _, m := range all.Moments.All() {
		told["when "+m.ID] = len(m.Words)
	}
	for _, p := range all.People.All() {
		told["who "+p.ID] = len(p.Words)
	}
	for _, p := range all.Science.All() {
		told["why "+p.ID] = len(p.Words)
	}
	for _, f := range all.Lasers.All() {
		told["laser "+f.ID] = len(f.Words)
	}
	for _, v := range all.Lasers.Talk.All() {
		told["lasers: "+v.ID] = len(v.Words)
	}
	for _, v := range all.Pixels.All() {
		told["layout "+v.ID] = len(v.Words)
	}
	for _, b := range all.Spectrum.All() {
		told["band "+b.ID] = min(len(b.Is), len(b.Made), len(b.Detected), len(b.Used), len(b.Harm), len(b.Air))
	}
	for who, n := range told {
		if n == 0 {
			t.Errorf("%s: nothing is told of it", who)
		}
	}
	for g := range science.Groups {
		if len(all.Science.Of(g)) == 0 {
			t.Errorf("no principle is one of %q", g)
		}
	}
	for _, f := range all.Kinds.Families.All() {
		if len(all.Kinds.Of(f.ID)) == 0 {
			t.Errorf("no kind is of %s", f.ID)
		}
	}
}

// pictured says that a kind has something to show: an object, a photograph of its own, a drawing of
// how it works, the way its pixels lie or a principle that is drawn.
func pictured(all All, k kinds.Kind) bool {
	return k.Object != "" || k.Picture != nil || len(k.Layouts) > 0 || len(k.Principles) > 0 ||
		slices.ContainsFunc(k.Mechanisms, func(id string) bool { return all.Mechanisms.Drawn(id) != nil })
}

// FR-022, FR-053, FR-055: a kind says which object it shows where there is one; those with nothing
// to show are known by name, so that none gets an empty box unseen; a disputed credit stands with
// each of those it is given to.
func TestWhatIsNotHeld(t *testing.T) {
	t.Parallel()
	all := load(t)
	var bare []string
	for _, k := range all.Kinds.Kinds.All() {
		if held := all.Collection.OfKind(k.ID); (k.Object == "") != (len(held) == 0) || k.Object != "" && k.Picture != nil {
			t.Errorf("%s shows %q of %d", k.ID, k.Object, len(held))
		}
		if !pictured(all, k) {
			bare = append(bare, k.ID)
		}
	}
	if want := []string{"fed", "electrowetting", "retinal"}; !slices.Equal(bare, want) {
		t.Errorf("nothing shows %v", bare)
	}
	for _, id := range []string{"townes", "gould", "schawlow", "maiman"} {
		if p := all.People.One(id); p == nil || p.Disputed == "" || len(p.Credit) == 0 {
			t.Errorf("%s: %+v", id, p)
		}
	}
	for _, id := range []string{"holonyak", "maiman", "ritter", "yablochkov"} {
		if all.People.One(id).Portrait != nil {
			t.Errorf("a doubted portrait of %s", id)
		}
	}
	if m := all.Mechanisms.One("colour_epaper"); len(m.Steps) != 0 || m.Stages == 0 {
		t.Errorf("no source tells the steps of %s and it has %d", mechanisms.Style(m.Name), len(m.Steps))
	}
}

// FR-030, FR-033, FR-034: the bands go from the longest waves to the shortest; the colours leave no
// gap; every band but one has its borders from several sources.
func TestTheSpectrum(t *testing.T) {
	t.Parallel()
	all := load(t).Spectrum
	bands := all.All()
	for i, b := range bands {
		if i > 0 && b.Axis.From > bands[i-1].Axis.From {
			t.Errorf("%s comes after %s", b.ID, bands[i-1].ID)
		}
		if n := len(all.Of(b.ID)); n < 2 && b.ID != "terahertz" {
			t.Errorf("%s has the borders of %d sources", b.ID, n)
		}
	}
	for i, h := range all.Hues {
		if h.To <= h.From || i > 0 && h.From != all.Hues[i-1].To {
			t.Errorf("%s runs from %d to %d", h.Name, h.From, h.To)
		}
	}
	if h := all.Hue(550e-9); h == nil || h.Name != "green" {
		t.Errorf("550 nm is %+v", h)
	}
}
