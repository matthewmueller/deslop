package helper_test

import "testing"

func goodHelper(t testing.TB) {
	t.Helper()
	t.Fatal("ok")
}

func badConcrete(t *testing.T) { // want `test helper badConcrete should accept testing\.TB instead of \*testing\.T`
	t.Helper()
	t.Fatal("bad param")
}

func badMissingHelper(t testing.TB) { // want `test helper badMissingHelper should call t\.Helper\(\)`
	t.Fatal("missing helper")
}

func notATestingHelper(x int) int {
	return x + 1
}

func TestEntrypoint(t *testing.T) {
	goodHelper(t)
	badConcrete(t)
	badMissingHelper(t)
	_ = notATestingHelper(1)
}
