package unitcty

import (
	"math"
	"strings"
)

// Stock returns a fresh registry holding the built-in catalogue, to which a host may
// add its own units before calling Namespace or Functions.
//
// Factors are international definitions throughout (1 mile = 1609.344 m, 1 foot =
// 0.3048 m, 1 pound = 0.45359237 kg) and exact wherever the decimal value is.
func Stock() *Registry {
	r := NewRegistry()
	if err := r.Add(stockDefs()...); err != nil {
		// Unreachable: the catalogue is fixed, and its test adds it.
		panic(err)
	}
	return r
}

func canon(name, symbol, dim, summary string) Def {
	d := Canonical(name, symbol, dim)
	d.Summary = summary
	return d
}

func scaled(name, symbol, dim string, perCanonical float64, summary string) Def {
	d := Scaled(name, symbol, dim, perCanonical)
	d.Summary = summary
	return d
}

// fraction is a ratio unit whose factor is num/den, and is not exact as one float64.
// Multiplying and dividing by both terms keeps each direction as exact as its inputs:
// 3.6 km/h is 1 m/s, where multiplying by a rounded 1/3.6 would not quite be.
func fraction(name, symbol, dim string, num, den float64, summary string) Def {
	return Def{
		Name:      name,
		Symbol:    symbol,
		Dimension: dim,
		To:        func(n float64) float64 { return n * num / den },
		From:      func(n float64) float64 { return n * den / num },
		Summary:   summary,
	}
}

func withAliases(d Def, aliases ...string) Def {
	d.Aliases = aliases
	return d
}

func withDoc(d Def, doc string) Def {
	d.Doc = doc
	return d
}

const (
	mile          = 1609.344
	usGallon      = 0.003785411784
	imperialGal   = 0.00454609
	averageYear   = 365.25 * 86400
	averageMonth  = averageYear / 12
	timeEstimates = "For rates and estimates, never for calendar arithmetic: no actual month or year is this long, and a figure computed from it will not equal any real one. Calendar arithmetic is `time::add_months` and `time::add_years`."
)

func stockDefs() []Def {
	var defs []Def
	for _, group := range [][]Def{
		lengthDefs(), areaDefs(), volumeDefs(), massDefs(), temperatureDefs(), timeDefs(),
		speedDefs(), energyDefs(), powerDefs(), pressureDefs(), angleDefs(),
		dataDefs("data", "", "", ""), dataDefs("data_rate", "_per_second", "/s", " per second"),
		fuelEfficiencyDefs(), ratioDefs(),
	} {
		defs = append(defs, group...)
	}
	return defs
}

func lengthDefs() []Def {
	const d = "length"
	return []Def{
		canon("meter", "m", d, "Meter, the SI unit of length"),
		scaled("millimeter", "mm", d, 0.001, "Millimeter, 0.001 m"),
		scaled("centimeter", "cm", d, 0.01, "Centimeter, 0.01 m"),
		scaled("kilometer", "km", d, 1000, "Kilometer, 1000 m"),
		scaled("inch", "in", d, 0.0254, "International inch, 25.4 mm exactly"),
		scaled("foot", "ft", d, 0.3048, "International foot, 0.3048 m exactly"),
		scaled("yard", "yd", d, 0.9144, "International yard, 0.9144 m exactly"),
		scaled("fathom", "ftm", d, 1.8288, "Fathom, 6 ft (1.8288 m) exactly; used for depth"),
		scaled("mile", "mi", d, mile, "International mile, 1609.344 m exactly"),
		scaled("nautical_mile", "nmi", d, 1852, "International nautical mile, 1852 m exactly"),
	}
}

func areaDefs() []Def {
	const d = "area"
	return []Def{
		canon("square_meter", "m²", d, "Square meter, the SI unit of area"),
		scaled("square_millimeter", "mm²", d, 1e-6, "Square millimeter, 1e-6 m²"),
		scaled("square_centimeter", "cm²", d, 1e-4, "Square centimeter, 1e-4 m²"),
		scaled("square_kilometer", "km²", d, 1e6, "Square kilometer, 1e6 m²"),
		scaled("square_inch", "in²", d, 0.00064516, "Square inch, 6.4516 cm² exactly"),
		scaled("square_foot", "ft²", d, 0.09290304, "Square foot, 0.09290304 m² exactly"),
		scaled("square_yard", "yd²", d, 0.83612736, "Square yard, 0.83612736 m² exactly"),
		scaled("square_mile", "mi²", d, 2589988.110336, "Square international mile, 640 acres"),
		scaled("acre", "ac", d, 4046.8564224, "International acre, 4046.8564224 m² exactly"),
		scaled("hectare", "ha", d, 10000, "Hectare, 10 000 m²"),
	}
}

func volumeDefs() []Def {
	const d = "volume"
	return []Def{
		canon("cubic_meter", "m³", d, "Cubic meter, the SI unit of volume"),
		scaled("milliliter", "mL", d, 1e-6, "Milliliter, 1 cm³"),
		scaled("liter", "L", d, 0.001, "Liter, 0.001 m³"),
		scaled("cubic_millimeter", "mm³", d, 1e-9, "Cubic millimeter, 1e-9 m³"),
		scaled("cubic_centimeter", "cm³", d, 1e-6, "Cubic centimeter, 1 mL"),
		scaled("cubic_inch", "in³", d, 1.6387064e-5, "Cubic inch, 16.387064 cm³ exactly"),
		scaled("cubic_foot", "ft³", d, 0.028316846592, "Cubic foot, 0.028316846592 m³ exactly"),
		scaled("cubic_yard", "yd³", d, 0.764554857984, "Cubic yard, 0.764554857984 m³ exactly"),
		scaled("teaspoon", "tsp", d, 4.92892159375e-6, "US teaspoon, 1/6 US fl oz"),
		scaled("tablespoon", "tbsp", d, 1.478676478125e-5, "US tablespoon, 1/2 US fl oz"),
		withAliases(scaled("fluid_ounce", "fl oz", d, 2.95735295625e-5, "US fluid ounce, 1/128 US gallon"), "us_fluid_ounce"),
		withDoc(withAliases(scaled("cup", "cup", d, 2.365882365e-4, "US customary cup, 8 US fl oz"), "us_cup"),
			"The US *customary* cup, 8 US fluid ounces (236.5882365 mL), not the 240 mL US legal cup — so that `cup`, `fluid_ounce` and `gallon` stay exactly coherent."),
		withAliases(scaled("pint", "pt", d, 4.73176473e-4, "US liquid pint, 16 US fl oz"), "us_pint"),
		withAliases(scaled("quart", "qt", d, 9.46352946e-4, "US liquid quart, 2 US pints"), "us_quart"),
		withDoc(withAliases(scaled("gallon", "gal", d, usGallon, "US gallon, 231 in³ (3.785411784 L) exactly"), "us_gallon"),
			"The US gallon. The imperial gallon, about 20% larger, is `imperial_gallon`; `us_gallon` is an alias for this one, for a config that wants to say so."),
		scaled("imperial_fluid_ounce", "imp fl oz", d, 2.84130625e-5, "Imperial fluid ounce, 1/160 imperial gallon"),
		scaled("imperial_pint", "imp pt", d, 5.6826125e-4, "Imperial pint, 20 imperial fl oz"),
		scaled("imperial_gallon", "imp gal", d, imperialGal, "Imperial gallon, 4.54609 L exactly"),
	}
}

func massDefs() []Def {
	const d = "mass"
	return []Def{
		canon("kilogram", "kg", d, "Kilogram, the SI unit of mass"),
		scaled("milligram", "mg", d, 1e-6, "Milligram, 1e-6 kg"),
		scaled("gram", "g", d, 0.001, "Gram, 0.001 kg"),
		scaled("ounce", "oz", d, 0.028349523125, "Avoirdupois ounce, 1/16 lb"),
		scaled("pound", "lb", d, 0.45359237, "International avoirdupois pound, 0.45359237 kg exactly"),
		scaled("stone", "st", d, 6.35029318, "Stone, 14 lb"),
		scaled("metric_ton", "t", d, 1000, "Metric ton (tonne), 1000 kg"),
		scaled("short_ton", "tn", d, 907.18474, "Short (US) ton, 2000 lb"),
		scaled("long_ton", "LT", d, 1016.0469088, "Long (imperial) ton, 2240 lb"),
	}
}

func temperatureDefs() []Def {
	const d = "temperature"
	return []Def{
		canon("kelvin", "K", d, "Kelvin, the SI unit of thermodynamic temperature"),
		{
			Name: "celsius", Symbol: "°C", Dimension: d,
			To:      func(n float64) float64 { return n + 273.15 },
			From:    func(n float64) float64 { return n - 273.15 },
			Summary: "Degree Celsius; 0 °C is 273.15 K",
		},
		{
			Name: "fahrenheit", Symbol: "°F", Dimension: d,
			To:      func(n float64) float64 { return (n-32)*5/9 + 273.15 },
			From:    func(n float64) float64 { return (n-273.15)*9/5 + 32 },
			Summary: "Degree Fahrenheit; 32 °F is 0 °C",
		},
		fraction("rankine", "°R", d, 5, 9, "Degree Rankine, an absolute scale in Fahrenheit-sized degrees"),
	}
}

func timeDefs() []Def {
	const d = "time"
	return []Def{
		canon("second", "s", d, "Second, the SI unit of time"),
		scaled("nanosecond", "ns", d, 1e-9, "Nanosecond, 1e-9 s"),
		scaled("microsecond", "µs", d, 1e-6, "Microsecond, 1e-6 s"),
		scaled("millisecond", "ms", d, 0.001, "Millisecond, 0.001 s"),
		scaled("minute", "min", d, 60, "Minute, 60 s"),
		scaled("hour", "h", d, 3600, "Hour, 3600 s"),
		scaled("day", "d", d, 86400, "Day, 86 400 s"),
		scaled("week", "wk", d, 604800, "Week, 7 days"),
		withDoc(scaled("average_month", "mo", d, averageMonth, "Average Julian month, 30.4375 days (1/12 of 365.25 days)"),
			"An average month: a twelfth of the Julian year, 30.4375 days (2 629 800 s) exactly, so that 12 `average_month` is exactly one `average_year`.\n\n"+
				"To turn an hourly rate into a monthly one, convert the *span* and multiply by the rate:\n\n"+
				"```hcl\n0.042 * unit::convert(1, units.average_month, units.hour)   # → 30.68\n```\n\n"+
				"`unit::convert(1, from, to)` is how many `to` there are in one `from`, which is the multiplier a rate wants. Converting the rate itself needs the arguments backwards, because a rate's time unit is in its denominator.\n\n"+
				"Cloud vendors bill a month as 730 hours (365 ÷ 12 days), 30 minutes shorter than this. To reproduce a vendor's estimate, use `billing_month`.\n\n"+
				timeEstimates),
		withDoc(scaled("average_year", "yr", d, averageYear, "Julian year, 365.25 days"),
			"The Julian year, 365.25 days (31 557 600 s) exactly: the annum of ISO 80000-3 and the IAU.\n\n"+timeEstimates),
		withDoc(scaled("billing_month", "bmo", d, 730*3600, "Billing month, 730 hours (365 ÷ 12 days)"),
			"The month cloud vendors bill by: 730 hours, a twelfth of a 365-day year, 30 minutes shorter than `average_month`. Use it to reproduce a vendor's monthly estimate from an hourly price:\n\n"+
				"```hcl\n0.042 * unit::convert(1, units.billing_month, units.hour)   # → 30.66\n```\n\n"+
				timeEstimates),
	}
}

func speedDefs() []Def {
	const d = "speed"
	return []Def{
		canon("meter_per_second", "m/s", d, "Meter per second, the SI unit of speed"),
		fraction("kilometer_per_hour", "km/h", d, 1000, 3600, "Kilometer per hour"),
		scaled("mile_per_hour", "mph", d, 0.44704, "Mile per hour, 0.44704 m/s exactly"),
		scaled("foot_per_second", "ft/s", d, 0.3048, "Foot per second, 0.3048 m/s exactly"),
		fraction("knot", "kn", d, 1852, 3600, "Knot, one nautical mile per hour"),
	}
}

func energyDefs() []Def {
	const d = "energy"
	return []Def{
		canon("joule", "J", d, "Joule, the SI unit of energy"),
		scaled("kilojoule", "kJ", d, 1000, "Kilojoule, 1000 J"),
		withDoc(scaled("calorie", "cal", d, 4.184, "Thermochemical calorie, 4.184 J exactly"),
			"The thermochemical calorie, 4.184 J exactly. The food Calorie is `kilocalorie`."),
		scaled("kilocalorie", "kcal", d, 4184, "Kilocalorie, the food Calorie, 4184 J"),
		scaled("watt_hour", "Wh", d, 3600, "Watt-hour, 3600 J"),
		scaled("kilowatt_hour", "kWh", d, 3.6e6, "Kilowatt-hour, 3.6 MJ"),
		scaled("megawatt_hour", "MWh", d, 3.6e9, "Megawatt-hour, 3.6 GJ"),
		scaled("btu", "BTU", d, 1055.05585262, "International Table British thermal unit, 1055.05585262 J"),
	}
}

func powerDefs() []Def {
	const d = "power"
	return []Def{
		canon("watt", "W", d, "Watt, the SI unit of power"),
		scaled("milliwatt", "mW", d, 0.001, "Milliwatt, 0.001 W"),
		scaled("kilowatt", "kW", d, 1000, "Kilowatt, 1000 W"),
		scaled("megawatt", "MW", d, 1e6, "Megawatt, 1e6 W"),
		withDoc(scaled("horsepower", "hp", d, 745.6998715822702, "Mechanical horsepower, 550 ft·lbf/s"),
			"Mechanical (imperial) horsepower, 550 foot-pounds-force per second, about 745.7 W. The metric horsepower (PS) is `metric_horsepower`."),
		scaled("metric_horsepower", "PS", d, 735.49875, "Metric horsepower (PS), 735.49875 W exactly"),
	}
}

func pressureDefs() []Def {
	const d = "pressure"
	return []Def{
		canon("pascal", "Pa", d, "Pascal, the SI unit of pressure"),
		scaled("hectopascal", "hPa", d, 100, "Hectopascal, 100 Pa; the same as a millibar"),
		scaled("kilopascal", "kPa", d, 1000, "Kilopascal, 1000 Pa"),
		scaled("bar", "bar", d, 1e5, "Bar, 100 000 Pa"),
		scaled("millibar", "mbar", d, 100, "Millibar, 100 Pa; the same as a hectopascal"),
		scaled("psi", "psi", d, 6894.757293168361, "Pound-force per square inch"),
		scaled("atmosphere", "atm", d, 101325, "Standard atmosphere, 101 325 Pa exactly"),
		withDoc(scaled("inch_of_mercury", "inHg", d, 3386.389, "Inch of mercury, 3386.389 Pa (conventional)"),
			"The conventional inch of mercury, 3386.389 Pa, as used for barometric pressure in aviation and US weather reports."),
	}
}

func angleDefs() []Def {
	const d = "angle"
	return []Def{
		canon("radian", "rad", d, "Radian, the SI unit of plane angle"),
		fraction("degree", "°", d, math.Pi, 180, "Degree, π/180 rad"),
		fraction("gradian", "grad", d, math.Pi, 200, "Gradian, π/200 rad"),
		fraction("arcminute", "′", d, math.Pi, 10800, "Minute of arc, 1/60 degree"),
		fraction("arcsecond", "″", d, math.Pi, 648000, "Second of arc, 1/3600 degree"),
	}
}

// dataUnits is the one table behind both the data and the data_rate dimensions.
var dataUnits = []struct {
	name, symbol string
	bits         float64
	summary      string
}{
	{"bit", "b", 1, "Bit"},
	{"byte", "B", 8, "Byte, 8 bits"},
	{"kilobit", "kbit", 1e3, "Kilobit, 1000 bits"},
	{"megabit", "Mbit", 1e6, "Megabit, 1e6 bits"},
	{"gigabit", "Gbit", 1e9, "Gigabit, 1e9 bits"},
	{"terabit", "Tbit", 1e12, "Terabit, 1e12 bits"},
	{"kilobyte", "kB", 8e3, "Kilobyte, 1000 bytes"},
	{"megabyte", "MB", 8e6, "Megabyte, 1e6 bytes"},
	{"gigabyte", "GB", 8e9, "Gigabyte, 1e9 bytes"},
	{"terabyte", "TB", 8e12, "Terabyte, 1e12 bytes"},
	{"petabyte", "PB", 8e15, "Petabyte, 1e15 bytes"},
	{"kibibit", "Kibit", 1 << 10, "Kibibit, 1024 bits"},
	{"mebibit", "Mibit", 1 << 20, "Mebibit, 1024² bits"},
	{"gibibit", "Gibit", 1 << 30, "Gibibit, 1024³ bits"},
	{"tebibit", "Tibit", 1 << 40, "Tebibit, 1024⁴ bits"},
	{"kibibyte", "KiB", 8 << 10, "Kibibyte, 1024 bytes"},
	{"mebibyte", "MiB", 8 << 20, "Mebibyte, 1024² bytes"},
	{"gibibyte", "GiB", 8 << 30, "Gibibyte, 1024³ bytes"},
	{"tebibyte", "TiB", 8 << 40, "Tebibyte, 1024⁴ bytes"},
}

func dataDefs(dim, nameSuffix, symbolSuffix, summarySuffix string) []Def {
	defs := make([]Def, 0, len(dataUnits))
	for i, u := range dataUnits {
		name, symbol, summary := u.name+nameSuffix, u.symbol+symbolSuffix, u.summary
		if summarySuffix != "" {
			// "Kilobyte, 1000 bytes" -> "Kilobyte per second, 1000 bytes per second"
			summary += summarySuffix
			if head, tail, ok := strings.Cut(u.summary, ", "); ok {
				summary = head + summarySuffix + ", " + tail + summarySuffix
			}
		}
		if i == 0 {
			defs = append(defs, canon(name, symbol, dim, summary))
			continue
		}
		defs = append(defs, scaled(name, symbol, dim, u.bits, summary))
	}
	return defs
}

func fuelEfficiencyDefs() []Def {
	const d = "fuel_efficiency"
	// x L/100km is x·0.001 m³ per 1e5 m, which is 1e8/x m/m³ — and the inverse is the
	// same function. A reciprocal unit is why a Def takes two functions, not a factor.
	reciprocal := func(n float64) float64 { return 1e8 / n }
	return []Def{
		canon("meter_per_cubic_meter", "m/m³", d, "Meter per cubic meter, distance per volume"),
		scaled("kilometer_per_liter", "km/L", d, 1e6, "Kilometer per liter"),
		fraction("mile_per_gallon", "mpg", d, mile, usGallon, "Mile per US gallon"),
		fraction("mile_per_imperial_gallon", "mpg (imp)", d, mile, imperialGal, "Mile per imperial gallon"),
		withDoc(Def{
			Name: "liter_per_100_kilometer", Symbol: "L/100km", Dimension: d,
			To: reciprocal, From: reciprocal,
			Summary: "Liter per 100 kilometers, fuel consumption",
		}, "Fuel *consumption* — volume per distance — and so the reciprocal of every other unit of this dimension: a larger number is a thirstier vehicle. Converting 0 is an error, as it is no distance per volume at all."),
	}
}

func ratioDefs() []Def {
	const d = "ratio"
	return []Def{
		canon("ratio", "", d, "A plain ratio, dimensionless"),
		scaled("percent", "%", d, 0.01, "Percent, 1/100"),
		scaled("permille", "‰", d, 0.001, "Per mille, 1/1000"),
		scaled("basis_point", "bp", d, 1e-4, "Basis point, 1/100 of a percent"),
		scaled("parts_per_million", "ppm", d, 1e-6, "Parts per million, 1e-6"),
		scaled("parts_per_billion", "ppb", d, 1e-9, "Parts per billion, 1e-9"),
	}
}
