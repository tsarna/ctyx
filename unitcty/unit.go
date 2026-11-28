package unitcty

import (
	"context"
	"fmt"
	"math"
	"reflect"

	"github.com/zclconf/go-cty/cty"
)

// Unit is one registered unit of measure. It carries no magnitude: it says what a
// number is denominated in, and how to reach its dimension's canonical unit and back.
//
// A Unit is only ever made by a Registry, and is immutable once made.
type Unit struct {
	name      string
	symbol    string
	dimension string
	canonical *Unit // the dimension's canonical unit; itself, for the canonical unit
	to        func(float64) float64
	from      func(float64) float64
	aliases   []string
	summary   string
	doc       string
}

// Name is the unit's attribute name under `units.*`. For a unit registered with
// aliases it is the primary name, never an alias.
func (u *Unit) Name() string { return u.name }

// Symbol is the unit's conventional symbol ("km", "nmi", "°"), which tostring()
// returns. It may be empty, as it is for the dimensionless `ratio`.
func (u *Unit) Symbol() string { return u.symbol }

// Dimension is the name of the unit's dimension ("length", "temperature").
func (u *Unit) Dimension() string { return u.dimension }

// IsCanonical reports whether u is its dimension's canonical unit.
func (u *Unit) IsCanonical() bool { return u.canonical == u }

// CanonicalUnit is the canonical unit of u's dimension, which every conversion in the
// dimension passes through.
func (u *Unit) CanonicalUnit() *Unit { return u.canonical }

// Aliases are the unit's other attribute names under `units.*`, if any.
func (u *Unit) Aliases() []string { return append([]string(nil), u.aliases...) }

// Summary is a one-line description of the unit: its full name, and its definition
// where that adds something ("International nautical mile, 1852 m exactly").
func (u *Unit) Summary() string { return u.summary }

// Doc is longer Markdown documentation for the unit, empty for most.
func (u *Unit) Doc() string { return u.doc }

// ToString returns the unit's symbol. It implements richcty.Stringable, which is what
// tostring() dispatches to.
func (u *Unit) ToString(_ context.Context) (string, error) { return u.symbol, nil }

func (u *Unit) toCanonical(n float64) float64 {
	if u.to == nil {
		return n
	}
	return u.to(n)
}

func (u *Unit) fromCanonical(n float64) float64 {
	if u.from == nil {
		return n
	}
	return u.from(n)
}

// Compatible reports whether a and b measure the same dimension, so that one converts
// to the other: they share a dimension and a canonical unit. Units from two different
// registries are compatible when both registered the same canonical unit for the same
// dimension.
func Compatible(a, b *Unit) bool {
	if a == nil || b == nil {
		return false
	}
	if a.canonical == b.canonical {
		return true
	}
	return a.dimension == b.dimension && a.canonical.name == b.canonical.name
}

// Convert converts n from one unit to another of the same dimension, through the
// dimension's canonical unit: from's toCanonical, then to's fromCanonical.
//
// It fails when the units are not Compatible, and when the result is not a finite
// number — 0 L/100km, for instance, is no distance-per-volume at all.
func Convert(n float64, from, to *Unit) (float64, error) {
	if from == nil || to == nil {
		return 0, fmt.Errorf("unit is nil")
	}
	if !Compatible(from, to) {
		if from.dimension == to.dimension {
			return 0, fmt.Errorf("cannot convert %s to %s: both are %s, but through different canonical units (%s, %s)",
				from.name, to.name, from.dimension, from.canonical.name, to.canonical.name)
		}
		return 0, fmt.Errorf("cannot convert %s (%s) to %s (%s)", from.name, from.dimension, to.name, to.dimension)
	}
	if from == to {
		return n, nil
	}
	out := to.fromCanonical(from.toCanonical(n))
	if math.IsNaN(out) || math.IsInf(out, 0) {
		return 0, fmt.Errorf("converting %v %s to %s does not give a finite number", n, from.name, to.name)
	}
	return out, nil
}

// UnitCapsuleType is the cty capsule type of a unit, whose friendly name, and so
// whose typeof(), is "unit". Two unit values are equal when they are the same
// registered unit, so `units.gallon == units.us_gallon`.
var UnitCapsuleType = cty.CapsuleWithOps("unit", reflect.TypeOf(Unit{}), &cty.CapsuleOps{
	Equals: func(a, b any) cty.Value {
		return cty.BoolVal(a.(*Unit) == b.(*Unit))
	},
	RawEquals: func(a, b any) bool {
		return a.(*Unit) == b.(*Unit)
	},
	GoString: func(val any) string {
		return "units." + val.(*Unit).name
	},
	TypeGoString: func(_ reflect.Type) string {
		return "unit"
	},
})

// Value wraps u in a cty capsule value.
func (u *Unit) Value() cty.Value {
	return cty.CapsuleVal(UnitCapsuleType, u)
}

// GetUnit extracts a *Unit from a unit capsule value. Use Registry.Resolve to accept
// a unit's name or symbol as well.
func GetUnit(val cty.Value) (*Unit, error) {
	if val.Type() != UnitCapsuleType {
		return nil, fmt.Errorf("expected unit, got %s", val.Type().FriendlyName())
	}
	return val.EncapsulatedValue().(*Unit), nil
}

// Def is one registration. To and From are nil iff Canonical.
type Def struct {
	Name      string // attribute name under units.*
	Symbol    string // tostring()
	Dimension string
	Canonical bool
	To        func(float64) float64 // → canonical
	From      func(float64) float64 // canonical →

	// Aliases are further attribute names for the same unit: `units.us_gallon` is
	// `units.gallon`. unit::name() returns Name, never an alias.
	Aliases []string

	// Summary is a one-line description, conventionally the unit's full name.
	Summary string
	// Doc is optional longer Markdown documentation.
	Doc string
}

// Scaled is sugar for a plain ratio unit: the overwhelming majority. perCanonical is
// how many canonical units one of this unit is — 1000 for a kilometer, whose
// canonical unit is the meter.
func Scaled(name, symbol, dimension string, perCanonical float64) Def {
	return Def{
		Name:      name,
		Symbol:    symbol,
		Dimension: dimension,
		To:        func(n float64) float64 { return n * perCanonical },
		From:      func(n float64) float64 { return n / perCanonical },
	}
}

// Canonical declares the canonical unit of a dimension.
func Canonical(name, symbol, dimension string) Def {
	return Def{Name: name, Symbol: symbol, Dimension: dimension, Canonical: true}
}
