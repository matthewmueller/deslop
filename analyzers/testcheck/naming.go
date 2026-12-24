package testcheck

import (
	"go/ast"
	"strings"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// NewNaming reports test functions with underscores in their names.
func NewNaming() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "testnaming",
		Doc:      "reports test functions with underscores (e.g., Test_Something); use TestSomething instead",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      runNaming,
	}
}

func runNaming(pass *analysis.Pass) (any, error) {
	skipped := check.SkipNonTests(pass)
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.FuncDecl)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		fn := n.(*ast.FuncDecl)
		if skipped[pass.Fset.File(fn.Pos())] {
			return
		}
		if !strings.HasPrefix(fn.Name.Name, "Test") {
			return
		}
		name := fn.Name.Name
		after := strings.TrimPrefix(name, "Test")
		if after0, ok := strings.CutPrefix(after, "_"); ok {
			pass.Reportf(fn.Name.Pos(), "avoid underscores in test names; use %q instead of %q", "Test"+after0, name)
		}
	})

	return nil, nil
}
