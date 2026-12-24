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
