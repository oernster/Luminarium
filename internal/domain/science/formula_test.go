package science

import (
	"strings"
	"testing"
)

// shown writes the pieces of a formula: what is lowered after _, a fraction between brackets.
func shown(of []Part) string {
	var out strings.Builder
	for _, p := range of {
		out.WriteString(p.Text)
		if p.Under != "" {
			out.WriteString("_" + p.Under)
		}
		if p.Up != nil {
			out.WriteString("[" + shown(p.Up) + "|" + shown(p.Down) + "]")
		}
	}
	return out.String()
}

// FR-061: a formula is cut where it is divided; what is in brackets after a letter of its own stands
// lower and any other brackets stay.
func TestAFormulaInItsPieces(t *testing.T) {
	t.Parallel()
	letters := func(all ...string) (out []Letter) {
		for _, l := range all {
			out = append(out, Letter{Letter: l})
		}
		return out
	}
	for text, want := range map[string]struct {
		letters []Letter
		shown   string
	}{
		"λ = v / f":                   {letters("λ", "v", "f"), "λ = [v|f]"},
		"E = h f = h c / λ":           {letters("E"), "E = h f = [h c|λ]"},
		"sin θ(c) = n₂ / n₁":          {letters("θ(c)", "n₁"), "sin θ_c = [n₂|n₁]"},
		"1 / s(o) + 1 / s(i) = 1 / f": {letters("s(o)", "s(i)", "f"), "[1|s_o] + [1|s_i] = [1|f]"},
		"L = c / (n Δf)":              {letters("L"), "L = [c|n Δf]"},
		"QE = (R / λ) × (h c / e)":    {letters("QE"), "QE = [R|λ] × [h c|e]"},
		"B(λ, T) = (2 h c² / λ⁵) × 1 / (exp(h c / (λ k T)) − 1)": {letters("B", "T"), "B(λ, T) = [2 h c²|λ⁵] × [1|exp(h c / (λ k T)) − 1]"},
		"A = θ(m) x (a) y (b)": {letters("θ(m)"), "A = θ_m x (a) y (b)"},
		"A = (a) y (b)":        {nil, "A = (a) y (b)"},
	} {
		if got := shown((&Formula{Text: text, Letters: want.letters}).Parts()); got != want.shown {
			t.Errorf("%s is %s, not %s", text, got, want.shown)
		}
	}
	if got := shown(Letter{Letter: "θ(c)"}.Parts()); got != "θ_c" {
		t.Errorf("a letter is %s", got)
	}
}
