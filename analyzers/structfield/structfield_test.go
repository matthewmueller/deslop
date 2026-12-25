package structfield_test

import (
	"testing"

	"github.com/matthewmueller/deslop/analyzers/structfield"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, structfield.New(), "example")
}
