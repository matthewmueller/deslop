package structfield

import (
	"go/ast"
	"strings"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the structfield analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "structfield",
		Doc:      "reports struct declarations with multiple fields on one line",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	skipped := check.Skip(pass, true)
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.StructType)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		st := n.(*ast.StructType)
		if skipped[pass.Fset.File(st.Pos())] || st.Fields == nil {
			return
		}
		for _, field := range st.Fields.List {
			if len(field.Names) <= 1 {
				continue
			}
			names := make([]string, len(field.Names))
			for i, id := range field.Names {
				names[i] = id.Name
			}
			pass.Reportf(field.Pos(), "declare one struct field per line; split %q", strings.Join(names, ", "))
		}
	})

	return nil, nil
}
