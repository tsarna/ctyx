package httpstatuscty

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zclconf/go-cty/cty"
)

var netHTTPCodes = map[string]int{
	"Continue":                      http.StatusContinue,
	"SwitchingProtocols":            http.StatusSwitchingProtocols,
	"Processing":                    http.StatusProcessing,
	"EarlyHints":                    http.StatusEarlyHints,
	"OK":                            http.StatusOK,
	"Created":                       http.StatusCreated,
	"Accepted":                      http.StatusAccepted,
	"NonAuthoritativeInfo":          http.StatusNonAuthoritativeInfo,
	"NoContent":                     http.StatusNoContent,
	"ResetContent":                  http.StatusResetContent,
	"PartialContent":                http.StatusPartialContent,
	"MultiStatus":                   http.StatusMultiStatus,
	"AlreadyReported":               http.StatusAlreadyReported,
	"IMUsed":                        http.StatusIMUsed,
	"MultipleChoices":               http.StatusMultipleChoices,
	"MovedPermanently":              http.StatusMovedPermanently,
	"Found":                         http.StatusFound,
	"SeeOther":                      http.StatusSeeOther,
	"NotModified":                   http.StatusNotModified,
	"UseProxy":                      http.StatusUseProxy,
	"TemporaryRedirect":             http.StatusTemporaryRedirect,
	"PermanentRedirect":             http.StatusPermanentRedirect,
	"BadRequest":                    http.StatusBadRequest,
	"Unauthorized":                  http.StatusUnauthorized,
	"PaymentRequired":               http.StatusPaymentRequired,
	"Forbidden":                     http.StatusForbidden,
	"NotFound":                      http.StatusNotFound,
	"MethodNotAllowed":              http.StatusMethodNotAllowed,
	"NotAcceptable":                 http.StatusNotAcceptable,
	"ProxyAuthRequired":             http.StatusProxyAuthRequired,
	"RequestTimeout":                http.StatusRequestTimeout,
	"Conflict":                      http.StatusConflict,
	"Gone":                          http.StatusGone,
	"LengthRequired":                http.StatusLengthRequired,
	"PreconditionFailed":            http.StatusPreconditionFailed,
	"RequestEntityTooLarge":         http.StatusRequestEntityTooLarge,
	"RequestURITooLong":             http.StatusRequestURITooLong,
	"UnsupportedMediaType":          http.StatusUnsupportedMediaType,
	"RequestedRangeNotSatisfiable":  http.StatusRequestedRangeNotSatisfiable,
	"ExpectationFailed":             http.StatusExpectationFailed,
	"Teapot":                        http.StatusTeapot,
	"MisdirectedRequest":            http.StatusMisdirectedRequest,
	"UnprocessableEntity":           http.StatusUnprocessableEntity,
	"Locked":                        http.StatusLocked,
	"FailedDependency":              http.StatusFailedDependency,
	"TooEarly":                      http.StatusTooEarly,
	"UpgradeRequired":               http.StatusUpgradeRequired,
	"PreconditionRequired":          http.StatusPreconditionRequired,
	"TooManyRequests":               http.StatusTooManyRequests,
	"RequestHeaderFieldsTooLarge":   http.StatusRequestHeaderFieldsTooLarge,
	"UnavailableForLegalReasons":    http.StatusUnavailableForLegalReasons,
	"InternalServerError":           http.StatusInternalServerError,
	"NotImplemented":                http.StatusNotImplemented,
	"BadGateway":                    http.StatusBadGateway,
	"ServiceUnavailable":            http.StatusServiceUnavailable,
	"GatewayTimeout":                http.StatusGatewayTimeout,
	"HTTPVersionNotSupported":       http.StatusHTTPVersionNotSupported,
	"VariantAlsoNegotiates":         http.StatusVariantAlsoNegotiates,
	"InsufficientStorage":           http.StatusInsufficientStorage,
	"LoopDetected":                  http.StatusLoopDetected,
	"NotExtended":                   http.StatusNotExtended,
	"NetworkAuthenticationRequired": http.StatusNetworkAuthenticationRequired,
}

func TestCodesMatchNetHTTP(t *testing.T) {
	assert.Equal(t, netHTTPCodes, Codes())
}

func TestEveryNetHTTPStatusIsNamed(t *testing.T) {
	named := make(map[int]bool, len(statusCodes))
	for _, code := range statusCodes {
		named[code] = true
	}
	for code := 100; code < 600; code++ {
		if http.StatusText(code) != "" {
			assert.True(t, named[code], "status %d (%s) has no name", code, http.StatusText(code))
		}
	}
}

func TestObject(t *testing.T) {
	obj := Object()
	require.True(t, obj.Type().IsObjectType())
	assert.Len(t, obj.Type().AttributeTypes(), len(statusCodes)+1)
	assert.Equal(t, cty.NumberIntVal(200), obj.GetAttr("OK"))
	assert.Equal(t, cty.NumberIntVal(404), obj.GetAttr("NotFound"))
	assert.Equal(t, cty.NumberIntVal(418), obj.GetAttr("Teapot"))
	assert.True(t, obj.GetAttr("bycode").RawEquals(ByCode()))
}

func TestByCode(t *testing.T) {
	byCode := ByCode()
	require.True(t, byCode.Type().Equals(cty.Map(cty.String)))
	assert.Equal(t, len(statusCodes), byCode.LengthInt())
	for name, code := range statusCodes {
		assert.Equal(t, cty.StringVal(name), byCode.Index(cty.StringVal(strconv.Itoa(code))))
	}
}

func TestCodesIsACopy(t *testing.T) {
	Codes()["OK"] = 0
	assert.Equal(t, 200, Codes()["OK"])
}
