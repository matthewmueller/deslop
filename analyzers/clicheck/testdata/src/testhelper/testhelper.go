package testhelper

import (
	"os"
	"testing"
)

// Test-support files that import "testing" are skipped like *_test.go.
func Main(m *testing.M) {
	_ = os.Args
}
