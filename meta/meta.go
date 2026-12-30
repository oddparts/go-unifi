// Package meta describes the UniFi Network controller's fields and what it was
// measured to do with them. unifi does not import it, so API users never link it.
package meta

// Releases is a set of controller releases: bit i stands for ReleaseNames[i].
type Releases uint8

// Has reports whether the set holds release.
func (r Releases) Has(release string) bool {
	for i, name := range ReleaseNames {
		if name == release {
			return r&(1<<i) != 0
		}
	}
	return false
}

// ResourceMeta is one wire type that no other type nests.
type ResourceMeta struct {
	// Package is "unifi" or "unifi/settings", and GoType the type's name in it.
	Package, GoType string

	// Name is the controller's name for the type, which differs from GoType
	// for a settings section ("Usg" is "SettingUsg").
	Name string

	// Collection is the controller collection the records live in.
	Collection string

	// Path is the generated client's REST path segment, and V2 whether it is
	// on the v2 API. Both are zero for a hand-written client.
	Path string
	V2   bool

	// Since is the first release that has the type and Until the first that
	// no longer does; empty reaches that end of the range.
	Since, Until string

	// Branches is what a BranchSet indexes, each named by the wire values that
	// select it ("purpose=wan").
	Branches []string

	Measured []ResourceMeasured
	Fields   []FieldMeta
}

// BranchSet is a set of a resource's branches: bit i stands for Branches[i].
type BranchSet uint64

// ResourceMeasured is what the releases in Releases were measured to do with
// the resource as a whole.
type ResourceMeasured struct {
	Releases Releases

	// NotServed is the reply a known-good create got on a release that no
	// longer serves the type.
	NotServed string

	// Branches is the branches that apply, and Populated those whose
	// controller-filled fields were measured (see FieldMeta's PopulatedOn).
	Branches, Populated BranchSet

	// CreateRequiredWhen and UpdateRequiredWhen list the fields a write is
	// refused without on one branch. An empty Fields is a measurement too.
	CreateRequiredWhen, UpdateRequiredWhen []Requirement

	// Combinations is what creates setting several fields together did.
	Combinations []Combination
}

// Combination is one set of values tried together, as comma-separated
// wire=value pairs. "protocol_number=6" is protocol sent as "6".
type Combination struct {
	When     string
	Accepted bool
}

// Requirement is the fields a write on one branch needs.
type Requirement struct {
	When   string
	Fields []string
}

// FieldMeta is one wire field.
type FieldMeta struct {
	Wire string

	// GoName is empty for a wire the controller was measured on that the Go
	// type does not model.
	GoName string

	// Type is "bool", "string", "int64", "number", "object" or "array<...>",
	// and Struct the Go name of the object's or element's type.
	Type, Struct string

	Pointer bool

	// Embedded is the embedded struct the field is promoted from.
	Embedded string

	// Envelope marks the id, site and hidden flags of a stored document.
	Envelope bool

	// Sensitive is the controller's own verdict that the field is secret.
	Sensitive bool

	// Since and Until are as on ResourceMeta.
	Since, Until string

	// CreateDefault marks a field a create computes when it is left unset,
	// and AlwaysArrayOnCreate one sent as [] rather than left out or null.
	CreateDefault, AlwaysArrayOnCreate bool

	// ClearableSlot marks an optional string whose explicit "" is sent.
	ClearableSlot bool

	ClearStrategy ClearStrategy

	// Constraint is the controller's validation rule.
	Constraint *Constraint

	// Measured is what each release was measured to do with the field. A
	// release in no entry has nothing recorded.
	Measured []Measured

	Fields []FieldMeta
}

// SecretCandidate reports whether the wire name carries UniFi's x_ prefix.
func (f FieldMeta) SecretCandidate() bool {
	return len(f.Wire) > 1 && f.Wire[:2] == "x_"
}

// ClearStrategy is how a stored value was measured to be cleared. For a field that
// is not a string, ClearWithEmpty does not say which of the two writes was tried:
// Account.tunnel_medium_type took "" and Network.wan_smartq_down_rate took 0.
type ClearStrategy uint8

const (
	// ClearUnmeasured also covers releases that disagree, and fields that some
	// way of clearing was not tried on.
	ClearUnmeasured  ClearStrategy = iota
	ClearWithEmpty                 // writing "", or the zero of the field's type, clears
	ClearByOmitting                // leaving the field out clears
	ClearWithNull                  // writing null clears
	ClearNotPossible               // all three were tried, and none clears
)

// Constraint is the controller's validation rule for a field.
type Constraint struct {
	Pattern string

	// Values or Int64Values is set when the pattern is a plain enumeration.
	Values      []string
	Int64Values []int64

	Min, Max  int64
	HasBounds bool

	MinLength, MaxLength int64
	HasLength            bool
}

// Measured is what the releases in Releases were measured to do with a field.
type Measured struct {
	Releases Releases

	// RequiredOnCreate: a create without the field is refused.
	RequiredOnCreate bool
	// MinItems is the fewest elements a present list may carry.
	MinItems int
	// Range is the measured span of an integer field.
	Range *Range
	// Enum is the measured vocabulary of an enum field.
	Enum *Enum
	// ValueTried: a create's reply was recorded per kind of value.
	ValueTried bool
	// ReadOnly: the controller does not take a written value.
	ReadOnly bool
	// Discarded: accepted on create and not stored.
	Discarded bool
	// AbsentWhenUnset: a read leaves the key out while it has no value.
	AbsentWhenUnset bool
	// NeverAssigned: left unset for good when a create omits it.
	NeverAssigned bool
	// FactoryDefault is a fresh site's value, when HasFactoryDefault.
	FactoryDefault    string
	HasFactoryDefault bool
	// Written is what writing the field's own value back did: "stored",
	// "refused <status> <code>" and so on.
	Written string

	// DeclaredOn is the branches whose class in the controller has the field.
	// No write was tried.
	DeclaredOn BranchSet
	// Swept: the field was written per branch, and StoredOn is where it stuck.
	Swept    bool
	StoredOn BranchSet
	// RefusedEverywhere: every branch that tried the field refused it.
	RefusedEverywhere bool
	// PopulatedOn is the branches on which the controller fills the field in.
	PopulatedOn BranchSet
	// UISends lists conditions under which the controller's UI sends the
	// field, each comma-separated wire=value pairs that all hold.
	UISends []string

	// Owns, on a mode field, is the sibling wires the controller manages while
	// it is "auto", less UOSExcludes on UniFi OS. Empty non-nil: owns nothing.
	Owns, UOSExcludes []string

	// Mirrors and SideEffects name the other types' fields a write of this
	// one also changes, as comma-separated "<GoType>.<wire>", or "none".
	Mirrors, SideEffects string

	// Empty, Omit and Null record what a write of "" (or the type's zero), of
	// nothing and of null did, and EmptyWhen where it depends on another field.
	Empty, Omit, Null string
	EmptyWhen         []EmptyCase
}

// Range is an inclusive integer span.
type Range struct{ Min, Max int64 }

// Enum is a measured vocabulary.
type Enum struct {
	// Accepted pairs each spelling a create stored with what a read returned.
	Accepted [][2]string
	// Refused spellings, and Unmeasured ones no create could carry.
	Refused, Unmeasured []string
}

// EmptyCase is the empty-write result for one value of another field.
type EmptyCase struct{ When, Empty, Omit string }

// Lookup returns the fields of the Go type goType in pkg, nested types
// included.
func Lookup(pkg, goType string) ([]FieldMeta, bool) {
	for _, r := range Resources {
		if r.Package != pkg {
			continue
		}
		if r.GoType == goType {
			return r.Fields, true
		}
		if fields, ok := lookupNested(r.Fields, goType); ok {
			return fields, true
		}
	}
	return nil, false
}

func lookupNested(fields []FieldMeta, goType string) ([]FieldMeta, bool) {
	for _, f := range fields {
		if f.Struct == goType {
			return f.Fields, true
		}
		if found, ok := lookupNested(f.Fields, goType); ok {
			return found, true
		}
	}
	return nil, false
}
