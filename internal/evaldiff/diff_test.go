package evaldiff

import "testing"

func TestCompareFlagsRegression(t *testing.T) {
	base := Run{Name: "base", Cases: []Case{{ID: "a", Score: 0.90}, {ID: "b", Score: 0.70}}}
	next := Run{Name: "next", Cases: []Case{{ID: "a", Score: 0.85}, {ID: "b", Score: 0.72}}}
	report, err := Compare(base, next, 0.02)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Regressions) != 1 {
		t.Fatalf("regressions = %d, want 1", len(report.Regressions))
	}
	if report.Regressions[0].ID != "a" {
		t.Fatalf("regressed case = %q, want a", report.Regressions[0].ID)
	}
	if len(report.Improvements) != 1 || report.Improvements[0].ID != "b" {
		t.Fatalf("improvements = %+v, want case b", report.Improvements)
	}
}

func TestCompareReportsMissingAndAdded(t *testing.T) {
	base := Run{Name: "base", Cases: []Case{{ID: "old", Score: 0.5}, {ID: "keep", Score: 0.6}}}
	next := Run{Name: "next", Cases: []Case{{ID: "keep", Score: 0.6}, {ID: "new", Score: 0.7}}}
	report, err := Compare(base, next, 0.02)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.MissingFromNew) != 1 || report.MissingFromNew[0] != "old" {
		t.Fatalf("missing = %v, want [old]", report.MissingFromNew)
	}
	if len(report.AddedInNew) != 1 || report.AddedInNew[0] != "new" {
		t.Fatalf("added = %v, want [new]", report.AddedInNew)
	}
	if report.Unchanged != 1 {
		t.Fatalf("unchanged = %d, want 1", report.Unchanged)
	}
}

func TestParseRunRejectsDuplicateIDs(t *testing.T) {
	data := []byte(`{"name":"run","cases":[{"id":"a","score":1},{"id":"a","score":2}]}`)
	_, err := ParseRun(data)
	if err == nil {
		t.Fatal("expected duplicate id error")
	}
}

func TestParseRunRejectsNonFiniteScore(t *testing.T) {
	data := []byte(`{"name":"run","cases":[{"id":"a","score":1e999}]}`)
	_, err := ParseRun(data)
	if err == nil {
		t.Fatal("expected non-finite score error")
	}
}
