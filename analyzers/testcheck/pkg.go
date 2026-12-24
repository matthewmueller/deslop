package testcheck

import (
	"strings"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// NewPkg reports *_test.go files that do not use an external _test package.
func NewPkg() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "testpkg",
		Doc:  "reports test files that do not use an external <pkg>_test package",
		Run:  runPkg,
	}
}

func runPkg(pass *analysis.Pass) (any, error) {
	skipped := check.SkipNonTests(pass)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		name := f.Name.Name
		if name == "main" || strings.HasSuffix(name, "_test") {
			continue
		}
		pass.Reportf(f.Name.Pos(), "use external test package %q instead of %q", name+"_test", name)
	}
	return nil, nil
}
