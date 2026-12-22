// Command stagedsrl grades a text-to-record extractor in three places: did it
// ask the right questions about a sentence, did it point at the right words,
// and did the stored record keep what those answers said. All sentences and
// extractor outputs are invented fixtures. No model is called. The two
// converters are real code, so the conversion loss is computed, not scripted.
package main

import (
	"fmt"
	"strings"
)

// QA is one question about one verb, answered by words in the sentence.
type QA struct {
	Verb   string // base form of the verb the question is about
	Slot   string // who, what, or when
	Modal  string // "may", when the question carries it
	Text   string // the question as a person would read it
	Answer Span
}

// Span is a half-open byte range into the source sentence.
type Span struct{ Start, End int }

// Record is the flat row a downstream system would store.
type Record struct {
	Who, Verb, What string
	Modal, When     string // qualifiers; empty when the converter drops them
}

// Case pairs reference answers with what the extractor returned.
type Case struct {
	ID       string
	Sentence string
	Want     []QA
	Got      []QA
}

// at locates answer text in a sentence so every answer keeps its offsets.
func at(sentence, text string) Span {
	i := strings.Index(sentence, text)
	if i < 0 {
		panic("fixture answer is not in its sentence: " + text)
	}
	return Span{i, i + len(text)}
}

func (s Span) in(sentence string) string { return sentence[s.Start:s.End] }

func (s Span) overlaps(o Span) bool { return s.Start < o.End && o.Start < s.End }

// Converter turns question-answer pairs into records, one per verb.
type Converter func(sentence string, qas []QA) []Record

// flat stores records in a table with no column for qualifiers.
func flat(sentence string, qas []QA) []Record {
	records := qualified(sentence, qas)
	for i := range records {
		records[i] = dropQualifiers(records[i])
	}
	return records
}

// dropQualifiers is the write-side bug: only three columns to land in.
func dropQualifiers(r Record) Record {
	return Record{Who: r.Who, Verb: r.Verb, What: r.What}
}

// happened is the read-side check: a "may" row is a policy, not an event.
func happened(r Record) bool {
	return r.Modal == ""
}

// qualified also keeps the "may" from the question and the "when" answer.
// It builds one record per verb, so a verb used twice in a sentence would merge.
func qualified(sentence string, qas []QA) []Record {
	var out []Record
	index := map[string]int{}
	for _, qa := range qas {
		i, ok := index[qa.Verb]
		if !ok {
			i = len(out)
			index[qa.Verb] = i
			out = append(out, Record{Verb: qa.Verb})
		}
		r := &out[i]
		if qa.Modal != "" {
			r.Modal = qa.Modal
		}
		switch text := qa.Answer.in(sentence); qa.Slot {
		case "who":
			r.Who = text
		case "what":
			r.What = text
		case "when":
			r.When = text
		}
	}
	return out
}

// sameQuestion matches on the verb, the slot, and the modal, never on wording.
// "Who may refund something?" and "Who refunded something?" must not match.
func sameQuestion(a, b QA) bool {
	return a.Verb == b.Verb && a.Slot == b.Slot && a.Modal == b.Modal
}

// find returns the matching question from a list, if there is one.
func find(list []QA, q QA) (QA, bool) {
	for _, x := range list {
		if sameQuestion(x, q) {
			return x, true
		}
	}
	return QA{}, false
}

// invented lists extractor questions that no reference question matches.
func invented(c Case) []QA {
	var out []QA
	for _, got := range c.Got {
		if _, ok := find(c.Want, got); !ok {
			out = append(out, got)
		}
	}
	return out
}

// failures lists everything wrong with one sentence, earliest stage first.
// The record is graded only when the questions and answers are clean.
func failures(c Case, convert Converter) []string {
	var out []string
	for _, want := range c.Want {
		if _, asked := find(c.Got, want); !asked {
			out = append(out, "question: never asked "+quote(want.Text))
		}
	}
	for _, extra := range invented(c) {
		out = append(out, "question: invented "+quote(extra.Text))
	}
	for _, want := range c.Want {
		if got, asked := find(c.Got, want); asked && got.Answer != want.Answer {
			out = append(out, "answer: "+quote(got.Answer.in(c.Sentence))+
				", want "+quote(want.Answer.in(c.Sentence)))
		}
	}
	if len(out) > 0 {
		return out
	}
	if lost := lostInConversion(c.Sentence, c.Got, convert); len(lost) > 0 {
		out = append(out, "record: lost "+strings.Join(lost, " and "))
	}
	return out
}

// lostInConversion lists what the questions and answers said that the record
// does not say in the matching column.
func lostInConversion(sentence string, qas []QA, convert Converter) []string {
	stored := map[string]Record{}
	for _, r := range convert(sentence, qas) {
		stored[r.Verb] = r
	}
	var lost []string
	for _, qa := range qas {
		r := stored[qa.Verb] // a dropped record reads as all columns empty
		if qa.Modal != r.Modal && !contains(lost, quote(qa.Modal)) {
			lost = append(lost, quote(qa.Modal))
		}
		column := map[string]string{"who": r.Who, "what": r.What, "when": r.When}
		if text := qa.Answer.in(sentence); column[qa.Slot] != text {
			lost = append(lost, quote(text))
		}
	}
	return lost
}

// Report counts each stage over its own denominator.
type Report struct {
	Asked, Questions  int // reference questions the extractor asked
	Exact, Near       int // answers to asked questions: exact, or overlapping
	Kept, Convertible int // clean sentences, and how many kept everything
	Invented          int // extractor questions with no reference question
	Failures          map[string][]string
}

func evaluate(cases []Case, convert Converter) Report {
	r := Report{Failures: map[string][]string{}}
	for _, c := range cases {
		r.Invented += len(invented(c))
		for _, want := range c.Want {
			r.Questions++
			got, asked := find(c.Got, want)
			switch {
			case !asked:
				continue
			case got.Answer == want.Answer:
				r.Exact++
			case got.Answer.overlaps(want.Answer):
				r.Near++
			}
			r.Asked++
		}
		found := failures(c, convert)
		r.Failures[c.ID] = found
		// A clean sentence, or one that failed only at the record, reached it.
		if len(found) == 0 {
			r.Convertible++
			r.Kept++
		} else if strings.HasPrefix(found[0], "record:") {
			r.Convertible++
		}
	}
	return r
}

// count answers "how many rows for this verb?", with an optional filter.
func count(records []Record, verb string, keep func(Record) bool) int {
	n := 0
	for _, r := range records {
		if r.Verb == verb && (keep == nil || keep(r)) {
			n++
		}
	}
	return n
}

func quote(s string) string { return `"` + s + `"` }

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// fixtures returns five invented support sentences, with planted
// failures at each stage, one disputed boundary, and one clean pass.
func fixtures() []Case {
	const (
		refund  = "Billing may refund the deposit after an audit."
		restart = "The on-call engineer restarted the queue."
		lease   = "Northwind bought the warehouse that Contoso leased."
		logs    = "The contractor deleted the logs and disabled the alerts."
		ticket  = "Support closed the ticket."
	)
	qa := func(s, verb, slot, modal, text, answer string) QA {
		return QA{Verb: verb, Slot: slot, Modal: modal, Text: text, Answer: at(s, answer)}
	}
	refundQA := []QA{
		qa(refund, "refund", "who", "may", "Who may refund something?", "Billing"),
		qa(refund, "refund", "what", "may", "What may someone refund?", "the deposit"),
		qa(refund, "refund", "when", "may", "When may someone refund something?", "after an audit"),
	}
	restartQA := []QA{
		qa(restart, "restart", "who", "", "Who restarted something?", "The on-call engineer"),
		qa(restart, "restart", "what", "", "What was restarted?", "the queue"),
	}
	buyQA := []QA{
		qa(lease, "buy", "who", "", "Who bought something?", "Northwind"),
		qa(lease, "buy", "what", "", "What was bought?", "the warehouse"),
	}
	leaseWho := qa(lease, "lease", "who", "", "Who leased something?", "Contoso")
	leaseWhat := qa(lease, "lease", "what", "", "What was leased?", "the warehouse")
	leaseWrong := leaseWho
	leaseWrong.Answer = at(lease, "Northwind")

	deleteQA := []QA{
		qa(logs, "delete", "who", "", "Who deleted something?", "The contractor"),
		qa(logs, "delete", "what", "", "What was deleted?", "the logs"),
	}
	// The sentence never mentions a sale. The answer is fluent and made up.
	sellQA := qa(lease, "sell", "who", "", "Who sold something?", "Contoso")
	disableQA := []QA{
		qa(logs, "disable", "who", "", "Who disabled something?", "The contractor"),
		qa(logs, "disable", "what", "", "What was disabled?", "the alerts"),
	}

	closeQA := []QA{
		qa(ticket, "close", "who", "", "Who closed something?", "Support"),
		qa(ticket, "close", "what", "", "What was closed?", "the ticket"),
	}
	shortBoundary := closeQA[1]
	shortBoundary.Answer = at(ticket, "ticket")

	return []Case{
		{"refund", refund, refundQA, refundQA},
		{"restart", restart, restartQA, restartQA},
		{"lease", lease, join(buyQA, leaseWho, leaseWhat), join(buyQA, leaseWrong, leaseWhat, sellQA)},
		{"logs", logs, join(deleteQA, disableQA...), deleteQA},
		{"ticket", ticket, closeQA, []QA{closeQA[0], shortBoundary}},
	}
}

// join copies before appending so fixtures never share a backing array.
func join(head []QA, tail ...QA) []QA {
	return append(append([]QA{}, head...), tail...)
}

func main() {
	cases := fixtures()
	converters := []struct {
		name string
		fn   Converter
	}{{"flat", flat}, {"qualified", qualified}}

	for _, cv := range converters {
		r := evaluate(cases, cv.fn)
		fmt.Printf("converter: %s\n", cv.name)
		fmt.Printf("  questions asked                    %d/%d\n", r.Asked, r.Questions)
		fmt.Printf("  questions invented                 %d\n", r.Invented)
		fmt.Printf("  answers exactly right              %d/%d (%d more overlap: send to review)\n", r.Exact, r.Asked, r.Near)
		fmt.Printf("  sentences whose record kept it all %d/%d\n", r.Kept, r.Convertible)
		for _, c := range cases {
			found := r.Failures[c.ID]
			if len(found) == 0 {
				found = []string{"pass"}
			}
			fmt.Printf("    %-8s %s\n", c.ID, strings.Join(found, "; "))
		}
		fmt.Println()
	}

	c := cases[0]
	fmt.Println(c.Sentence)
	for _, qa := range c.Got {
		fmt.Printf("  %-36s %q [%d:%d]\n", qa.Text, qa.Answer.in(c.Sentence), qa.Answer.Start, qa.Answer.End)
	}
	for _, cv := range converters {
		rows := cv.fn(c.Sentence, c.Got)
		fmt.Printf("%s record: %+v\n", cv.name, rows[0])
		fmt.Printf("  refunds found, any refund row:     %d\n", count(rows, "refund", nil))
		fmt.Printf("  refunds found, happened rows only: %d\n", count(rows, "refund", happened))
	}
}
