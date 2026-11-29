# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This is the living changelog for the module as a whole. Each package's release
history from before the merge stays in its own `CHANGELOG.md`, frozen — those
versions belonged to modules that no longer exist.

## [Unreleased]

## [0.10.0] - 2026-11-29

### Added

- **`httpstatuscty`** — the HTTP status codes as a cty value. `Object()` builds
  an object of number constants named as in `net/http` without the `Status`
  prefix (`OK`, `NotFound`, …) plus a `bycode` map from code to name; `ByCode()`
  and `Codes()` provide the map and the Go table on their own. Does not import
  `net/http`.

## [0.9.0] - 2026-11-28

### Added

- **`unitcty`** — units of measure and conversion. A `Registry` of units, with
  `Stock()` providing the 143-unit catalogue across 15 dimensions. `Namespace()`
  builds the `units` object of `unit` capsules, and `Functions()` provides `unit()`,
  `unit::convert`, `unit::dimension`, `unit::compatible`, `unit::symbol`,
  `unit::name` and `unit::all`. Hosts add their own units with `Add`, using
  `Scaled`, `Canonical` or a `Def` with arbitrary `To`/`From` functions. Ships
  `externs.cty` declarations for the `unit::` functions.

## [0.8.0] - 2026-11-28

### Added

- **`envcty`** — process environment variables as a cty `map(string)` keyed by
  their real names: `Map()` reads `os.Environ()`, `MapFrom(environ)` an
  environment you supply. It replaces the identical copies in vinculum
  (`hclutil.EnvObject`) and dxfs (`config.envMap`).

## [0.7.0] - 2026-11-27

### Added

- Initial release as a single module. `ctyx` merges nine previously separate
  repositories, each of which provided one cty helper package, with their full
  commit histories preserved.

### Changed

- **Import paths.** Every package moved to a directory of this module, named for
  the package:

  | Was | Now |
  |---|---|
  | `github.com/tsarna/rich-cty-types` | `github.com/tsarna/ctyx/richcty` |
  | `github.com/tsarna/go2cty2go` | `github.com/tsarna/ctyx/go2cty2go` |
  | `github.com/tsarna/rand-cty-funcs` | `github.com/tsarna/ctyx/randcty` |
  | `github.com/tsarna/url-cty-funcs` | `github.com/tsarna/ctyx/urlcty` |
  | `github.com/tsarna/bytes-cty-type` | `github.com/tsarna/ctyx/bytescty` |
  | `github.com/tsarna/time-cty-funcs` | `github.com/tsarna/ctyx/timecty` |
  | `github.com/tsarna/sqid-cty-funcs` | `github.com/tsarna/ctyx/sqidcty` |
  | `github.com/tsarna/geo-cty-funcs` | `github.com/tsarna/ctyx/geocty` |
  | `github.com/tsarna/barcode-cty-func` | `github.com/tsarna/ctyx/barcodecty` |

  Package names are unchanged, so an import that was aliased to the package name
  (`richcty`, `timecty`, `bytescty`, …) needs only its path updated — the alias
  is now redundant but still correct.

- **License is Apache 2.0**, with a `NOTICE`, for the whole module. Eight of the
  nine packages arrived under BSD 2-Clause and are relicensed here by their sole
  copyright holder; `rich-cty-types` was already Apache 2.0.

- **Extern diagnostic filenames** now carry the new location. Each package
  registers its embedded `externs.cty` under a filename that functy prints in
  extern-collision diagnostics, and seven of those hardcoded the old repository
  name. They are now `ctyx/<package>/externs.cty`, matching how vinculum
  registers its own in-tree externs. These strings are diagnostic labels only —
  nothing resolves, matches or compares them.

- **Dependency versions unified** by a single `go mod tidy`, resolving skew the
  separate repositories had drifted into: `go-cty` v1.20.0, `testify` v1.12.1,
  and `go.yaml.in/yaml/v3` in place of `gopkg.in/yaml.v3`.

### Removed

- Per-package `go.mod`, `go.sum`, `LICENSE`, `.gitignore`, `renovate.json` and CI
  workflow, replaced by one of each at the root.
- Per-package CI badges and `go get` instructions from the package READMEs: a
  directory inside a module is not independently installable.
