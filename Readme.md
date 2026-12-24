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
deslop ./...
```

Generated files (`// Code generated ... DO NOT EDIT.`) are skipped by all analyzers.

## Analyzers

### Libraries & architecture

| Analyzer | Flags | Suggests |
|----------|-------|----------|
| `envcheck` | `os.Getenv`, `os.LookupEnv` (skips `internal/env`, `scripts/`, tests) | `internal/env` with `caarlos0/env/v11` |
| `clicheck` | `os.Args` (outside `main`), `flag`, `pflag`, `cobra`, `urfave/cli` (skips `internal/cli`, `scripts/`, tests) | `internal/cli` with `livebud/cli` |
| `muxcheck` | `http.NewServeMux`, `gorilla/mux`, `httprouter`, `chi`, `gin`, `echo` | `livebud/mux` |
| `nolog` | stdlib `log` package (skips `scripts/`, tests) | `log/slog` + `matthewmueller/logs` |
| `nofmt` | `fmt.Print`, `fmt.Printf`, `fmt.Println` (skips `scripts/`, tests) | structured logging or an explicit `io.Writer` |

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
| `noerrorsas` | `errors.As` — use `errors.AsType[T](err)` instead |
| `lowercaseerror` | `fmt.Errorf`/`errors.New` starting with an uppercase letter |
| `noerrdiscard` | Discarding errors via `_` assignment |

### Code style & naming

| Analyzer | Flags |
|----------|-------|
| `noelse` | Superfluous `else` blocks after a returning/breaking `if` (allows terminating `else if`) |
| `noglobals` | Exported package-level `var` (allows `error` sentinels, `//go:embed`, `_`, unexported) |
| `nogetter` | Methods and interface methods named `GetX` (escape hatch: `// implements`) |
| `noinit` | `init()` functions |
| `nonakedreturn` | Bare `return` in named-return functions |
| `nostutter` | Exported type names that repeat the package name (allows exact match like `user.User`) |
| `noiprefix` | Interface names prefixed with `I` (e.g. `IStore`) |
| `acronymcase` | All-caps acronyms in declarations (`UserID` → `UserId`, `BaseURL` → `BaseUrl`) |
| `contextfirst` | Exported functions/methods where `context.Context` is not the first parameter |
| `nocontextbg` | `context.Background()`/`TODO()` outside `main`, `internal/cli`, `scripts/`, tests |

### Complexity

| Analyzer | Default | Flag |
|----------|---------|------|
| `nesting` | Max depth 3 | `-nesting.max` |
| `params` | Max 4 parameters (excluding `context.Context`) | `-params.max` |
| `funcnaming` | Max 30 character function name (skips tests) | `-funcnaming.max` |
| `funclength` | Max 500 lines per function | `-funclength.max` |
