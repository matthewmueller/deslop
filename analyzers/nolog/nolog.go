package nolog

import (
	"go/ast"
	"strconv"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the nolog analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "nolog",
		Doc:      "reports use of stdlib log package; use log/slog with structured fields instead",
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
		(*ast.ImportSpec)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		if skipped[pass.Fset.File(n.Pos())] {
			return
		}
		switch node := n.(type) {
		case *ast.ImportSpec:
			path, err := strconv.Unquote(node.Path.Value)
			if err != nil {
				return
			}
			if path == "log" {
				pass.Reportf(node.Pos(), "do not use the stdlib \"log\" package; use log/slog (github.com/matthewmueller/logs) instead")
			}
		case *ast.CallExpr:
			pkg, name, ok := check.Callee(pass, node)
			if !ok || pkg != "log" || !isFlaggedCall(name) {
				return
			}
			pass.Reportf(node.Pos(), "do not use log.%s; use log/slog with structured fields instead", name)
		}
	})

	return nil, nil
}

func isFlaggedCall(name string) bool {
	switch name {
	case "Print", "Printf", "Println",
		"Fatal", "Fatalf", "Fatalln",
		"Panic", "Panicf", "Panicln":
		return true
	}
	return false
}
