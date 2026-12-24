package complexity

import (
	"go/ast"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

const defaultMaxNesting = 3

// NewNesting flags functions with nesting depth exceeding the threshold.
func NewNesting() *analysis.Analyzer {
	a := &analysis.Analyzer{
		Name: "nesting",
		Doc:  "reports functions with excessive nesting depth",
	}
	var maxNesting int
	a.Flags.IntVar(&maxNesting, "max", defaultMaxNesting, "maximum allowed nesting depth")
	a.Run = func(pass *analysis.Pass) (any, error) {
		return runNesting(pass, maxNesting)
	}
	return a
}

func runNesting(pass *analysis.Pass, maxNesting int) (any, error) {
	skipped := check.Skip(pass, true)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkNestingFile(pass, f, maxNesting)
	}
	return nil, nil
}

func checkNestingFile(pass *analysis.Pass, f *ast.File, maxNesting int) {
	ast.Inspect(f, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			return true
		}
		depth := maxDepth(fn.Body, 0)
		if depth > maxNesting {
			pass.Reportf(fn.Name.Pos(), "function %s has nesting depth %d (max %d); simplify with early returns or extract helpers", fn.Name.Name, depth, maxNesting)
		}
		return false
	})
}

func maxDepth(block *ast.BlockStmt, current int) int {
	depth := current
	for _, stmt := range block.List {
		d := stmtDepth(stmt, current)
		if d > depth {
			depth = d
		}
	}
	return depth
}

func stmtDepth(stmt ast.Stmt, current int) int {
	switch s := stmt.(type) {
	case *ast.IfStmt:
		return ifDepth(s, current)
	case *ast.ForStmt:
		return maxDepth(s.Body, current+1)
	case *ast.RangeStmt:
		return maxDepth(s.Body, current+1)
	case *ast.SwitchStmt:
		return maxDepth(s.Body, current+1)
	case *ast.TypeSwitchStmt:
		return maxDepth(s.Body, current+1)
	case *ast.SelectStmt:
		return maxDepth(s.Body, current+1)
	case *ast.CaseClause:
		// SwitchStmt already incremented depth; clauses sit at that level.
		return clauseDepth(s.Body, current)
	case *ast.CommClause:
		// SelectStmt already incremented depth; clauses sit at that level.
		return clauseDepth(s.Body, current)
	case *ast.BlockStmt:
		return maxDepth(s, current+1)
	}
	return current
}

func ifDepth(s *ast.IfStmt, current int) int {
	depth := maxDepth(s.Body, current+1)
	if s.Else == nil {
		return depth
	}
	d := elseDepth(s.Else, current+1)
	if d > depth {
		return d
	}
	return depth
}

func elseDepth(stmt ast.Stmt, current int) int {
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		return maxDepth(s, current)
	case *ast.IfStmt:
		return ifDepth(s, current)
	}
	return current
}

func clauseDepth(body []ast.Stmt, current int) int {
	depth := current
	for _, st := range body {
		d := stmtDepth(st, current)
		if d > depth {
			depth = d
		}
	}
	return depth
}
