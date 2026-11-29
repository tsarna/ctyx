// Package httpstatuscty exposes the HTTP status codes as a cty value, for
// HCL / cty evaluation contexts that offer them to expressions as named
// constants such as `http_status.NotFound`.
package httpstatuscty

import (
	"maps"
	"strconv"

	"github.com/zclconf/go-cty/cty"
)

// Object returns a cty object with one number attribute per status code, named
// as in Go's net/http package without the Status prefix (`OK` is 200,
// `NotFound` is 404), plus a `bycode` attribute holding ByCode.
func Object() cty.Value {
	attrs := make(map[string]cty.Value, len(statusCodes)+1)
	for name, code := range statusCodes {
		attrs[name] = cty.NumberIntVal(int64(code))
	}
	attrs["bycode"] = ByCode()
	return cty.ObjectVal(attrs)
}

// ByCode returns a cty map of strings from each status code, as a decimal
// string, to its name: "404" maps to "NotFound". HCL converts an integer index
// to a string, so `bycode[404]` reads the same element as `bycode["404"]`.
func ByCode() cty.Value {
	names := make(map[string]cty.Value, len(statusCodes))
	for name, code := range statusCodes {
		names[strconv.Itoa(code)] = cty.StringVal(name)
	}
	return cty.MapVal(names)
}

// Codes returns a copy of the status codes by name, as Object names them.
func Codes() map[string]int {
	return maps.Clone(statusCodes)
}

// statusCodes is written out rather than taken from net/http's constants so
// that importing this package does not link net/http into the importer.
// TestCodesMatchNetHTTP keeps the two in step.
var statusCodes = map[string]int{
	"Continue":           100,
	"SwitchingProtocols": 101,
	"Processing":         102,
	"EarlyHints":         103,

	"OK":                   200,
	"Created":              201,
	"Accepted":             202,
	"NonAuthoritativeInfo": 203,
	"NoContent":            204,
	"ResetContent":         205,
	"PartialContent":       206,
	"MultiStatus":          207,
	"AlreadyReported":      208,
	"IMUsed":               226,

	"MultipleChoices":   300,
	"MovedPermanently":  301,
	"Found":             302,
	"SeeOther":          303,
	"NotModified":       304,
	"UseProxy":          305,
	"TemporaryRedirect": 307,
	"PermanentRedirect": 308,

	"BadRequest":                   400,
	"Unauthorized":                 401,
	"PaymentRequired":              402,
	"Forbidden":                    403,
	"NotFound":                     404,
	"MethodNotAllowed":             405,
	"NotAcceptable":                406,
	"ProxyAuthRequired":            407,
	"RequestTimeout":               408,
	"Conflict":                     409,
	"Gone":                         410,
	"LengthRequired":               411,
	"PreconditionFailed":           412,
	"RequestEntityTooLarge":        413,
	"RequestURITooLong":            414,
	"UnsupportedMediaType":         415,
	"RequestedRangeNotSatisfiable": 416,
	"ExpectationFailed":            417,
	"Teapot":                       418,
	"MisdirectedRequest":           421,
	"UnprocessableEntity":          422,
	"Locked":                       423,
	"FailedDependency":             424,
	"TooEarly":                     425,
	"UpgradeRequired":              426,
	"PreconditionRequired":         428,
	"TooManyRequests":              429,
	"RequestHeaderFieldsTooLarge":  431,
	"UnavailableForLegalReasons":   451,

	"InternalServerError":           500,
	"NotImplemented":                501,
	"BadGateway":                    502,
	"ServiceUnavailable":            503,
	"GatewayTimeout":                504,
	"HTTPVersionNotSupported":       505,
	"VariantAlsoNegotiates":         506,
	"InsufficientStorage":           507,
	"LoopDetected":                  508,
	"NotExtended":                   510,
	"NetworkAuthenticationRequired": 511,
}
