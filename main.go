package main

import (
	"context"
	"os"
	"runtime/debug"
	"strings"

	"github.com/matthewmueller/deslop/analyzers/acronymcase"
	"github.com/matthewmueller/deslop/analyzers/clicheck"
	"github.com/matthewmueller/deslop/analyzers/complexity"
	"github.com/matthewmueller/deslop/analyzers/contextfirst"
	"github.com/matthewmueller/deslop/analyzers/envcheck"
	"github.com/matthewmueller/deslop/analyzers/errorsis"
	"github.com/matthewmueller/deslop/analyzers/errpath"
	"github.com/matthewmueller/deslop/analyzers/errwrap"
	"github.com/matthewmueller/deslop/analyzers/lowercaseerror"
	"github.com/matthewmueller/deslop/analyzers/muxcheck"
	"github.com/matthewmueller/deslop/analyzers/nocommentedcode"
	"github.com/matthewmueller/deslop/analyzers/nocontextbg"
	"github.com/matthewmueller/deslop/analyzers/noelse"
	"github.com/matthewmueller/deslop/analyzers/noerrdiscard"
	"github.com/matthewmueller/deslop/analyzers/noerrorsas"
	"github.com/matthewmueller/deslop/analyzers/nofmt"
	"github.com/matthewmueller/deslop/analyzers/nogetter"
	"github.com/matthewmueller/deslop/analyzers/noglobals"
	"github.com/matthewmueller/deslop/analyzers/noinit"
	"github.com/matthewmueller/deslop/analyzers/noiprefix"
	"github.com/matthewmueller/deslop/analyzers/nolog"
	"github.com/matthewmueller/deslop/analyzers/nonakedreturn"
	"github.com/matthewmueller/deslop/analyzers/nostutter"
	"github.com/matthewmueller/deslop/analyzers/recvname"
	"github.com/matthewmueller/deslop/analyzers/structfield"
	"github.com/matthewmueller/deslop/analyzers/testcheck"
	"github.com/matthewmueller/deslop/internal/cli"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/unitchecker"
)

var version = ""

func main() {
	analyzers := allAnalyzers()
	if isVetTool(os.Args[1:]) {
		unitchecker.Main(analyzers...)
		return
	}
	c := &cli.CLI{
		Version:   resolveVersion(),
		Analyzers: analyzers,
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
	}
	os.Exit(c.Run(context.Background(), os.Args[1:]))
}

func allAnalyzers() []*analysis.Analyzer {
	analyzers := []*analysis.Analyzer{
		nofmt.New(),
		envcheck.New(),
		clicheck.New(),
		noglobals.New(),
		nolog.New(),
		muxcheck.New(),
		errpath.New(),
		noinit.New(),
		contextfirst.New(),
		nocontextbg.New(),
		nonakedreturn.New(),
		errwrap.New(),
		errorsis.New(),
		noerrorsas.New(),
		nocommentedcode.New(),
		noelse.New(),
		nogetter.New(),
		lowercaseerror.New(),
		nostutter.New(),
		noiprefix.New(),
		acronymcase.New(),
		recvname.New(),
		structfield.New(),
		noerrdiscard.New(),
	}
	analyzers = append(analyzers, testcheck.New()...)
	analyzers = append(analyzers, complexity.New()...)
	return analyzers
}

func isVetTool(args []string) bool {
	for _, arg := range args {
		if arg == "-flags" || arg == "-V=full" || strings.HasSuffix(arg, ".cfg") {
			return true
		}
	}
	return false
}

func resolveVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
