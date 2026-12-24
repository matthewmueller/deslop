package noelse

import (
	"go/ast"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the noelse analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "noelse",
		Doc:  "reports superfluous else blocks after an if block that returns, breaks, or continues",
		Run:  run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	skipped := check.Skip(pass, false)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkFile(pass, f)
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, f *ast.File) {
	ast.Inspect(f, func(n ast.Node) bool {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok || ifStmt.Else == nil {
			return true
		}
		// Only flag superfluous else when the if body exits early.
		if !bodyTerminates(ifStmt.Body) {
			return true
		}
		// Allow "else if" chains that also terminate.
		if elseIf, ok := ifStmt.Else.(*ast.IfStmt); ok && bodyTerminates(elseIf.Body) {
			return true
		}
		pass.Reportf(ifStmt.Else.Pos(), "avoid superfluous else block; drop the else and unindent")
		return true
	})
}

func bodyTerminates(body *ast.BlockStmt) bool {
	if body == nil || len(body.List) == 0 {
		return false
	}
	switch body.List[len(body.List)-1].(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return true
	}
	return false
}
