package noiprefix

import (
	"go/ast"
	"unicode"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the noiprefix analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "noiprefix",
		Doc:  "reports interface names prefixed with I (e.g. IStore); use semantic names instead",
		Run:  run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	skipped := check.Skip(pass, true)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkFile(pass, f)
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, f *ast.File) {
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			checkSpec(pass, spec)
		}
	}
}

func checkSpec(pass *analysis.Pass, spec ast.Spec) {
	ts, ok := spec.(*ast.TypeSpec)
	if !ok {
		return
	}
	if _, ok := ts.Type.(*ast.InterfaceType); !ok {
		return
	}
	name := ts.Name.Name
	if len(name) < 3 || name[0] != 'I' {
		return
	}
	if !unicode.IsUpper(rune(name[1])) || !unicode.IsLower(rune(name[2])) {
		return
	}
	pass.Reportf(ts.Name.Pos(), "avoid \"I\" prefix on interface %s; rename to %s", name, name[1:])
}
