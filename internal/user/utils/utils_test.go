package utils

import "testing"

func TestParseDateOrNow_Valid(t *testing.T) {
	d := ParseDateOrNow("26-01-2026")
	if d.IsZero() {
		t.Fatalf("expected non-zero time")
	}
}

func TestParseDateOrNow_Invalid(t *testing.T) {
	d := ParseDateOrNow("invalid-date")
	if d.IsZero() {
		t.Fatalf("expected non-zero time")
	}
}
