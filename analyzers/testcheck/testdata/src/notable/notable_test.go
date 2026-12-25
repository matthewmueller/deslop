package notable_test

import "testing"

type testCase struct {
	name string
	in   int
}

func TestTableInline(t *testing.T) {
	for _, tt := range []struct { // want "avoid table-driven tests; instead either inline the assertions"
		name string
		in   int
	}{
		{"one", 1},
	} {
		_ = tt
	}
}

func TestTableVariable(t *testing.T) {
	tests := []struct {
		name string
	}{
		{"one"},
	}
	for _, tt := range tests { // want "avoid table-driven tests; instead either inline the assertions"
		_ = tt
	}
}

func TestTableMap(t *testing.T) {
	tests := map[string]struct{ in int }{"one": {1}}
	for name, tt := range tests { // want "avoid table-driven tests; instead either inline the assertions"
		t.Run(name, func(t *testing.T) {
			_ = tt.in
		})
	}
}

func TestTableNamedWithRun(t *testing.T) {
	tests := []testCase{{"one", 1}}
	for _, tt := range tests { // want "avoid table-driven tests; instead either inline the assertions"
		t.Run(tt.name, func(t *testing.T) {
			_ = tt.in
		})
	}
}

func TestNotATable(t *testing.T) {
	// Fixture-driven string slices with t.Run (e.g. testdata dirs) are allowed.
	dirs := []string{"a", "b"}
	for _, dir := range dirs {
		t.Run(dir, func(t *testing.T) {})
	}

	// Named struct slice without t.Run is allowed.
	cases := []testCase{{"one", 1}}
	for _, c := range cases {
		_ = c.in
	}

	// Empty-struct set map is allowed.
	seen := map[string]struct{}{"a": {}}
	for k := range seen {
		_ = k
	}

	// Looping over an inline JSON response struct field is allowed.
	var resp struct {
		Data []struct{ Type string }
	}
	for _, e := range resp.Data {
		_ = e.Type
	}
}
