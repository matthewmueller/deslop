package pkgbad // want `use external test package "pkgbad_test" instead of "pkgbad"`

import "testing"

func TestBad(t *testing.T) {}
