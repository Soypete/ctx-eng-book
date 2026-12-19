package main

import (
	"strings"
	"testing"
)

func caseByID(t *testing.T, id string) Case {
	t.Helper()
	for _, c := range fixtures() {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("no case %q", id)
	return Case{}
}

func first(t *testing.T, c Case, convert Converter) string {
	t.Helper()
	if f := failures(c, convert); len(f) > 0 {
		return f[0]
	}
	return ""
}

// The post's claim: every answer is right and the stored record is still wrong.
func TestRightAnswersCanMakeAWrongRecord(t *testing.T) {
	c := caseByID(t, "refund")
	for _, want := range c.Want {
		got, asked := find(c.Got, want)
		if !asked || got.Answer != want.Answer {
			t.Fatalf("%q should be asked and answered exactly", want.Text)
		}
	}
	if got := first(t, c, flat); got != `record: lost "may" and "after an audit"` {
		t.Errorf("flat: got %q", got)
	}
	if got := first(t, c, qualified); got != "" {
		t.Errorf("qualified: got %q, want pass", got)
	}
}

// Storing "may" is half the fix. The query has to read it too, and reading it
// cannot rescue a row that never stored it.
func TestNeedsBothTheColumnAndTheFilter(t *testing.T) {
	c := caseByID(t, "refund")
	lossy, whole := flat(c.Sentence, c.Got), qualified(c.Sentence, c.Got)
	for _, tc := range []struct {
		name string
		rows []Record
		keep func(Record) bool
		want int
	}{
		{"no column, no filter", lossy, nil, 1},
		{"no column, filter", lossy, happened, 1},
		{"column, no filter", whole, nil, 1},
		{"column and filter", whole, happened, 0},
	} {
		if got := count(tc.rows, "refund", tc.keep); got != tc.want {
			t.Errorf("%s: %d refunds, want %d", tc.name, got, tc.want)
		}
	}
	done := caseByID(t, "restart")
	if got := count(qualified(done.Sentence, done.Got), "restart", happened); got != 1 {
		t.Errorf("the filter hid a real event: got %d, want 1", got)
	}
}

// A question that drops "may" is a different question.
func TestMayAndDidDoNotMatch(t *testing.T) {
	c := caseByID(t, "refund")
	c.Got = append([]QA{}, c.Got...)
	c.Got[0].Modal, c.Got[0].Text = "", "Who refunded something?"
	f := strings.Join(failures(c, qualified), "; ")
	if !strings.Contains(f, `never asked "Who may refund something?"`) ||
		!strings.Contains(f, `invented "Who refunded something?"`) {
		t.Errorf("got %q", f)
	}
}

// One sentence can fail twice. Both problems must show.
func TestInventedQuestionDoesNotHideAWrongAnswer(t *testing.T) {
	f := strings.Join(failures(caseByID(t, "lease"), flat), "; ")
	if !strings.Contains(f, `invented "Who sold something?"`) || !strings.Contains(f, `want "Contoso"`) {
		t.Errorf("got %q, want the invented question and the wrong answer", f)
	}
	if r := evaluate(fixtures(), flat); r.Invented != 1 {
		t.Errorf("invented %d, want 1", r.Invented)
	}
}

// A converter that loses the whole row, or swaps columns, must not pass.
func TestConversionCheckSeesMissingRowsAndSwappedColumns(t *testing.T) {
	c := caseByID(t, "restart")
	none := func(string, []QA) []Record { return nil }
	swapped := func(s string, qas []QA) []Record {
		rows := qualified(s, qas)
		rows[0].Who, rows[0].What = rows[0].What, rows[0].Who
		return rows
	}
	for name, convert := range map[string]Converter{"none": none, "swapped": swapped} {
		if first(t, c, convert) == "" {
			t.Errorf("%s: want a record failure", name)
		}
	}
}

// Changing only the converter must not move the question or answer scores.
func TestConverterOnlyMovesTheRecordScore(t *testing.T) {
	f, q := evaluate(fixtures(), flat), evaluate(fixtures(), qualified)
	if f.Asked != q.Asked || f.Exact != q.Exact || f.Near != q.Near {
		t.Fatalf("earlier stages moved: flat %+v qualified %+v", f, q)
	}
	if f.Kept != 1 || q.Kept != 2 || f.Convertible != 2 {
		t.Errorf("records whole: flat %d/%d, qualified %d/%d; want 1/2 and 2/2",
			f.Kept, f.Convertible, q.Kept, q.Convertible)
	}
}

func TestEachStageIsNamed(t *testing.T) {
	for id, prefix := range map[string]string{
		"logs": "question:", "lease": "question:", "ticket": "answer:", "refund": "record:", "restart": "",
	} {
		if got := first(t, caseByID(t, id), flat); !strings.HasPrefix(got, prefix) || (prefix == "" && got != "") {
			t.Errorf("%s: got %q, want prefix %q", id, got, prefix)
		}
	}
}

// A shorter boundary is reported as an overlap, separate from a wrong answer.
func TestBoundaryDisputeIsCountedApart(t *testing.T) {
	if r := evaluate(fixtures(), flat); r.Near != 1 || r.Exact != 11 || r.Asked != 13 || r.Questions != 15 {
		t.Errorf("got exact %d, near %d, asked %d/%d; want 11, 1, 13/15", r.Exact, r.Near, r.Asked, r.Questions)
	}
}
