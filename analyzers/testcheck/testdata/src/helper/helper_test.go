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

func usesRun(t *testing.T, name string) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		t.Helper()
	})
}

func usesRunMissingHelper(t *testing.T, name string) { // want `test helper usesRunMissingHelper should call t\.Helper\(\)`
	t.Run(name, func(t *testing.T) {
		t.Helper()
	})
}

func usesBenchLoop(b *testing.B) {
	b.Helper()
	b.ReportAllocs()
	for b.Loop() {
	}
}

func callsConcrete(t *testing.T) {
	t.Helper()
	usesRun(t, "nested")
}

func notATestingHelper(x int) int {
	return x + 1
}

func TestEntrypoint(t *testing.T) {
	goodHelper(t)
	badConcrete(t)
	badMissingHelper(t)
	usesRun(t, "sub")
	usesRunMissingHelper(t, "sub2")
	callsConcrete(t)
	_ = notATestingHelper(1)
}

func BenchmarkEntrypoint(b *testing.B) {
	usesBenchLoop(b)
}
