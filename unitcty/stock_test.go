package unitcty

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStockIsValid(t *testing.T) {
	r := NewRegistry()
	require.NoError(t, r.Add(stockDefs()...))
}

func TestStockIsFresh(t *testing.T) {
	a := Stock()
	a.Namespace()
	assert.NoError(t, Stock().Add(Scaled("fortnight", "fn", "time", 14*86400)),
		"freezing one Stock() must not freeze the next")
}

func TestStockCanonicalUnits(t *testing.T) {
	want := map[string]string{
		"length": "meter", "area": "square_meter", "volume": "cubic_meter",
		"mass": "kilogram", "temperature": "kelvin", "time": "second",
		"speed": "meter_per_second", "energy": "joule", "power": "watt",
		"pressure": "pascal", "angle": "radian", "data": "bit",
		"data_rate": "bit_per_second", "fuel_efficiency": "meter_per_cubic_meter",
		"ratio": "ratio",
	}
	r := Stock()
	assert.ElementsMatch(t, keys(want), r.Dimensions())
	for dim, name := range want {
		u, ok := r.Lookup(name)
		require.True(t, ok, name)
		assert.True(t, u.IsCanonical(), "%s should be canonical", name)
		assert.Equal(t, dim, u.Dimension())
	}
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestStockUnitsAreDescribedAndSymbolsUnique(t *testing.T) {
	r := Stock()
	symbols := make(map[string]string)
	for _, u := range r.Units() {
		assert.NotEmpty(t, u.Summary(), "%s has no summary", u.Name())
		if u.Symbol() == "" {
			assert.Equal(t, "ratio", u.Name(), "only ratio has no symbol")
			continue
		}
		if prev, dup := symbols[u.Symbol()]; dup {
			t.Errorf("symbol %q is shared by %s and %s, so unit(%q) cannot resolve it", u.Symbol(), prev, u.Name(), u.Symbol())
		}
		symbols[u.Symbol()] = u.Name()
	}
}

// To and From must be inverses, or a round trip through the canonical unit drifts.
func TestStockRoundTrips(t *testing.T) {
	for _, u := range Stock().Units() {
		for _, n := range []float64{1, 1.5, 37, 1234.5} {
			back := u.fromCanonical(u.toCanonical(n))
			assert.InEpsilon(t, n, back, 1e-12, "%s round trip of %v", u.Name(), n)
		}
	}
}

func TestStockFactors(t *testing.T) {
	r := Stock()
	for name, perCanonical := range map[string]float64{
		"kilometer": 1000, "inch": 0.0254, "foot": 0.3048, "yard": 0.9144, "fathom": 1.8288,
		"mile": 1609.344, "nautical_mile": 1852,
		"square_mile": 2589988.110336, "acre": 4046.8564224, "hectare": 1e4,
		"liter": 0.001, "gallon": 0.003785411784, "us_gallon": 0.003785411784,
		"imperial_gallon": 0.00454609, "cup": 2.365882365e-4, "fluid_ounce": 2.95735295625e-5,
		"pound": 0.45359237, "ounce": 0.028349523125, "stone": 6.35029318,
		"short_ton": 907.18474, "long_ton": 1016.0469088, "metric_ton": 1000,
		"rankine": 5.0 / 9,
		"day":     86400, "week": 604800, "average_month": 2629800, "average_year": 31557600,
		"billing_month":      2628000,
		"kilometer_per_hour": 1 / 3.6, "mile_per_hour": 0.44704, "knot": 1852.0 / 3600,
		"calorie": 4.184, "kilocalorie": 4184, "kilowatt_hour": 3.6e6, "btu": 1055.05585262,
		"horsepower": 745.6998715822702, "metric_horsepower": 735.49875,
		"psi": 6894.757293168361, "atmosphere": 101325, "inch_of_mercury": 3386.389, "millibar": 100,
		"degree": math.Pi / 180, "arcsecond": math.Pi / 648000,
		"byte": 8, "kilobyte": 8e3, "petabyte": 8e15, "kibibyte": 8 * 1024, "tebibyte": 8 * (1 << 40),
		"megabit_per_second": 1e6, "mebibyte_per_second": 8 * (1 << 20),
		"kilometer_per_liter": 1e6, "mile_per_gallon": 1609.344 / 0.003785411784,
		"percent": 0.01, "basis_point": 1e-4, "parts_per_billion": 1e-9,
	} {
		u, ok := r.Lookup(name)
		require.True(t, ok, name)
		assert.InEpsilon(t, perCanonical, u.toCanonical(1), 1e-15, name)
	}
}

func TestStockSymbols(t *testing.T) {
	r := Stock()
	for name, symbol := range map[string]string{
		"kilometer": "km", "nautical_mile": "nmi", "meter_per_second": "m/s", "degree": "°",
		"celsius": "°C", "kibibyte": "KiB", "mebibyte_per_second": "MiB/s",
		"megabit_per_second": "Mbit/s", "liter_per_100_kilometer": "L/100km", "ratio": "",
	} {
		u, ok := r.Lookup(name)
		require.True(t, ok, name)
		assert.Equal(t, symbol, u.Symbol(), name)
	}
}

func TestNoBareAmbiguousNames(t *testing.T) {
	r := Stock()
	for _, name := range []string{"ton", "month", "year", "mean_month"} {
		_, ok := r.Lookup(name)
		assert.False(t, ok, "units.%s must not exist", name)
	}
}

func TestAliases(t *testing.T) {
	r := Stock()
	for primary, alias := range map[string]string{
		"gallon": "us_gallon", "pint": "us_pint", "quart": "us_quart",
		"cup": "us_cup", "fluid_ounce": "us_fluid_ounce",
	} {
		p, _ := r.Lookup(primary)
		a, ok := r.Lookup(alias)
		require.True(t, ok, alias)
		assert.Same(t, p, a, alias)
		assert.Equal(t, primary, a.Name())
	}
}

func TestConvert(t *testing.T) {
	r := Stock()
	u := func(name string) *Unit {
		t.Helper()
		x, ok := r.Lookup(name)
		require.True(t, ok, name)
		return x
	}
	for _, c := range []struct {
		n        float64
		from, to string
		want     float64
		delta    float64
	}{
		{1000, "meter", "kilometer", 1, 1e-12},
		{60, "mile_per_hour", "meter_per_second", 26.8224, 1e-12},
		{1, "square_mile", "acre", 640, 1e-9},
		{100, "celsius", "fahrenheit", 212, 1e-9},
		{-40, "fahrenheit", "celsius", -40, 1e-9},
		{0, "celsius", "kelvin", 273.15, 1e-12},
		{491.67, "rankine", "fahrenheit", 32, 1e-9},
		{30, "mile_per_gallon", "liter_per_100_kilometer", 7.84, 0.005},
		{7.84, "liter_per_100_kilometer", "mile_per_gallon", 30, 0.02},
		{1, "average_month", "hour", 730.5, 1e-9},
		{12, "average_month", "average_year", 1, 1e-15},
		{1, "billing_month", "hour", 730, 1e-9},
		{3.6, "kilometer_per_hour", "meter_per_second", 1, 0},
		{1, "knot", "kilometer_per_hour", 1.852, 1e-12},
		{180, "degree", "radian", math.Pi, 1e-15},
		{100, "megabit_per_second", "megabyte_per_second", 12.5, 1e-12},
		{1, "gallon", "cup", 16, 1e-12},
		{1, "imperial_gallon", "imperial_pint", 8, 1e-12},
		{1, "hectopascal", "millibar", 1, 0},
		{50, "percent", "ratio", 0.5, 0},
	} {
		got, err := Convert(c.n, u(c.from), u(c.to))
		require.NoError(t, err, "%v %s -> %s", c.n, c.from, c.to)
		assert.InDelta(t, c.want, got, c.delta, "%v %s -> %s", c.n, c.from, c.to)
	}

	_, err := Convert(1, u("meter"), u("celsius"))
	assert.ErrorContains(t, err, "cannot convert meter (length) to celsius (temperature)")

	_, err = Convert(0, u("liter_per_100_kilometer"), u("mile_per_gallon"))
	assert.ErrorContains(t, err, "finite")
}
