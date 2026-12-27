package science

import (
	"slices"
	"strings"
)

// Part is a piece of a formula as it is drawn: Text on the line with Under lowered after it; where
// there is no text, a fraction with Up over Down.
type Part struct {
	Text, Under string
	Up, Down    []Part
}

// over is the sign of a fraction; signs are what stands between the terms of a formula.
const over = " / "

var signs = []string{" = ", " ≈ ", " ∝ ", " × ", " + ", " − "}

// Parts is a formula in its pieces, in their order (FR-061).
func (f *Formula) Parts() []Part { return row(f.Text, f.Letters) }

// Parts is a letter in its pieces.
func (l Letter) Parts() []Part { return lowered(l.Letter, []Letter{l}) }

// split is words cut at each of some signs that stands in no brackets, with the signs between.
func split(words string, at ...string) (out []string) {
	from, depth := 0, 0
	for i, r := range words {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		}
		if s := slices.IndexFunc(at, func(s string) bool { return strings.HasPrefix(words[i:], s) }); s >= 0 && depth == 0 {
			out = append(out, words[from:i], at[s])
			from = i + len(at[s])
		}
	}
	return append(out, words[from:])
}

// bare is words without the brackets round all of them.
func bare(words string) string {
	if !strings.HasPrefix(words, "(") || !strings.HasSuffix(words, ")") {
		return words
	}
	depth := 0
	for i, r := range words {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 && i < len(words)-1 {
			return words // the first bracket ends before the last one
		}
	}
	return words[1 : len(words)-1]
}

// row is what stands beside each other.
func row(words string, letters []Letter) (out []Part) {
	for i, w := range split(words, signs...) {
		if i%2 == 1 {
			out = append(out, Part{Text: w})
			continue
		}
		out = append(out, term(w, letters)...)
	}
	return out
}

// term is one that has no sign: a fraction or what is on the line. The brackets round a fraction
// say nothing that its line does not.
func term(words string, letters []Letter) []Part {
	for _, w := range []string{words, bare(words)} {
		if cut := split(w, over); len(cut) > 1 {
			return []Part{{Up: row(bare(cut[0]), letters), Down: row(bare(cut[2]), letters)}}
		}
	}
	return lowered(words, letters)
}

// lowered is a piece on the line. Of a letter such as θ(c) what is in its brackets stands lower;
// any other brackets stay.
func lowered(words string, letters []Letter) (out []Part) {
	for _, l := range letters {
		name, under, ok := strings.Cut(strings.TrimSuffix(l.Letter, ")"), "(")
		before, after, found := strings.Cut(words, l.Letter)
		if !ok || !found {
			continue
		}
		if before != "" {
			out = lowered(before, letters)
		}
		out = append(out, Part{Text: name, Under: under})
		if after != "" {
			out = append(out, lowered(after, letters)...)
		}
		return out
	}
	return []Part{{Text: words}}
}
