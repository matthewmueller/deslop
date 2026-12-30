# 0.5.1 / 2026-12-30

- fix: reword `params` diagnostic to steer toward ownership and splitting before introducing an options struct
- fix: mention `err.Error()` in `errwrap` diagnostic for intentional non-wrapping
- fix: skip `*_test.go` in `muxcheck` (matching `envcheck`, `clicheck`, `nolog`, `nofmt`, and `nocontextbg`) so libraries testing `net/http.ServeMux` aren't flagged

# 0.5.0 / 2026-12-25

- add: minimal CLI (`deslop [packages...]`, `-v`/`--version`, `--list`, `--only`, `--skip`, `--json`) using `github.com/livebud/cli` and `golang.org/x/tools/go/analysis/checker`, keeping `go vet -vettool` support via `unitchecker`
- change: include `[analyzer]` name and relative file paths in diagnostic output, deduplicated across test/non-test package variants

# 0.4.0 / 2026-12-25

- add: `errorsis` analyzer flagging direct `==`/`!=` comparisons between errors in favor of `errors.Is`
- add: `recvname` analyzer enforcing 1–2 character method receivers and disallowing generic names (`self`, `this`, `me`)
- add: flag error type assertions (`err.(*MyError)`) in `noerrorsas` in favor of `errors.AsType[T](err)`
- change: generalize `acronymcase` from a fixed acronym list to any 2+ uppercase run outside a small allowlist (`CLI`, `FS`, `DB`, `OS`, `IO`, `EOF`, `OK`)
- fix: skip suggesting `testing.TB` in `testhelper` when the helper calls `*testing.T`/`*testing.B`-only methods (e.g. `t.Run`, `b.Loop`) or passes the param to a callee requiring the concrete type
- fix: apply `-funcnaming.testmax` to `Benchmark*`, `Fuzz*`, and `Example*` in `*_test.go`, not just `Test*`

# 0.3.0 / 2026-12-25

- add: `structfield` analyzer flagging multi-name struct field declarations on one line (`Username, Password string`)
- fix: auto-detect compile-time interface assertions (`var _ Interface = (*T)(nil)`) in `nogetter` and `acronymcase`
- fix: skip `internal/cli` subcommand handlers matching their input struct (`func (c *CLI) GetProject(ctx, in *GetProject)`) in `nogetter`
- fix: skip test-support files importing `"testing"` (like `internal/brainstest`) alongside `*_test.go`
- fix: allow `flag.Bool("update", ...)` / `flag.BoolVar(..., "update", ...)` golden-test flags in `clicheck`
- fix: exclude `testing.TB` (and `*testing.T`/`B`/`F`) from parameter counts and skip `Dial`/`Open` constructors in `params`
- fix: avoid flagging English comments mentioning calls like `// t.Context() is already canceled` in `nocommentedcode`

# 0.2.2 / 2026-12-25

- fix: allow short `else if` blocks that keep an `if`-init variable scoped to one block in `noelse`
- fix: avoid flagging ranges over inline JSON response struct fields (e.g. `events.Data`) as table-driven tests in `notabletest`
- fix: skip `New`/`Load` dependency-injection constructors in `params`

# 0.2.1 / 2026-12-24

- add: restore `nocommentedcode` for unambiguous Go code comments (`:=` assignments and `ident.Method(` calls, without English keyword heuristics)
- fix: enforce `funcnaming` on `*_test.go` with a separate `-funcnaming.testmax` limit (default 45 chars)
- fix: flag long non-returning `else` blocks (> 3 statements) in `noelse` while keeping short symmetric `if/else` allowed
- fix: stop skipping `scripts/` in `clicheck`, `envcheck`, `nolog`, `nofmt`, and `nocontextbg`

# 0.2.0 / 2026-12-24

- add: `testpkg` analyzer requiring external `<pkg>_test` packages for `*_test.go` files
- add: `testhelper` analyzer requiring test helpers to accept `testing.TB` and call `t.Helper()`
- add: `noerrorsas` analyzer flagging `errors.As` in favor of `errors.AsType[T](err)`
- add: `nocontextbg` analyzer flagging `context.Background()`/`TODO()` outside `main`, `internal/cli`, `scripts/`, and tests
- add: `noiprefix` analyzer flagging `I`-prefixed interface names (e.g. `IStore`)
- add: `acronymcase` analyzer enforcing word-cased acronyms in declarations (`UserID` -> `UserId`, `BaseURL` -> `BaseUrl`)
- add: flag `fmt.Print`/`fmt.Printf` in `nofmt`, `pflag`/`urfave/cli/v3` in `clicheck`, `errors.New` in `lowercaseerror`, interface methods in `nogetter`, and any `stretchr/testify/...` subpackage in `ischeck`
- remove: drop `nocommentedcode` and `linelength` analyzers
- remove: strip multi-line boilerplate templates from diagnostic messages and drop `github.com/livebud/cli` from `go.mod`
- fix: skip generated files (`ast.IsGenerated` and generator banners) across all analyzers
- fix: switch remaining analyzers (`clicheck`, `nofmt`, `errwrap`, `lowercaseerror`, `muxcheck`, `testcheck`) to `go/types` resolution
- fix: stop double-counting `switch`/`case` in `nesting`, exclude `context.Context` from `params`, skip tests in `funcnaming`, and scope `noelse` to superfluous `else` after returning/breaking `if` blocks
- fix: allow `os.Args` in `package main`, skip `scripts/` for app-level checks, allow `//go:embed` in `noglobals`, allow `t.Helper()` closures in `ischeck`, and detect `map[K]struct` and named struct tables with `t.Run` in `notabletest`

# 0.0.10 / 2026-12-24

- fix: upgrade to Go 1.27 and `golang.org/x/tools` `v0.54.0` so `deslop` works on Go 1.27 modules
- add: build cross-platform release tarballs and publish binaries via `matthewmueller/bins`

# 0.0.9 / 2026-07-12

- improvements using type info
- add a noerrdiscard lint

# 0.0.8 / 2026-07-12

- more fixes

# 0.0.7 / 2026-07-12

- few fixes after usage

# 0.0.6 / 2026-07-12

- add noelse check (flag any else block)
- add nogetter check (flag GetX methods)
- add lowercaseerror check (flag uppercase error strings)
- add nostutter check (flag types that repeat package name)

# 0.0.5 / 2026-07-11

- add more checks + readme

# 0.0.4 / 2026-07-11

- add muxcheck
- group test checks into testcheck
- prevent Test_X naming
- relax noglobals to public variables only
- update notabletests to inline multiple assertions

# 0.0.3 / 2026-07-11

- fix import path
- add GH_HOST

# 0.0.2 / 2026-07-11

- Add nolog check
- Add is check
- Add noglobals check
- Add notabletest check

# 0.0.1 / 2026-07-11

- add cli check
- add env check
