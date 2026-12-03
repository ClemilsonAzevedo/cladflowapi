package uid

import "testing"

func TestNewReturnsNonEmptyUniqueIDs(t *testing.T) {
	first := New()
	second := New()
	if first == "" || second == "" {
		t.Fatal("expected non-empty ids")
	}
	if first == second {
		t.Fatalf("expected unique ids, got %s", first)
	}
}
