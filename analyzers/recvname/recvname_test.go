package recvname_test

import (
	"testing"

	"github.com/matthewmueller/deslop/analyzers/recvname"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, recvname.New(), "example")
}
