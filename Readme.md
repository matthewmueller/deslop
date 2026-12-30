# deslop

A standalone Go linter that enforces opinionated code style and `writing-go` conventions.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/matthewmueller/bins/main/install.sh | sh -s deslop
```

Or from source:

```sh
go install github.com/matthewmueller/deslop@latest
```

## Usage

```sh
deslop                   # lint ./...
deslop ./internal/...    # lint specific packages
deslop -v                # print version
deslop --list            # list analyzers
deslop --only errpath    # run specific analyzers
deslop --skip noglobals  # skip specific analyzers
deslop --json ./...      # emit JSON diagnostics
```

You can also run `deslop` through `go vet`:

```sh
go vet -vettool=$(which deslop) ./...
```

Generated files (`// Code generated ... DO NOT EDIT.`) are skipped by all analyzers.

## Analyzers

### Libraries & architecture

| Analyzer | Flags | Suggests |
|----------|-------|----------|
| `envcheck` | `os.Getenv`, `os.LookupEnv` (skips `internal/env`, tests) | `internal/env` with `caarlos0/env/v11` |
| `clicheck` | `os.Args` (outside `main`), `flag`, `pflag`, `cobra`, `urfave/cli` (skips `internal/cli`, tests) | `internal/cli` with `livebud/cli` |
| `muxcheck` | `http.NewServeMux`, `gorilla/mux`, `httprouter`, `chi`, `gin`, `echo` (skips tests) | `livebud/mux` |
| `nolog` | stdlib `log` package (skips tests) | `log/slog` + `matthewmueller/logs` |
| `nofmt` | `fmt.Print`, `fmt.Printf`, `fmt.Println` (skips tests) | structured logging or an explicit `io.Writer` |

### Test style

| Analyzer | Flags |
|----------|-------|
| `notabletest` | Table-driven tests (anonymous struct slices/maps, or named struct collections with `t.Run`) |
| `ischeck` | `t.Fatal`/`t.Error` for assertions (outside `t.Helper()`), `stretchr/testify` imports |
| `testnaming` | `Test_Something` underscored test names |
| `testpkg` | `*_test.go` files not using an external `<pkg>_test` package |
| `testhelper` | Test helpers accepting `*testing.T` instead of `testing.TB`, or missing `t.Helper()` |

### Error handling

| Analyzer | Flags |
|----------|-------|
| `errpath` | `if err == nil` (escape hatch: `nil == err`) |
| `errwrap` | `fmt.Errorf` passing an error without `%w` |
| `errorsis` | Direct `==`/`!=` comparisons between errors — use `errors.Is` instead |
| `noerrorsas` | `errors.As` and error type assertions — use `errors.AsType[T](err)` instead |
| `lowercaseerror` | `fmt.Errorf`/`errors.New` starting with an uppercase letter |
| `noerrdiscard` | Discarding errors via `_` assignment |

### Code style & naming

| Analyzer | Flags |
|----------|-------|
| `noelse` | Superfluous `else` after a returning/breaking `if` (allows terminating or scoped `if-init` `else if`) and long non-returning `else` blocks (> 3 statements) |
| `nocommentedcode` | Commented-out Go code (`:=` assignments and `ident.Method(` calls) |
| `noglobals` | Exported package-level `var` (allows `error` sentinels, `//go:embed`, `_`, unexported) |
| `nogetter` | Methods and interface methods named `GetX` (allows `var _ Interface = (*T)(nil)`, `internal/cli` command handlers, and `// implements`) |
| `noinit` | `init()` functions |
| `nonakedreturn` | Bare `return` in named-return functions |
| `nostutter` | Exported type names that repeat the package name (allows exact match like `user.User`) |
| `noiprefix` | Interface names prefixed with `I` (e.g. `IStore`) |
| `acronymcase` | All-caps acronyms in declarations (`UserID` → `UserId`, `SSEStream` → `SseStream`; allows `CLI`, `FS`, `DB`, `OS`, `IO`, `EOF`, `OK`) |
| `recvname` | Method receivers longer than 2 characters or generic names (`self`, `this`, `me`) |
| `structfield` | Struct declarations with multiple fields on one line (`Username, Password string`) |
| `contextfirst` | Exported functions/methods where `context.Context` is not the first parameter |
| `nocontextbg` | `context.Background()`/`TODO()` outside `main`, `internal/cli`, tests |

### Complexity

| Analyzer | Limit |
|----------|-------|
| `nesting` | Max depth 3 |
| `params` | Max 4 parameters (excluding `context.Context`, `testing.TB`, and `New`/`Load`/`Open`/`Dial` constructors) |
| `funcnaming` | Max 30 chars (45 for `Test*`/`Benchmark*`/`Fuzz*`/`Example*`) |
| `funclength` | Max 500 lines per function |
