package nocontextbg_test

import (
	"testing"

	"github.com/matthewmueller/deslop/analyzers/nocontextbg"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, nocontextbg.New(), "example", "internal/cli", "scripts/tool")
}
