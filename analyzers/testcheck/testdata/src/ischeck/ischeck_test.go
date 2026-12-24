package ischeck_test

import (
	"errors"
	"testing"
)

func TestBadFatal(t *testing.T) {
	t.Fatal("something failed") // want "avoid t.Fatal for assertions"
}

func TestBadErrorf(t *testing.T) {
	t.Errorf("got %d, want %d", 1, 2) // want "avoid t.Errorf for assertions"
}

func TestBadRenamed(tt *testing.T) {
	tt.Fatal("renamed") // want "avoid tt.Fatal for assertions"
}

func BenchmarkBad(b *testing.B) {
	b.Fatal("bench") // want "avoid b.Fatal for assertions"
}

// Helper functions are allowed to use t.Fatal.
func setup(t testing.TB) {
	t.Helper()
	t.Fatal("setup failed")
}

func TestInlineHelperClosure(t *testing.T) {
	check := func() {
		t.Helper()
		t.Fatal("ok in helper closure")
	}
	check()
}

func TestShadowedErrorNotFlagged(t *testing.T) {
	err := errors.New("boom")
	{
		t := err
		_ = t.Error()
	}
}
