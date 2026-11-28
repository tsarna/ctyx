package unitcty

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
)

// Functions returns the unit functions over this registry, keyed by the name they are
// callable under. It freezes the registry.
//
// `unit` keeps a bare name: it is the type constructor, and reads as one —
// `unit("km")`, as `duration("1h30m")` does in timecty. Everything else is under
// `unit::`; a bare `convert` would be far too generic a name to take globally.
//
// Wherever a function takes a unit it also takes a string, resolved as unit() resolves
// it, so a unit carried in data — `{"value": 12.4, "unit": "ft"}` — needs no explicit
// unit() call. Prefer the capsule form in hand-written config: `units.kilometre` is an
// error when the config loads, `"kilometre"` only when the call runs.
func (r *Registry) Functions() map[string]function.Function {
	r.frozen = true
	return map[string]function.Function{
		"unit":             r.unitFunc(),
		"unit::convert":    r.convertFunc(),
		"unit::dimension":  r.unitStringFunc("The unit's dimension, such as \"length\" or \"temperature\".", (*Unit).Dimension),
		"unit::symbol":     r.unitStringFunc("The unit's symbol, such as \"km\"; the same as tostring().", (*Unit).Symbol),
		"unit::name":       r.unitStringFunc("The unit's attribute name under units.*, the inverse of unit(). For an alias it is the primary name: unit::name(units.us_gallon) is \"gallon\".", (*Unit).Name),
		"unit::compatible": r.compatibleFunc(),
		"unit::all":        r.allFunc(),
	}
}

const unitArgDesc = "A unit, or a string naming one by name or symbol."

func unitParam(name string) function.Parameter {
	return function.Parameter{Name: name, Type: cty.DynamicPseudoType, Description: unitArgDesc}
}

// unitArg extracts the unit from a unit capsule or a string. Strings resolve against
// the registry; capsules carry their own definition, so they need not come from it.
func (r *Registry) unitArg(args []cty.Value, i int) (*Unit, error) {
	v := args[i]
	switch v.Type() {
	case UnitCapsuleType:
		return v.EncapsulatedValue().(*Unit), nil
	case cty.String:
		u, err := r.Resolve(v.AsString())
		if err != nil {
			return nil, function.NewArgError(i, err)
		}
		return u, nil
	default:
		return nil, function.NewArgErrorf(i, "expected a unit or a string, got %s", v.Type().FriendlyName())
	}
}

// unitTyped returns a Type func that checks the given arguments are unit-shaped where
// that is known before the call, and reports ret.
func unitTyped(ret cty.Type, unitArgs ...int) function.TypeFunc {
	return func(args []cty.Value) (cty.Type, error) {
		for _, i := range unitArgs {
			switch t := args[i].Type(); t {
			case UnitCapsuleType, cty.String, cty.DynamicPseudoType:
			default:
				return cty.NilType, function.NewArgErrorf(i, "expected a unit or a string, got %s", t.FriendlyName())
			}
		}
		return ret, nil
	}
}

func (r *Registry) unitFunc() function.Function {
	return function.New(&function.Spec{
		Description: "The unit with the given name or symbol: unit(\"km\") and unit(\"kilometer\") are both units.kilometer. A name is tried first; a symbol must belong to exactly one unit. For units that arrive as data — prefer units.* in hand-written config, where a misspelling is caught when the config loads.",
		Params: []function.Parameter{
			{Name: "s", Type: cty.String, Description: "A unit's attribute name, alias, or symbol."},
		},
		Type: function.StaticReturnType(UnitCapsuleType),
		Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
			u, err := r.Resolve(args[0].AsString())
			if err != nil {
				return cty.NilVal, function.NewArgError(0, err)
			}
			return u.Value(), nil
		},
	})
}

func (r *Registry) convertFunc() function.Function {
	return function.New(&function.Spec{
		Description: "Convert a number from one unit to another of the same dimension: unit::convert(1000, units.meter, units.kilometer) is 1. To find how many of one unit are in another — a rate's multiplier — convert 1: unit::convert(1, units.average_month, units.hour) is 730.5.",
		Params: []function.Parameter{
			{Name: "n", Type: cty.Number, Description: "The quantity, in from units."},
			unitParam("from"),
			unitParam("to"),
		},
		Type: unitTyped(cty.Number, 1, 2),
		Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
			from, err := r.unitArg(args, 1)
			if err != nil {
				return cty.NilVal, err
			}
			to, err := r.unitArg(args, 2)
			if err != nil {
				return cty.NilVal, err
			}
			n, _ := args[0].AsBigFloat().Float64()
			out, err := Convert(n, from, to)
			if err != nil {
				return cty.NilVal, err
			}
			return decimalNumber(out), nil
		},
	})
}

// decimalNumber is the cty number of f's shortest decimal form, so a result of
// float64(0.0254) equals the literal 0.0254 rather than the binary fraction nearest it.
func decimalNumber(f float64) cty.Value {
	v, err := cty.ParseNumberVal(strconv.FormatFloat(f, 'g', -1, 64))
	if err != nil {
		return cty.NumberFloatVal(f)
	}
	return v
}

func (r *Registry) unitStringFunc(desc string, get func(*Unit) string) function.Function {
	return function.New(&function.Spec{
		Description: desc,
		Params:      []function.Parameter{unitParam("u")},
		Type:        unitTyped(cty.String, 0),
		Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
			u, err := r.unitArg(args, 0)
			if err != nil {
				return cty.NilVal, err
			}
			return cty.StringVal(get(u)), nil
		},
	})
}

func (r *Registry) compatibleFunc() function.Function {
	return function.New(&function.Spec{
		Description: "Whether two units measure the same dimension, so that unit::convert can convert between them.",
		Params:      []function.Parameter{unitParam("a"), unitParam("b")},
		Type:        unitTyped(cty.Bool, 0, 1),
		Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
			a, err := r.unitArg(args, 0)
			if err != nil {
				return cty.NilVal, err
			}
			b, err := r.unitArg(args, 1)
			if err != nil {
				return cty.NilVal, err
			}
			return cty.BoolVal(Compatible(a, b)), nil
		},
	})
}

func (r *Registry) allFunc() function.Function {
	return function.New(&function.Spec{
		Description: "Every registered unit, each once and in catalogue order, or only those of one dimension. For building a lookup map or a picker.",
		// Optional, which cty can only say with a variadic. See the externs.
		VarParam: &function.Parameter{
			Name:        "dimension",
			Type:        cty.String,
			Description: "Only units of this dimension, such as \"length\". An unknown dimension is an error.",
		},
		Type: func(args []cty.Value) (cty.Type, error) {
			if len(args) > 1 {
				return cty.NilType, fmt.Errorf("unit::all() takes at most 1 argument, got %d", len(args))
			}
			return cty.List(UnitCapsuleType), nil
		},
		Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
			dim := ""
			if len(args) == 1 {
				dim = args[0].AsString()
				if r.canonical[dim] == nil {
					return cty.NilVal, function.NewArgErrorf(0, "unknown dimension %q; known dimensions are %s",
						dim, strings.Join(r.sortedDimensions(), ", "))
				}
			}
			us := r.unitsOf(dim)
			if len(us) == 0 {
				return cty.ListValEmpty(UnitCapsuleType), nil
			}
			vals := make([]cty.Value, len(us))
			for i, u := range us {
				vals[i] = u.Value()
			}
			return cty.ListVal(vals), nil
		},
	})
}
