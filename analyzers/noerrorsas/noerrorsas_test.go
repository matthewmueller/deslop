package noerrorsas_test

import (
	"testing"

	"github.com/matthewmueller/deslop/analyzers/noerrorsas"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, noerrorsas.New(), "example")
}
