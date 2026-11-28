package unitcty

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/zclconf/go-cty/cty"
)

// Registry is a set of units, keyed by attribute name. It is a value rather than
// package state so that a host can hold more than one — a set per config, say.
//
// A registry is built with Add and then frozen by Namespace or Functions, after which
// it is read-only and safe for concurrent use without locking. Add is not safe for
// concurrent use.
type Registry struct {
	units     []*Unit          // each unit once, in registration order
	names     []string         // every attribute name, aliases included, in registration order
	byName    map[string]*Unit // names and aliases
	bySymbol  map[string][]*Unit
	canonical map[string]*Unit // dimension -> its canonical unit
	dims      []string         // dimensions in order of first registration
	frozen    bool
}

// NewRegistry returns an empty registry, for a host that wants only its own units.
func NewRegistry() *Registry {
	return &Registry{
		byName:    make(map[string]*Unit),
		bySymbol:  make(map[string][]*Unit),
		canonical: make(map[string]*Unit),
	}
}

var nameRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Add registers units. It fails, adding none of defs, when the registry is frozen;
// when a name or alias is not an identifier or is already registered; when a
// dimension is empty; on a second canonical unit for a dimension; on a non-canonical
// unit in a dimension with no canonical unit yet; or when To and From are not both
// nil for a canonical unit and both set for any other.
//
// defs are checked in order, so one call may declare a dimension's canonical unit and
// then the dimension's other units.
func (r *Registry) Add(defs ...Def) error {
	if r.frozen {
		return fmt.Errorf("unitcty: registry is frozen; units must be added before Namespace or Functions is called")
	}

	newNames := make(map[string]bool)
	newCanonical := make(map[string]*Unit)
	units := make([]*Unit, 0, len(defs))

	for _, d := range defs {
		if d.Dimension == "" {
			return fmt.Errorf("unitcty: unit %q has no dimension", d.Name)
		}
		for _, n := range append([]string{d.Name}, d.Aliases...) {
			if !nameRE.MatchString(n) {
				return fmt.Errorf("unitcty: unit name %q is not an identifier", n)
			}
			if r.byName[n] != nil || newNames[n] {
				return fmt.Errorf("unitcty: unit %q is already registered", n)
			}
			newNames[n] = true
		}

		u := &Unit{
			name:      d.Name,
			symbol:    d.Symbol,
			dimension: d.Dimension,
			aliases:   append([]string(nil), d.Aliases...),
			summary:   d.Summary,
			doc:       d.Doc,
		}
		existing := r.canonical[d.Dimension]
		if existing == nil {
			existing = newCanonical[d.Dimension]
		}

		if d.Canonical {
			if d.To != nil || d.From != nil {
				return fmt.Errorf("unitcty: canonical unit %q must not have To or From functions", d.Name)
			}
			if existing != nil {
				return fmt.Errorf("unitcty: dimension %q already has canonical unit %q; cannot add %q as another",
					d.Dimension, existing.name, d.Name)
			}
			u.canonical = u
			newCanonical[d.Dimension] = u
		} else {
			if d.To == nil || d.From == nil {
				return fmt.Errorf("unitcty: unit %q needs both To and From functions", d.Name)
			}
			if existing == nil {
				return fmt.Errorf("unitcty: dimension %q has no canonical unit; register one before %q",
					d.Dimension, d.Name)
			}
			u.canonical = existing
			u.to, u.from = d.To, d.From
		}
		units = append(units, u)
	}

	for _, u := range units {
		if r.canonical[u.dimension] == nil {
			r.dims = append(r.dims, u.dimension)
		}
		if u.IsCanonical() {
			r.canonical[u.dimension] = u
		}
		r.units = append(r.units, u)
		for _, n := range append([]string{u.name}, u.aliases...) {
			r.byName[n] = u
			r.names = append(r.names, n)
		}
		if u.symbol != "" {
			r.bySymbol[u.symbol] = append(r.bySymbol[u.symbol], u)
		}
	}
	return nil
}

// Lookup returns the unit registered under an attribute name or alias.
func (r *Registry) Lookup(name string) (*Unit, bool) {
	u, ok := r.byName[name]
	return u, ok
}

// Resolve turns a string into a unit: an attribute name or alias first, and failing
// that a symbol, provided exactly one unit has it. Names win because they are unique
// by construction and symbols are not ("mo" can be both a stock and a host unit).
func (r *Registry) Resolve(s string) (*Unit, error) {
	if u, ok := r.byName[s]; ok {
		return u, nil
	}
	switch us := r.bySymbol[s]; len(us) {
	case 0:
		return nil, fmt.Errorf("unknown unit %q", s)
	case 1:
		return us[0], nil
	default:
		names := make([]string, len(us))
		for i, u := range us {
			names[i] = u.name
		}
		return nil, fmt.Errorf("unit symbol %q is ambiguous (%s); use the unit's name", s, strings.Join(names, ", "))
	}
}

// Units returns every unit once, aliases not repeated, in registration order.
func (r *Registry) Units() []*Unit { return append([]*Unit(nil), r.units...) }

// Names returns every attribute name, aliases included, in registration order. They
// are the attributes of Namespace.
func (r *Registry) Names() []string { return append([]string(nil), r.names...) }

// Dimensions returns every dimension, in order of first registration.
func (r *Registry) Dimensions() []string { return append([]string(nil), r.dims...) }

// Namespace returns the `units` object: one unit capsule per attribute name, aliases
// included. It freezes the registry.
func (r *Registry) Namespace() cty.Value {
	r.frozen = true
	if len(r.byName) == 0 {
		return cty.EmptyObjectVal
	}
	attrs := make(map[string]cty.Value, len(r.byName))
	for n, u := range r.byName {
		attrs[n] = u.Value()
	}
	return cty.ObjectVal(attrs)
}

// unitsOf returns the units of a dimension in registration order, or of every
// dimension when dim is empty.
func (r *Registry) unitsOf(dim string) []*Unit {
	if dim == "" {
		return r.Units()
	}
	var out []*Unit
	for _, u := range r.units {
		if u.dimension == dim {
			out = append(out, u)
		}
	}
	return out
}

func (r *Registry) sortedDimensions() []string {
	d := r.Dimensions()
	sort.Strings(d)
	return d
}
