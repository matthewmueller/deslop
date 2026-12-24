package nocontextbg

import (
	"go/ast"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the nocontextbg analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "nocontextbg",
		Doc:      "reports context.Background/TODO calls outside main, internal/cli, scripts, and tests",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" ||
		check.InPkg(pass.Pkg.Path(), "internal/cli") ||
		check.InScripts(pass.Pkg.Path()) {
		return nil, nil
	}

	skipped := check.Skip(pass, false)
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if skipped[pass.Fset.File(call.Pos())] {
			return
		}
		pkg, name, ok := check.Callee(pass, call)
		if ok && pkg == "context" && (name == "Background" || name == "TODO") {
			pass.Reportf(call.Pos(), "avoid context.%s() in core logic; accept and propagate context.Context instead", name)
		}
	})

	return nil, nil
}
