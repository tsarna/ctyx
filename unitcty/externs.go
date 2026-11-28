package unitcty

import _ "embed"

//go:embed externs.cty
var externsCty []byte

// ExternsFilename is the name reported for the embedded declarations in
// diagnostics.
const ExternsFilename = "ctyx/unitcty/externs.cty"

// Externs returns the functy `//functy:extern` declarations for the `unit::`
// functions: their real signatures, which their cty metadata cannot express.
//
// Every function that takes a unit takes a string in its place, and cty has no union
// type, so its metadata can only call that parameter "dynamic". unit::all's dimension
// is optional, which cty can only say with a variadic, erasing its name and arity. The
// bare unit() constructor is not declared: its cty signature, string to unit, is the
// whole truth.
//
// The declarations name the `unit` type, which a functy host registers for
// UnitCapsuleType alongside them:
//
//	parser.RegisterExterns(unitcty.Externs(), unitcty.ExternsFilename)
//
// The bytes are opaque to this package: it does not import functy, and nothing here
// parses them.
func Externs() []byte { return externsCty }
