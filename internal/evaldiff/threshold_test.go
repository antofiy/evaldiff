package evaldiff

import "testing"

func TestCompareUsesStrictThreshold(t *testing.T) {
	base := Run{Name: "base", Cases: []Case{{ID: "a", Score: 0.75}}}
	atBoundary := Run{Name: "next", Cases: []Case{{ID: "a", Score: 0.50}}}
	report, err := Compare(base, atBoundary, 0.25)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Regressions) != 0 {
		t.Fatalf("regressions at boundary = %d, want 0", len(report.Regressions))
	}
	beyond := Run{Name: "next", Cases: []Case{{ID: "a", Score: 0.49}}}
	report, err = Compare(base, beyond, 0.25)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Regressions) != 1 {
		t.Fatalf("regressions beyond boundary = %d, want 1", len(report.Regressions))
	}
}
