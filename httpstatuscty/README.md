# httpstatuscty

The HTTP status codes as a [go-cty](https://github.com/zclconf/go-cty) value,
for HCL2 evaluation contexts that offer them to expressions as named constants.

```hcl
status = http_status.NoContent         # 204
ok     = code == http_status.OK        # 200
name   = http_status.bycode["404"]     # "NotFound"
```

## Installation

```
go get github.com/tsarna/ctyx
```

## Usage

```go
import (
    "github.com/hashicorp/hcl/v2"
    "github.com/tsarna/ctyx/httpstatuscty"
    "github.com/zclconf/go-cty/cty"
)

ctx := &hcl.EvalContext{
    Variables: map[string]cty.Value{
        "http_status": httpstatuscty.Object(),
    },
}
```

| Function | Returns |
|---|---|
| `Object()` | An object with one number attribute per status code, plus `bycode`. |
| `ByCode()` | A `map(string)` from each code, as a decimal string, to its name. |
| `Codes()` | A copy of the codes by name, as a Go `map[string]int`. |

## Semantics

- **Names.** Attributes are named as in Go's `net/http`, without the `Status`
  prefix: `OK`, `NotFound`, `Teapot`, `HTTPVersionNotSupported`. Every code
  `net/http` gives a status text — all the standard 1xx–5xx codes — is present.
- **`bycode`.** The one attribute that is not a status code. It goes the other
  way, from a code you were given back to its name. Its keys are strings, but
  HCL converts an integer index to a string, so `http_status.bycode[404]` works
  too. An unknown code is an error; use `lookup(http_status.bycode, code, "")`
  or `try()` for a fallback.
- **An object, not a map.** The names are fixed, so reading a misspelled one,
  such as `http_status.NotFund`, is an unknown-attribute error that tooling can
  report before the expression runs.

The codes are written out rather than taken from `net/http`'s constants, so
importing this package does not link `net/http` into your program; a test
keeps the two in step.
