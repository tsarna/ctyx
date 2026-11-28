package unitcty

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
)

type fixture struct {
	units cty.Value
	funcs map[string]function.Function
}

func newFixture() fixture {
	r := Stock()
	return fixture{units: r.Namespace(), funcs: r.Functions()}
}

func (f fixture) u(name string) cty.Value { return f.units.GetAttr(name) }

func (f fixture) call(t *testing.T, name string, args ...cty.Value) cty.Value {
	t.Helper()
	v, err := f.funcs[name].Call(args)
	require.NoError(t, err, name)
	return v
}

func (f fixture) callErr(name string, args ...cty.Value) error {
	_, err := f.funcs[name].Call(args)
	return err
}

func num(v cty.Value) float64 {
	n, _ := v.AsBigFloat().Float64()
	return n
}

func TestNamespace(t *testing.T) {
	f := newFixture()
	ty := f.units.Type()
	assert.True(t, ty.IsObjectType())
	assert.True(t, ty.HasAttribute("kilometer"))
	assert.True(t, ty.HasAttribute("us_gallon"))
	assert.False(t, ty.HasAttribute("kilometre"))
	assert.Len(t, ty.AttributeTypes(), len(Stock().Names()))

	km := f.u("kilometer")
	assert.Equal(t, UnitCapsuleType, km.Type())
	assert.Equal(t, "unit", km.Type().FriendlyName())
	assert.Equal(t, "units.kilometer", km.GoString())

	assert.True(t, f.u("gallon").Equals(f.u("us_gallon")).True())
	assert.False(t, f.u("gallon").Equals(f.u("imperial_gallon")).True())
	assert.True(t, f.u("gallon").RawEquals(f.u("us_gallon")))
}

func TestToString(t *testing.T) {
	f := newFixture()
	u, err := GetUnit(f.u("nautical_mile"))
	require.NoError(t, err)
	s, err := u.ToString(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "nmi", s)

	_, err = GetUnit(cty.StringVal("nmi"))
	assert.Error(t, err)
}

func TestUnitFunc(t *testing.T) {
	f := newFixture()
	km := f.u("kilometer")
	assert.True(t, f.call(t, "unit", cty.StringVal("km")).RawEquals(km))
	assert.True(t, f.call(t, "unit", cty.StringVal("kilometer")).RawEquals(km))
	assert.ErrorContains(t, f.callErr("unit", cty.StringVal("kilometre")), "unknown unit")
}

func TestConvertFunc(t *testing.T) {
	f := newFixture()
	got := f.call(t, "unit::convert", cty.NumberFloatVal(1000), f.u("meter"), f.u("kilometer"))
	assert.InDelta(t, 1.0, num(got), 1e-12)

	got = f.call(t, "unit::convert", cty.NumberFloatVal(100), f.u("celsius"), f.u("fahrenheit"))
	assert.InDelta(t, 212.0, num(got), 1e-9)

	// Strings resolve by name or symbol, either side.
	got = f.call(t, "unit::convert", cty.NumberIntVal(12), cty.StringVal("ft"), f.u("meter"))
	assert.InDelta(t, 3.6576, num(got), 1e-12)
	got = f.call(t, "unit::convert", cty.NumberIntVal(1), cty.StringVal("mile"), cty.StringVal("km"))
	assert.InDelta(t, 1.609344, num(got), 1e-12)

	// Results equal the decimal literal a config would compare them with.
	got = f.call(t, "unit::convert", cty.NumberIntVal(1), f.u("inch"), f.u("meter"))
	want, _ := cty.ParseNumberVal("0.0254")
	assert.True(t, got.Equals(want).True(), "got %s", got.AsBigFloat().String())

	assert.ErrorContains(t,
		f.callErr("unit::convert", cty.NumberIntVal(1), f.u("meter"), f.u("celsius")),
		"cannot convert meter (length) to celsius (temperature)")
	assert.ErrorContains(t,
		f.callErr("unit::convert", cty.NumberIntVal(1), cty.StringVal("furlong"), f.u("meter")),
		"unknown unit")
	assert.Error(t, f.callErr("unit::convert", cty.NumberIntVal(1), cty.NumberIntVal(2), f.u("meter")))
	assert.Error(t, f.callErr("unit::convert", cty.NumberIntVal(1), cty.NullVal(UnitCapsuleType), f.u("meter")))

	unknown := f.call(t, "unit::convert", cty.UnknownVal(cty.Number), f.u("meter"), f.u("kilometer"))
	assert.False(t, unknown.IsKnown())
	assert.Equal(t, cty.Number, unknown.Type())
}

func TestDescriptiveFuncs(t *testing.T) {
	f := newFixture()
	assert.Equal(t, "length", f.call(t, "unit::dimension", f.u("fathom")).AsString())
	assert.Equal(t, "temperature", f.call(t, "unit::dimension", cty.StringVal("°F")).AsString())
	assert.Equal(t, "km/h", f.call(t, "unit::symbol", f.u("kilometer_per_hour")).AsString())
	assert.Equal(t, "gallon", f.call(t, "unit::name", f.u("us_gallon")).AsString())
	assert.Equal(t, "kibibyte", f.call(t, "unit::name", cty.StringVal("KiB")).AsString())

	assert.True(t, f.call(t, "unit::compatible", f.u("mile"), f.u("fathom")).True())
	assert.True(t, f.call(t, "unit::compatible", f.u("mile_per_gallon"), cty.StringVal("L/100km")).True())
	assert.False(t, f.call(t, "unit::compatible", f.u("mile"), f.u("acre")).True())
}

func TestAllFunc(t *testing.T) {
	f := newFixture()
	all := f.call(t, "unit::all")
	assert.Equal(t, len(Stock().Units()), all.LengthInt(), "each unit once, aliases not repeated")

	temps := f.call(t, "unit::all", cty.StringVal("temperature")).AsValueSlice()
	require.Len(t, temps, 4)
	names := make([]string, len(temps))
	for i, v := range temps {
		u, _ := GetUnit(v)
		names[i] = u.Name()
	}
	assert.Equal(t, []string{"kelvin", "celsius", "fahrenheit", "rankine"}, names)

	assert.ErrorContains(t, f.callErr("unit::all", cty.StringVal("lenght")), "unknown dimension")
	assert.Error(t, f.callErr("unit::all", cty.StringVal("length"), cty.StringVal("junk")))

	empty := NewRegistry().Functions()["unit::all"]
	v, err := empty.Call(nil)
	require.NoError(t, err)
	assert.Equal(t, cty.List(UnitCapsuleType), v.Type())
	assert.Equal(t, 0, v.LengthInt())
}

// A host unit in a stock dimension is reachable from the functions and the namespace
// built after it was added.
func TestHostUnitThroughFunctions(t *testing.T) {
	r := Stock()
	require.NoError(t, r.Add(Scaled("fortnight", "fn", "time", 14*86400), Scaled("work_week", "wk", "time", 5*86400)))
	units, funcs := r.Namespace(), r.Functions()

	v, err := funcs["unit::convert"].Call([]cty.Value{cty.NumberIntVal(1), units.GetAttr("fortnight"), units.GetAttr("day")})
	require.NoError(t, err)
	assert.InDelta(t, 14.0, num(v), 1e-9)

	_, err = funcs["unit"].Call([]cty.Value{cty.StringVal("wk")})
	assert.ErrorContains(t, err, "ambiguous")
}
