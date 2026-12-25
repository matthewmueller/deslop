package recvname

import (
	"go/ast"
	"strings"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

const defaultMaxRecvLength = 2

// New returns the recvname analyzer.
func New() *analysis.Analyzer {
	a := &analysis.Analyzer{
		Name: "recvname",
		Doc:  "reports method receivers longer than 2 characters or using generic names like self/this/me",
	}
	var maxLen int
	a.Flags.IntVar(&maxLen, "max", defaultMaxRecvLength, "maximum allowed receiver name length")
	a.Run = func(pass *analysis.Pass) (any, error) {
		return run(pass, maxLen)
	}
	return a
}

func run(pass *analysis.Pass, maxLen int) (any, error) {
	skipped := check.Skip(pass, true)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkFile(pass, f, maxLen)
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, f *ast.File, maxLen int) {
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil {
			continue
		}
		for _, field := range fn.Recv.List {
			for _, name := range field.Names {
				checkName(pass, name, maxLen)
			}
		}
	}
}

func checkName(pass *analysis.Pass, ident *ast.Ident, maxLen int) {
	name := ident.Name
	if name == "_" {
		return
	}
	switch strings.ToLower(name) {
	case "self", "this", "me":
		pass.Reportf(ident.Pos(), "avoid generic receiver name %q; use a 1-2 character abbreviation of the type", name)
		return
	}
	if len(name) > maxLen {
		pass.Reportf(ident.Pos(), "receiver name %q is %d characters (max %d); use a shorter name", name, len(name), maxLen)
	}
}
