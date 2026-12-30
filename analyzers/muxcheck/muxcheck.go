package muxcheck

import (
	"go/ast"
	"strconv"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the muxcheck analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "muxcheck",
		Doc:      "reports use of discouraged HTTP routers; use github.com/livebud/mux instead",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      run,
	}
}

func isFlaggedImport(path string) bool {
	switch path {
	case "github.com/gorilla/mux",
		"github.com/julienschmidt/httprouter",
		"github.com/go-chi/chi",
		"github.com/go-chi/chi/v5",
		"github.com/gin-gonic/gin",
		"github.com/labstack/echo",
		"github.com/labstack/echo/v4":
		return true
	}
	return false
}

func run(pass *analysis.Pass) (any, error) {
	skipped := check.Skip(pass, false)
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.ImportSpec)(nil),
		(*ast.CallExpr)(nil),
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
			if isFlaggedImport(path) {
				pass.Reportf(node.Pos(), "do not use %q; use github.com/livebud/mux instead", path)
			}
		case *ast.CallExpr:
			pkg, name, ok := check.Callee(pass, node)
			if ok && pkg == "net/http" && name == "NewServeMux" {
				pass.Reportf(node.Pos(), "do not use http.NewServeMux; use github.com/livebud/mux instead")
			}
		}
	})

	return nil, nil
}
