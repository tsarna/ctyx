package unitcty

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zclconf/go-cty/cty"
)

func TestAddRejects(t *testing.T) {
	ident := func(n float64) float64 { return n }
	for name, defs := range map[string][]Def{
		"duplicate name": {Canonical("widget", "w", "x"), Scaled("widget", "w2", "x", 2)},
		"alias collides with a name": {
			Canonical("widget", "w", "x"),
			withAliases(Scaled("kilowidget", "kw", "x", 1000), "widget"),
		},
		"second canonical":         {Canonical("widget", "w", "x"), Canonical("gadget", "g", "x")},
		"no canonical yet":         {Scaled("kilowidget", "kw", "x", 1000)},
		"canonical with functions": {{Name: "widget", Dimension: "x", Canonical: true, To: ident, From: ident}},
		"missing From":             {Canonical("widget", "w", "x"), {Name: "kw", Dimension: "x", To: ident}},
		"missing To":               {Canonical("widget", "w", "x"), {Name: "kw", Dimension: "x", From: ident}},
		"empty dimension":          {Canonical("widget", "w", "")},
		"not an identifier":        {Canonical("kilo-widget", "w", "x")},
		"empty name":               {Canonical("", "w", "x")},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Error(t, NewRegistry().Add(defs...))
		})
	}
}

func TestAddIsAllOrNothing(t *testing.T) {
	r := NewRegistry()
	err := r.Add(Canonical("widget", "w", "x"), Scaled("widget", "w2", "x", 2))
	require.Error(t, err)
	assert.Empty(t, r.Units())
	assert.Empty(t, r.Dimensions())

	// The failed batch left nothing behind, so the same canonical can now be added.
	require.NoError(t, r.Add(Canonical("widget", "w", "x")))
}

func TestAddAcrossCalls(t *testing.T) {
	r := NewRegistry()
	require.NoError(t, r.Add(Canonical("widget", "w", "x")))
	require.NoError(t, r.Add(Scaled("kilowidget", "kw", "x", 1000)))
	assert.Error(t, r.Add(Canonical("gadget", "g", "x")), "x already has a canonical unit")
	assert.Equal(t, []string{"x"}, r.Dimensions())
}

func TestFrozenAfterNamespace(t *testing.T) {
	r := Stock()
	r.Namespace()
	assert.Error(t, r.Add(Scaled("billing_month", "mo", "time", 730*3600)))
}

func TestFrozenAfterFunctions(t *testing.T) {
	r := Stock()
	r.Functions()
	assert.Error(t, r.Add(Scaled("billing_month", "mo", "time", 730*3600)))
}

func TestEmptyRegistryNamespace(t *testing.T) {
	assert.True(t, NewRegistry().Namespace().RawEquals(cty.EmptyObjectVal))
}

// The worked example: the cloud vendors' 730-hour month, added to the stock time
// dimension, converts against every stock time unit.
func TestHostUnitInStockDimension(t *testing.T) {
	r := Stock()
	require.NoError(t, r.Add(Scaled("billing_month", "mo", "time", 730*3600)))

	bm, _ := r.Lookup("billing_month")
	hour, _ := r.Lookup("hour")
	got, err := Convert(1, bm, hour)
	require.NoError(t, err)
	assert.InDelta(t, 730, got, 1e-9)

	// "mo" is now average_month's symbol too, so it no longer names either.
	_, err = r.Resolve("mo")
	assert.ErrorContains(t, err, "ambiguous")
	u, err := r.Resolve("billing_month")
	require.NoError(t, err)
	assert.Same(t, bm, u)
}

func TestHostDimension(t *testing.T) {
	r := Stock()
	require.NoError(t, r.Add(
		Canonical("widget", "wdg", "throughput"),
		Scaled("kilowidget", "kwdg", "throughput", 1000),
		Def{Name: "widget_grade", Symbol: "°W", Dimension: "throughput",
			To: func(n float64) float64 { return n * n }, From: math.Sqrt},
	))

	kw, _ := r.Lookup("kilowidget")
	grade, _ := r.Lookup("widget_grade")
	got, err := Convert(1, kw, grade)
	require.NoError(t, err)
	assert.InDelta(t, math.Sqrt(1000), got, 1e-9)

	meter, _ := r.Lookup("meter")
	_, err = Convert(1, kw, meter)
	assert.ErrorContains(t, err, "throughput")
}

func TestResolve(t *testing.T) {
	r := Stock()
	km, _ := r.Lookup("kilometer")
	for _, s := range []string{"kilometer", "km"} {
		u, err := r.Resolve(s)
		require.NoError(t, err, s)
		assert.Same(t, km, u, s)
	}

	gal, _ := r.Lookup("gallon")
	u, err := r.Resolve("us_gallon")
	require.NoError(t, err)
	assert.Same(t, gal, u)

	_, err = r.Resolve("kilometre")
	assert.ErrorContains(t, err, "unknown unit")
	_, err = r.Resolve("")
	assert.Error(t, err, "the ratio's empty symbol does not resolve")
	_, err = r.Resolve("KM")
	assert.Error(t, err, "resolution is case-sensitive")
}

// Units from two registries agree when they agree on the dimension's canonical unit.
func TestCompatibleAcrossRegistries(t *testing.T) {
	a, _ := Stock().Lookup("meter")
	b, _ := Stock().Lookup("mile")
	assert.True(t, Compatible(a, b))

	other := NewRegistry()
	require.NoError(t, other.Add(Canonical("foot", "ft", "length")))
	ft, _ := other.Lookup("foot")
	assert.False(t, Compatible(a, ft))
	_, err := Convert(1, a, ft)
	assert.ErrorContains(t, err, "different canonical units")
}
