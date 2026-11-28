package envcty

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zclconf/go-cty/cty"
)

func TestMapFromKeepsRealNames(t *testing.T) {
	env := MapFrom([]string{
		"A_B=real",
		"A.B=impostor",
		"_=/usr/bin/env",
		"\xff=invalid-bytes",
		"café=crème",
		"EMPTY=",
		"WITH_EQUALS=a=b",
		"=C:=C:\\dir",
		"=empty-name",
		"NOSEP",
		"",
	})

	require.True(t, env.Type().Equals(cty.Map(cty.String)))
	assert.Equal(t, map[string]cty.Value{
		"A_B":         cty.StringVal("real"),
		"A.B":         cty.StringVal("impostor"),
		"_":           cty.StringVal("/usr/bin/env"),
		"\xff":        cty.StringVal("invalid-bytes"),
		"café":        cty.StringVal("crème"),
		"EMPTY":       cty.StringVal(""),
		"WITH_EQUALS": cty.StringVal("a=b"),
		"=C:":         cty.StringVal("C:\\dir"),
		"":            cty.StringVal("empty-name"),
	}, env.AsValueMap())
}

func TestMapFromFirstDuplicateWins(t *testing.T) {
	env := MapFrom([]string{"X=first", "X=second"})
	assert.Equal(t, cty.StringVal("first"), env.Index(cty.StringVal("X")))
}

func TestMapFromFirstOfEquivalentUnicodeNamesWins(t *testing.T) {
	for range 20 {
		env := MapFrom([]string{"caf\u00e9=composed", "cafe\u0301=decomposed"})
		assert.Equal(t, map[string]cty.Value{"caf\u00e9": cty.StringVal("composed")}, env.AsValueMap())
	}
}

func TestMapFromEmpty(t *testing.T) {
	assert.True(t, MapFrom(nil).RawEquals(cty.MapValEmpty(cty.String)))
	assert.True(t, MapFrom([]string{"NOSEP"}).RawEquals(cty.MapValEmpty(cty.String)))
}

func TestMapFromUnsetIsAbsent(t *testing.T) {
	env := MapFrom([]string{"HOME=/home/me"})
	assert.True(t, env.HasIndex(cty.StringVal("UNSET")).False())
}

func TestMapReadsProcessEnvironment(t *testing.T) {
	t.Setenv("ENVCTY_TEST", "set")
	assert.Equal(t, MapFrom(os.Environ()), Map())
	assert.Equal(t, cty.StringVal("set"), Map().Index(cty.StringVal("ENVCTY_TEST")))
}
