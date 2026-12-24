package nofmt

import (
	"go/ast"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the nofmt analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "nofmt",
		Doc:      "reports calls to fmt.Print/Printf/Println; use structured logging or an explicit io.Writer instead",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	if check.InScripts(pass.Pkg.Path()) {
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
		if !ok || pkg != "fmt" {
			return
		}
		switch name {
		case "Print", "Printf", "Println":
			pass.Reportf(call.Pos(), "avoid fmt.%s; use structured logging or an explicit io.Writer instead", name)
		}
	})

	return nil, nil
}
