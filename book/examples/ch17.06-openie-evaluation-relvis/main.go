// Command regrade scores one frozen set of extracted facts with three graders.
// Neither the extractor output nor the reference facts change, so every point
// the score moves belongs to the grader. It then prints the pairs the lenient
// grader newly accepts, with the source, the reference fact, and what the
// repaired grader says. All data is invented and no model is called.
package main

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

// Tuple is one extracted fact by position: who, relation, what, extra detail.
type Tuple [4]string

func (t Tuple) text() string { return strings.Join(t[:], " ") }

func (t Tuple) String() string {
	parts := t[:]
	if t[3] == "" {
		parts = t[:3]
	}
	return "(" + strings.Join(parts, " | ") + ")"
}

// Case is one source sentence with reference facts and extracted facts.
type Case struct {
	Sentence  string
	Reference []Tuple
	Extracted []Tuple
}

// Grader is a versioned matching policy. Its version belongs beside the score.
type Grader struct {
	Version string
	Match   func(want, got Tuple) bool
}

const articles = "a an the"
const small = "a an the is are does do not may" // bug 1: drops "not" and "may"

func lenient(want, got Tuple) bool { // bug 2: sorting forgets who did what to whom
	return sorted(drop(want.text(), small)) == sorted(drop(got.text(), small))
}

// repaired drops only "a", "an", and "the", and compares each position.
func repaired(want, got Tuple) bool {
	for i := range want {
		if drop(want[i], articles) != drop(got[i], articles) {
			return false
		}
	}
	return true
}

// exact wants the same text in every position.
func exact(want, got Tuple) bool { return want == got }

var (
	exactV1    = Grader{"exact-v1", exact}
	lenientV2  = Grader{"lenient-v2", lenient}
	repairedV3 = Grader{"repaired-v3", repaired}
)

// drop lowercases text and removes the ignored words.
func drop(text, ignored string) string {
	skip := words(ignored)
	var out []string
	for _, w := range strings.Fields(strings.ToLower(text)) {
		if !skip[w] {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

func sorted(text string) string {
	out := strings.Fields(text)
	sort.Strings(out)
	return strings.Join(out, " ")
}

func words(s string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(s)) {
		set[w] = true
	}
	return set
}

// Pair is one extracted fact and the reference fact it matched, if any.
type Pair struct {
	Sentence  string
	Want, Got Tuple
}

// Score holds one grader's result over the frozen output.
type Score struct {
	Matched              []Pair
	Extracted, Reference int
}

func (s Score) Precision() float64 { return float64(len(s.Matched)) / float64(s.Extracted) }
func (s Score) Recall() float64    { return float64(len(s.Matched)) / float64(s.Reference) }

// grade matches one to one: a reference fact can be claimed only once, so a
// repeated extraction earns nothing the second time.
func grade(cases []Case, g Grader) Score {
	var s Score
	for _, c := range cases {
		s.Extracted += len(c.Extracted)
		s.Reference += len(c.Reference)
		claimed := make([]bool, len(c.Reference))
		for _, got := range c.Extracted {
			for i, want := range c.Reference {
				if !claimed[i] && g.Match(want, got) {
					claimed[i] = true
					s.Matched = append(s.Matched, Pair{c.Sentence, want, got})
					break
				}
			}
		}
	}
	return s
}

// flips returns pairs the second grader accepts and the first one rejected.
func flips(before, after Score) []Pair {
	seen := map[Pair]bool{}
	for _, p := range before.Matched {
		seen[p] = true
	}
	var out []Pair
	for _, p := range after.Matched {
		if !seen[p] {
			out = append(out, p)
		}
	}
	return out
}

// lostWords names "not" or "may" when the reference has it and the extraction
// does not. It explains a rejection. It never decides that a pair is fine.
func lostWords(p Pair) []string {
	want, got := words(p.Want.text()), words(p.Got.text())
	var lost []string
	for _, w := range []string{"not", "may"} {
		if want[w] && !got[w] {
			lost = append(lost, w)
		}
	}
	return lost
}

// verdict asks the repaired grader about a pair the lenient one accepted.
func verdict(p Pair) string {
	if repaired(p.Want, p.Got) {
		return "still a match"
	}
	if lost := lostWords(p); len(lost) > 0 {
		return "REJECTED, lost: " + strings.Join(lost, ", ")
	}
	return "REJECTED, read both"
}

// opposites are pairs no grader should ever accept.
func opposites() []Pair {
	return []Pair{
		{"", Tuple{"The vendor", "does not store", "card numbers"}, Tuple{"The vendor", "does store", "card numbers"}},
		{"", Tuple{"Northwind", "audits", "Contoso"}, Tuple{"Contoso", "audits", "Northwind"}},
	}
}

// fooled counts the opposite pairs a grader wrongly accepts.
func fooled(g Grader) int {
	n := 0
	for _, p := range opposites() {
		if g.Match(p.Want, p.Got) {
			n++
		}
	}
	return n
}

// fingerprint identifies a frozen list of facts, so a score can name its inputs.
func fingerprint(cases []Case, pick func(Case) []Tuple) string {
	h := sha256.New()
	for _, c := range cases {
		fmt.Fprintf(h, "%q %q\n", c.Sentence, pick(c))
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:8]
}

func extracted(c Case) []Tuple { return c.Extracted }
func reference(c Case) []Tuple { return c.Reference }

// fixtures returns sentences from an invented vendor security document.
func fixtures() []Case {
	return []Case{
		{
			"The vendor deletes closed accounts within 30 days.",
			[]Tuple{{"The vendor", "deletes", "closed accounts", "within 30 days"}},
			[]Tuple{{"The vendor", "deletes", "closed accounts", "within 30 days"}},
		},
		{
			"The vendor encrypts the backups.",
			[]Tuple{{"The vendor", "encrypts", "the backups", ""}},
			[]Tuple{{"vendor", "encrypts", "backups", ""}},
		},
		{
			"The vendor does not store card numbers.",
			[]Tuple{{"The vendor", "does not store", "card numbers", ""}},
			[]Tuple{{"The vendor", "store", "card numbers", ""}},
		},
		{
			"Support may share logs with Contoso.",
			[]Tuple{{"Support", "may share", "logs", "with Contoso"}},
			[]Tuple{{"Support", "share", "logs", "with Contoso"}},
		},
		{
			"Auditors review access every quarter.",
			[]Tuple{{"Auditors", "review", "access", "every quarter"}},
			[]Tuple{{"Auditors", "review", "access", ""}},
		},
	}
}

func main() {
	cases := fixtures()
	fmt.Printf("output %s  reference %s  (both frozen)\n\n",
		fingerprint(cases, extracted), fingerprint(cases, reference))
	for _, g := range []Grader{exactV1, lenientV2, repairedV3} {
		s := grade(cases, g)
		fmt.Printf("%-12s matched %d/%d  precision %.2f  recall %.2f  fooled by opposites %d/%d\n",
			g.Version, len(s.Matched), s.Extracted, s.Precision(), s.Recall(), fooled(g), len(opposites()))
	}

	fmt.Printf("\npairs %s accepts and %s did not:\n", lenientV2.Version, exactV1.Version)
	for _, p := range flips(grade(cases, exactV1), grade(cases, lenientV2)) {
		fmt.Printf("  source  %s\n  want    %s\n  got     %s\n  v3 says %s\n\n",
			p.Sentence, p.Want, p.Got, verdict(p))
	}
}
