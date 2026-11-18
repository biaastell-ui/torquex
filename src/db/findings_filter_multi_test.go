package db

import (
	"strings"
	"testing"
)

func TestFindingFilterMultipleSeverities(t *testing.T) {
	where, args := (FindingFilter{Severity: "critical,high"}).where()
	if !strings.Contains(where, "f.severity IN ($1, $2)") {
		t.Fatalf("where = %q, want two severity placeholders", where)
	}
	if len(args) != 2 || args[0] != "critical" || args[1] != "high" {
		t.Fatalf("args = %#v, want [critical high]", args)
	}
}

func TestFindingFilterNoneSeverity(t *testing.T) {
	where, _ := (FindingFilter{Severity: "none"}).where()
	if !strings.Contains(where, "FALSE") {
		t.Fatalf("where = %q, want FALSE for an empty severity selection", where)
	}
}
