package noelse

import (
	"go/ast"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

const maxElseStmts = 3

// New returns the noelse analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "noelse",
		Doc:  "reports superfluous else blocks and long non-returning else blocks",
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
		checkElse(pass, ifStmt)
		return true
	})
}

func checkElse(pass *analysis.Pass, ifStmt *ast.IfStmt) {
	if bodyTerminates(ifStmt.Body) {
		if allowElseIf(ifStmt) {
			return
		}
		pass.Reportf(ifStmt.Else.Pos(), "avoid superfluous else block; drop the else and unindent")
		return
	}
	block, ok := ifStmt.Else.(*ast.BlockStmt)
	if ok && len(block.List) > maxElseStmts {
		pass.Reportf(ifStmt.Else.Pos(), "avoid long else blocks (%d statements, max %d); use an early return or extract a helper", len(block.List), maxElseStmts)
	}
}

func allowElseIf(ifStmt *ast.IfStmt) bool {
	elseIf, ok := ifStmt.Else.(*ast.IfStmt)
	if !ok {
		return false
	}
	// Allow terminating else-if chains (e.g. if err != nil { return } else if ... { return }).
	if bodyTerminates(elseIf.Body) {
		return true
	}
	// Allow a short else-if that keeps an if-init variable scoped to one block
	// (e.g. if evt, err := f(); err != nil { return err } else if evt != nil { ... }).
	return ifStmt.Init != nil && elseIf.Else == nil && len(elseIf.Body.List) <= maxElseStmts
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
