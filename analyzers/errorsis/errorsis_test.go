package errorsis_test

import (
	"testing"

	"github.com/matthewmueller/deslop/analyzers/errorsis"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, errorsis.New(), "example")
}
