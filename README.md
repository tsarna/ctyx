# ctyx

Extensions to [go-cty](https://github.com/zclconf/go-cty): rich capsule types
and function sets for cty / HCL2 evaluation contexts.

```sh
go get github.com/tsarna/ctyx
```

One module, twelve packages. The module requires every package's dependencies,
but Go only builds what you import: take `ctyx/sqidcty` and nothing geographic
is downloaded or compiled. All of them are small, pure-Go and dependency-free
in their own right, which is why one module rather than several.

## Packages

| Package | Provides |
|---|---|
| [`richcty`](richcty) | Generic capability interfaces (`Stringable`, `Gettable`, `Watchable`, …), the dispatcher functions that drive them (`get`, `set`, `tostring`, `length`, …), and the `_ctx` / `_capsule` rich-object convention the other packages build on. |
| [`go2cty2go`](go2cty2go) | Conversion between Go native types and cty values, handling the nested collections, exact integers and capsule round-trips that `gocty` cannot. |
| [`bytescty`](bytescty) | A capsule type for immutable byte slices with an optional MIME content type, plus base64 and encoding functions. |
| [`urlcty`](urlcty) | A URL rich-object type and the `url::` function namespace. |
| [`timecty`](timecty) | `time` and `duration` capsule types and the `time::`, `duration::` and `dns::` namespaces, including strftime-style formatting and ISO-8601 durations. |
| [`geocty`](geocty) | A `geopoint` type with geographic, geodesic, geometric, solar and celestial functions under `geo::` and `sky::`. |
| [`randcty`](randcty) | Random number and list-sampling functions under `rand::`. |
| [`sqidcty`](sqidcty) | [sqids](https://sqids.org) encode and decode functions. |
| [`barcodecty`](barcodecty) | Barcode image generation across 11 formats, returning PNG images as `bytes` objects. |
| [`envcty`](envcty) | Process environment variables as a `map(string)` keyed by their real names, for an `env` variable in an eval context. |
| [`httpstatuscty`](httpstatuscty) | The HTTP status codes as named number constants, plus a `bycode` map back from code to name, for an `http_status` variable in an eval context. |
| [`unitcty`](unitcty) | A `unit` capsule type, a registry of units across 15 dimensions, a `units` namespace object, and `unit::convert` with its companion functions under `unit::`. |

Each package has its own README with a full function reference. Only `bytescty`,
`urlcty`, `timecty` and `geocty` depend on other packages here; the rest are
self-contained.

## functy externs

Most packages ship an `externs.cty` alongside their Go code, holding
[functy](https://github.com/tsarna/functy) `//functy:extern` signature
declarations. A cty `function.Spec` cannot express a non-trailing optional
parameter, a union-typed parameter, or an overload — it has one signature, and
faking optionality with a variadic erases the parameter's name, type and
default. The extern declarations restore that information for `help()`,
generated documentation and editor tooling. They are never compiled and declare
nothing callable; a host registers them via `Externs()` and the filename each
package reports for diagnostics.

## History

Nine of these packages were previously separate repositories
(`rich-cty-types`, `go2cty2go`, `rand-cty-funcs`, `url-cty-funcs`,
`bytes-cty-type`, `time-cty-funcs`, `sqid-cty-funcs`, `geo-cty-funcs`,
`barcode-cty-func`). Their full commit histories are preserved here; the
originals are archived and deprecated in favour of this module.

Each package's pre-merge release history remains in its own `CHANGELOG.md`.
The root `CHANGELOG.md` is the living one, covering the module as a whole.

## License

Apache 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).
