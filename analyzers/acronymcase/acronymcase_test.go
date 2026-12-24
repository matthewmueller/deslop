package acronymcase_test

import (
	"testing"

	"github.com/matthewmueller/deslop/analyzers/acronymcase"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, acronymcase.New(), "example", "internal/env")
}
