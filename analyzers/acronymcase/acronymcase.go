package acronymcase

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the acronymcase analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "acronymcase",
		Doc:  "reports all-caps acronyms in declarations (e.g. UserID, BaseURL); case acronyms like words (UserId, BaseUrl)",
		Run:  run,
	}
}

// Acronyms that should be cased like ordinary words (e.g. Url, Id, Http, Mcp).
// Deliberately excludes established short forms like CLI, FS, DB, OS, IO, EOF.
var acronyms = []string{
	"HTTPS", "HTTP", "GRPC", "JSON", "HTML", "UUID",
	"URL", "URI", "SQL", "CSS", "XML", "API", "MCP",
	"TCP", "UDP", "TLS", "SSH", "JWT", "RPC", "ID",
}

func run(pass *analysis.Pass) (any, error) {
	if check.InPkg(pass.Pkg.Path(), "internal/env") {
		return nil, nil
	}

	skipped := check.Skip(pass, true)
	ifaceMethods := check.InterfaceMethods(pass)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkFile(pass, f, ifaceMethods)
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, f *ast.File, ifaceMethods map[types.Type]map[string]bool) {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			checkFunc(pass, d, ifaceMethods)
		case *ast.GenDecl:
			checkGenDecl(pass, d)
		}
	}
}

func checkFunc(pass *analysis.Pass, fn *ast.FuncDecl, ifaceMethods map[types.Type]map[string]bool) {
	if isStdlibMethod(fn.Name.Name) || hasImplementsComment(fn.Doc) {
		return
	}
	if recv := check.ReceiverType(pass, fn); recv != nil && ifaceMethods[recv][fn.Name.Name] {
		return
	}
	checkIdent(pass, fn.Name)
}

func checkGenDecl(pass *analysis.Pass, gen *ast.GenDecl) {
	for _, spec := range gen.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			checkIdent(pass, s.Name)
			checkType(pass, s.Type)
		case *ast.ValueSpec:
			for _, name := range s.Names {
				checkIdent(pass, name)
			}
		}
	}
}

func checkType(pass *analysis.Pass, expr ast.Expr) {
	switch t := expr.(type) {
	case *ast.StructType:
		checkFields(pass, t.Fields, false)
	case *ast.InterfaceType:
		checkFields(pass, t.Methods, true)
	}
}

func checkFields(pass *analysis.Pass, list *ast.FieldList, skipStdlib bool) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		for _, name := range field.Names {
			if skipStdlib && isStdlibMethod(name.Name) {
				continue
			}
			checkIdent(pass, name)
		}
	}
}

func checkIdent(pass *analysis.Pass, ident *ast.Ident) {
	name := ident.Name
	if name == "_" || isAllUpperSnake(name) {
		return
	}
	fixed, ok := suggestFix(name)
	if !ok {
		return
	}
	pass.Reportf(ident.Pos(), "case acronyms like words; rename %q to %q", name, fixed)
}

func suggestFix(name string) (string, bool) {
	result := name
	changed := false
	for _, acr := range acronyms {
		fixed, ok := replaceAcronym(result, acr)
		if ok {
			result = fixed
			changed = true
		}
	}
	return result, changed
}

func replaceAcronym(name, acr string) (string, bool) {
	word := acr[:1] + strings.ToLower(acr[1:])
	out := name
	changed := false
	start := 0
	for {
		idx := strings.Index(out[start:], acr)
		if idx < 0 {
			break
		}
		i := start + idx
		end := i + len(acr)
		if isWordBoundary(out, i, end) {
			rep := word
			if i == 0 && !ast.IsExported(out) {
				rep = strings.ToLower(acr)
			}
			out = out[:i] + rep + out[end:]
			changed = true
			start = i + len(rep)
			continue
		}
		start = i + 1
	}
	return out, changed
}

func isWordBoundary(s string, start, end int) bool {
	if start > 0 {
		prev := rune(s[start-1])
		if prev != '_' && !unicode.IsLower(prev) && !unicode.IsDigit(prev) {
			return false
		}
	}
	if end == len(s) {
		return true
	}
	next := rune(s[end])
	if next == '_' || unicode.IsUpper(next) || unicode.IsDigit(next) {
		return true
	}
	// Allow pluralized acronyms like UserIDs -> UserIds or URLs -> Urls.
	if next == 's' && (end+1 == len(s) || unicode.IsUpper(rune(s[end+1])) || s[end+1] == '_') {
		return true
	}
	return false
}

func isAllUpperSnake(name string) bool {
	if !strings.Contains(name, "_") {
		return false
	}
	for _, r := range name {
		if unicode.IsLower(r) {
			return false
		}
	}
	return true
}

func isStdlibMethod(name string) bool {
	switch name {
	case "ServeHTTP", "MarshalJSON", "UnmarshalJSON", "MarshalXML", "UnmarshalXML":
		return true
	}
	return false
}

func hasImplementsComment(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, c := range doc.List {
		if strings.Contains(c.Text, "implements") || strings.Contains(c.Text, "Implements") {
			return true
		}
	}
	return false
}
