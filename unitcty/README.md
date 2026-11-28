# unitcty

Units of measure and conversion between them, for
[go-cty](https://github.com/zclconf/go-cty) / HCL2 evaluation contexts: a `units`
object of unit values, and the `unit::` functions over them.

```hcl
unit::convert(1000.0, units.meter, units.kilometer)               # → 1
unit::convert(60.0, units.mile_per_hour, units.meter_per_second)  # → 26.8224
unit::convert(100.0, units.celsius, units.fahrenheit)             # → 212
unit::convert(30.0, units.mile_per_gallon, units.liter_per_100_kilometer) # → 7.84
```

A unit is a capsule value carrying no magnitude. `tostring()` gives its symbol
(`"km"`, `"m/s"`, `"°"`) and `typeof()` gives `"unit"`. Because units are
attributes of `units` rather than strings, `units.kilometre` is an
unknown-attribute error when the config loads, not a failed conversion when it
runs, and completion on `units.` lists every unit.

## Installation

```
go get github.com/tsarna/ctyx
```

## Usage

```go
import (
    "github.com/hashicorp/hcl/v2"
    "github.com/tsarna/ctyx/unitcty"
)

r := unitcty.Stock()       // the built-in catalogue, a fresh copy
ctx := &hcl.EvalContext{
    Variables: map[string]cty.Value{"units": r.Namespace()},
    Functions: r.Functions(),
}
```

`Namespace()` and `Functions()` freeze the registry: add units before calling
either. There is no package-level registry. A host holds one or more `*Registry`
values.

## Functions

| Name | Signature | Purpose |
|---|---|---|
| `unit` | `unit(string) → unit` | The unit with this attribute name, alias or symbol: `unit("km")`, `unit("kilometer")`. Names are tried first. A symbol has to belong to exactly one unit. |
| `unit::convert` | `convert(number, unit, unit) → number` | Convert between two units of the same dimension. |
| `unit::dimension` | `dimension(unit) → string` | `"length"`, `"temperature"`, … |
| `unit::compatible` | `compatible(unit, unit) → bool` | Whether the two units share a dimension. |
| `unit::symbol` | `symbol(unit) → string` | The same as `tostring()`. |
| `unit::name` | `name(unit) → string` | The attribute name under `units.*`, the inverse of `unit()`. An alias gives its primary name. |
| `unit::all` | `all(dimension?) → list(unit)` | Every unit, once each, in catalogue order, or the units of one dimension. An unknown dimension is an error. |

Every function that takes a unit also takes a string, which it resolves the way
`unit()` does. That lets a unit carried in data work directly:
`unit::convert(v, ctx.msg.unit, units.meter)`. In hand-written config, prefer
`units.*`, which is checked when the config loads.

Conversion fails when the units are of different dimensions, and when the result
is not a finite number. Converting 0 L/100km is an example.

### Rates

To turn a rate in one unit into a rate in another, convert *one* of the span and
multiply by the rate:

```hcl
0.042 * unit::convert(1, units.average_month, units.hour)   # $/hour → $/month: 30.68
```

`unit::convert(1, from, to)` is how many `to` there are in one `from`. Converting
the rate itself needs the arguments reversed, because a rate's unit is in its
denominator.

## Registering units

```go
// A Def is one registration. To and From are nil iff Canonical.
type Def struct {
    Name      string                // attribute name under units.*
    Symbol    string                // tostring()
    Dimension string
    Canonical bool
    To        func(float64) float64 // → canonical
    From      func(float64) float64 // canonical →
    Aliases   []string              // more attribute names for the same unit
    Summary   string                // one line: the unit's full name
    Doc       string                // optional longer Markdown
}

func Scaled(name, symbol, dimension string, perCanonical float64) Def
func Canonical(name, symbol, dimension string) Def
```

Each dimension has one canonical unit, and every conversion goes through it:
`convert(n, from, to)` is `to.From(from.To(n))`. A unit added to an existing
dimension only has to say how it relates to that dimension's canonical unit. The
catalogue below marks the canonical unit of each dimension in **bold**.

```go
r := unitcty.Stock()
err := r.Add(unitcty.Scaled("billing_month", "mo", "time", 730*3600))
```

A host can also add a new dimension. Its first unit must be the canonical one,
and its other units do not have to be ratios:

```go
err := r.Add(
    unitcty.Canonical("widget", "wdg", "throughput"),
    unitcty.Scaled("kilowidget", "kwdg", "throughput", 1000),
    unitcty.Def{Name: "widget_grade", Symbol: "°W", Dimension: "throughput",
        To: func(n float64) float64 { return n * n }, From: math.Sqrt},
)
```

`Add` adds all of its units or none of them. It returns an error when the
registry is frozen, a name or alias is not an identifier or is already taken, a
dimension is empty, a dimension gets a second canonical unit, a unit's dimension
has no canonical unit yet, or the `To`/`From` functions do not match `Canonical`.

Two units are compatible when they have the same dimension and the same
canonical unit, even if they come from different registries.

From Go, `Convert(n, from, to)` and `Compatible(a, b)` work on `*Unit`.
`GetUnit` takes a `*Unit` out of a capsule. `Registry.Lookup`, `Resolve`,
`Units`, `Names` and `Dimensions` read a registry. Each `*Unit` provides
`Summary()` and `Doc()` for generated documentation.

## Stock catalogue

There are 142 units in 15 dimensions. Factors use international definitions
(1 mile = 1609.344 m, 1 foot = 0.3048 m, 1 pound = 0.45359237 kg) and are exact
wherever the decimal value is.

| Dimension | Units |
|---|---|
| `length` | `millimeter`, `centimeter`, **`meter`**, `kilometer`, `inch`, `foot`, `yard`, `fathom`, `mile`, `nautical_mile` |
| `area` | `square_millimeter`, `square_centimeter`, **`square_meter`**, `square_kilometer`, `square_inch`, `square_foot`, `square_yard`, `square_mile`, `acre`, `hectare` |
| `volume` | `milliliter`, `liter`, `cubic_millimeter`, `cubic_centimeter`, **`cubic_meter`**, `cubic_inch`, `cubic_foot`, `cubic_yard`, `teaspoon`, `tablespoon`, `fluid_ounce`, `cup`, `pint`, `quart`, `gallon`, `imperial_fluid_ounce`, `imperial_pint`, `imperial_gallon` |
| `mass` | `milligram`, `gram`, **`kilogram`**, `ounce`, `pound`, `stone`, `metric_ton`, `short_ton`, `long_ton` |
| `temperature` | **`kelvin`**, `celsius`, `fahrenheit`, `rankine` |
| `time` | `nanosecond`, `microsecond`, `millisecond`, **`second`**, `minute`, `hour`, `day`, `week`, `average_month`, `average_year` |
| `speed` | **`meter_per_second`**, `kilometer_per_hour`, `mile_per_hour`, `foot_per_second`, `knot` |
| `energy` | **`joule`**, `kilojoule`, `calorie`, `kilocalorie`, `watt_hour`, `kilowatt_hour`, `megawatt_hour`, `btu` |
| `power` | `milliwatt`, **`watt`**, `kilowatt`, `megawatt`, `horsepower`, `metric_horsepower` |
| `pressure` | **`pascal`**, `hectopascal`, `kilopascal`, `bar`, `millibar`, `psi`, `atmosphere`, `inch_of_mercury` |
| `angle` | **`radian`**, `degree`, `gradian`, `arcminute`, `arcsecond` |
| `data` | **`bit`**, `byte`; `kilobit` … `terabit`; `kilobyte` … `petabyte`; `kibibit` … `tebibit`; `kibibyte` … `tebibyte` |
| `data_rate` | the same as `data` with `_per_second` added, and `/s` added to each symbol: **`bit_per_second`**, `megabit_per_second` (`Mbit/s`), `mebibyte_per_second` (`MiB/s`), … |
| `fuel_efficiency` | **`meter_per_cubic_meter`**, `kilometer_per_liter`, `mile_per_gallon`, `mile_per_imperial_gallon`, `liter_per_100_kilometer` (reciprocal) |
| `ratio` | **`ratio`** (no symbol), `percent`, `permille`, `basis_point`, `parts_per_million`, `parts_per_billion` |

Naming rules:

- **No bare name where the bare name is ambiguous.** There is no `ton`, only
  `short_ton`, `long_ton` and `metric_ton`. There is no `month` or `year`,
  because neither has a fixed length.
- **`average_month` and `average_year`** use the Julian convention:
  365.25 days and a twelfth of that, 30.4375 days. They are for rates and
  estimates, never for calendar arithmetic, which is what `time::add_months` is
  for. Cloud vendors bill a month as 730 hours, which is 30 minutes shorter than
  `average_month`. A host that needs to match a vendor's estimate registers
  that convention itself, like the `billing_month` example above.
- **US customary is the bare name, and the imperial unit is prefixed:**
  `gallon` and `imperial_gallon`. `gallon`, `pint`, `quart`, `cup` and
  `fluid_ounce` also have `us_` aliases. `cup` is the 8 US fl oz customary cup,
  not the 240 mL legal cup.
- `horsepower` is mechanical horsepower, and `metric_horsepower` is PS.
  `calorie` is the thermochemical calorie, and `kilocalorie` is the food
  calorie.
- Every stock unit has its own symbol, so `unit()` resolves any of them. A host
  unit that reuses a symbol makes that symbol ambiguous. Both units can still be
  resolved by name.

## Signature declarations

`externs.cty` declares the real signatures of the `unit::` functions for
[functy](https://github.com/tsarna/functy). Without it they cannot be described:
their unit parameters are a unit-or-string union, which cty calls `dynamic`, and
`unit::all`'s optional `dimension` has to be written as a variadic. A functy host
registers the `unit` type for `UnitCapsuleType`, then the declarations:

```go
parser.RegisterExterns(unitcty.Externs(), unitcty.ExternsFilename)
```
