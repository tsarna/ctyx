package unitcty

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zclconf/go-cty/cty"
)

// The extern file is scanned with regexes rather than parsed with functy on purpose:
// this package must not depend on functy, and the checks only need the names.
var (
	namespaceRE  = regexp.MustCompile(`(?m)^namespace (\w+)\s*$`)
	externDeclRE = regexp.MustCompile(`(?m)^func (\w+)\(`)
)

// wantExterns is every function whose cty signature cannot tell the truth, and how
// many forms it declares: one per arm of each unit-or-string union, and unit::all for
// its optional dimension.
var wantExterns = map[string]int{
	"unit::convert":    4,
	"unit::dimension":  2,
	"unit::compatible": 4,
	"unit::symbol":     2,
	"unit::name":       2,
	"unit::all":        1,
}

func TestExternsCoverEveryMisrepresentedFunction(t *testing.T) {
	src := string(Externs())
	require.True(t, strings.HasPrefix(src, "//functy:extern\n"),
		"externs.cty must begin with the //functy:extern directive")

	ns := namespaceRE.FindAllStringSubmatch(src, -1)
	require.Len(t, ns, 1, "externs.cty must declare exactly one namespace")
	require.Equal(t, "unit", ns[0][1])

	declared := make(map[string]int)
	for _, m := range externDeclRE.FindAllStringSubmatch(src, -1) {
		declared["unit::"+m[1]]++
	}

	funcs := Stock().Functions()
	for name, forms := range wantExterns {
		require.Contains(t, funcs, name, "wantExterns names %s(), which is not provided", name)
		assert.Equal(t, forms, declared[name], "%s() should have %d form(s) declared", name, forms)
	}
	for name := range declared {
		assert.Contains(t, wantExterns, name, "the externs declare %s(), which is not in wantExterns", name)
	}
}

func TestEverythingIsDescribed(t *testing.T) {
	for name, fn := range Stock().Functions() {
		assert.NotEmpty(t, fn.Description(), "%s() has no cty Description", name)
		for _, p := range fn.Params() {
			assert.NotEmpty(t, p.Description, "%s() parameter %q has no Description", name, p.Name)
		}
		if vp := fn.VarParam(); vp != nil {
			assert.NotEmpty(t, vp.Description, "%s() variadic parameter %q has no Description", name, vp.Name)
		}
	}
}

// A function with no extern must keep a signature that is the whole truth: no
// variadic, and no dynamic parameter.
func TestFunctionsWithoutExternsHaveHonestSignatures(t *testing.T) {
	for name, fn := range Stock().Functions() {
		if _, ok := wantExterns[name]; ok {
			continue
		}
		assert.Nil(t, fn.VarParam(), "%s() has a VarParam; declare it in the externs", name)
		for _, p := range fn.Params() {
			assert.NotEqual(t, cty.DynamicPseudoType, p.Type,
				"%s() parameter %q is dynamic; declare it in the externs", name, p.Name)
		}
	}
}

func TestNamesAreNamespaced(t *testing.T) {
	for name := range Stock().Functions() {
		if name == "unit" {
			continue // the type constructor, deliberately un-namespaced
		}
		assert.True(t, strings.HasPrefix(name, "unit::"), "%s() is not in the unit:: namespace", name)
	}
}
