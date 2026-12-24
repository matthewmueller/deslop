package noiprefix_test

import (
	"testing"

	"github.com/matthewmueller/deslop/analyzers/noiprefix"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, noiprefix.New(), "example")
}
