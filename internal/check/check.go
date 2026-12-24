package check

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// IsGenerated reports whether f is a generated Go file.
func IsGenerated(f *ast.File) bool {
	if ast.IsGenerated(f) {
		return true
	}
	// Catch older generator banners placed after package/imports.
	limit := firstCodeDeclPos(f)
	for _, cg := range f.Comments {
		if cg.Pos() > limit {
			break
		}
		if hasGeneratedBanner(cg) {
			return true
		}
	}
	return false
}

func firstCodeDeclPos(f *ast.File) token.Pos {
	for _, d := range f.Decls {
		gen, ok := d.(*ast.GenDecl)
		if ok && gen.Tok == token.IMPORT {
			continue
		}
		return d.Pos()
	}
	return f.End()
}

func hasGeneratedBanner(cg *ast.CommentGroup) bool {
	for _, c := range cg.List {
		lower := strings.ToLower(c.Text)
		if strings.Contains(lower, "generated") && strings.Contains(lower, "do not edit") {
			return true
		}
	}
	return false
}

// Skip returns the set of files in pass to ignore: generated files and,
// when includeTests is false, *_test.go files.
func Skip(pass *analysis.Pass, includeTests bool) map[*token.File]bool {
	skipped := make(map[*token.File]bool)
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		if tf == nil {
			continue
		}
		if IsGenerated(f) || (!includeTests && strings.HasSuffix(tf.Name(), "_test.go")) {
			skipped[tf] = true
		}
	}
	return skipped
}

// SkipNonTests returns the set of files in pass that are generated or not *_test.go files.
func SkipNonTests(pass *analysis.Pass) map[*token.File]bool {
	skipped := make(map[*token.File]bool)
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		if tf == nil {
			continue
		}
		if IsGenerated(f) || !strings.HasSuffix(tf.Name(), "_test.go") {
			skipped[tf] = true
		}
	}
	return skipped
}

// Callee resolves a call expression to its package path and function or method name.
func Callee(pass *analysis.Pass, call *ast.CallExpr) (pkgPath, name string, ok bool) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return "", "", false
	}
	return fn.Pkg().Path(), fn.Name(), true
}

// InPkg reports whether pkgPath equals subpkg or sits inside it on segment boundaries.
func InPkg(pkgPath, subpkg string) bool {
	return pkgPath == subpkg ||
		strings.HasSuffix(pkgPath, "/"+subpkg) ||
		strings.HasPrefix(pkgPath, subpkg+"/") ||
		strings.Contains(pkgPath, "/"+subpkg+"/")
}

// InScripts reports whether pkgPath is under a scripts/ directory.
func InScripts(pkgPath string) bool {
	return InPkg(pkgPath, "scripts")
}
