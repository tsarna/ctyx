# envcty

Process environment variables as a [go-cty](https://github.com/zclconf/go-cty)
value, for HCL2 evaluation contexts that offer them to expressions as `env`.

## Installation

```
go get github.com/tsarna/ctyx
```

## Usage

```go
import (
    "github.com/hashicorp/hcl/v2"
    "github.com/tsarna/ctyx/envcty"
    "github.com/zclconf/go-cty/cty"
)

ctx := &hcl.EvalContext{
    Variables: map[string]cty.Value{
        "env": envcty.Map(),
    },
}
```

`Map()` reads `os.Environ()`. `MapFrom(environ)` builds the same value from an
environment you supply, in `os.Environ`'s `KEY=value` form — a child process's,
or a fixed one in tests.

## Semantics

The value is a `map(string)` keyed by the variables' real names, never
rewritten into identifiers:

```hcl
home = env.HOME                    # a name that is a valid identifier
odd  = env["A.B"]                  # any other name
port = try(env.PORT, "8080")       # only set variables are present,
port = lookup(env, "PORT", "8080") # so reading an unset one is an error
```

A map rather than an object, because an object would have to rewrite names HCL
does not accept as attribute names, and rewritten names can collide with real
ones.

- **Repeated names.** When a name appears more than once the first entry wins,
  as it does for `os.Getenv`.
- **Leading `=`.** The separator is searched for from the second byte, so
  Windows' per-drive working directories (`=C:=C:\dir`) keep their names; an
  entry such as `=value` has the empty name. An entry with no separator is
  skipped.
- **Unicode.** cty keys maps by NFC-normalized strings, so names that differ
  only in Unicode composition count as the same name, and the first wins.
- **Empty environment.** An empty `map(string)`, not an object or null.

Expressions can quote the values they read in diagnostics, so a mistake in an
expression that reads a secret from `env` can print the secret.
