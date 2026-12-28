package main

import (
	"maps"
	"slices"
)

type patchType struct {
	Name, Of string
	Fields   []patchField
}

type patchField struct {
	*FieldInfo
	Type string
}

// Patches reports whether the resource gets a patch type and a PatchX method:
// the ones whose UpdateX is the generated one, unless overridden.
func (r *ResourceInfo) Patches() bool {
	if p := resourceOverrides()[r.StructName].Patch; p != nil && !*p {
		return false
	}
	return !r.IsSetting() && r.Exports("Update")
}

// PatchTypes lists the resource's patch type and, on a replacing endpoint,
// one for each object nested in it. A merging endpoint takes objects whole.
func (r *ResourceInfo) PatchTypes() []patchType {
	if !r.Patches() {
		return nil
	}
	byName := map[string]patchType{}
	var add func(typeName string)
	add = func(typeName string) {
		p := patchType{Name: typeName + "Patch", Of: typeName}
		if _, done := byName[p.Name]; done {
			return
		}
		for _, f := range r.patchFields(typeName) {
			var t string
			switch {
			case f.IsArray:
				elem := f.FieldType
				if f.OmitEmpty && f.IsPointer {
					elem = "*" + elem
				}
				t = "OptSlice[" + elem + "]"
			case r.IsV2() && r.Types[f.FieldType] != nil:
				add(f.FieldType)
				t = "Opt[" + f.FieldType + "Patch]"
			default:
				t = "Opt[" + f.FieldType + "]"
			}
			p.Fields = append(p.Fields, patchField{f, t})
		}
		byName[p.Name] = p
	}
	add(r.StructName)

	out := make([]patchType, 0, len(byName))
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		out = append(out, byName[name])
	}
	return out
}

// patchFields is the writable fields of one type, in the read struct's order.
func (r *ResourceInfo) patchFields(typeName string) []*FieldInfo {
	fields := r.Types[typeName].Fields
	var out []*FieldInfo
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		f := fields[key]
		envelope := f != nil && typeName == r.StructName && slices.Contains(envelopeJSONKeys, f.JSONName)
		if f != nil && !envelope && !f.ReadOnly && !f.NoPatch {
			out = append(out, f)
		}
	}
	return out
}

// PatchReplacesElements reports whether any patch field is an array of objects.
func (r *ResourceInfo) PatchReplacesElements() bool {
	for _, p := range r.PatchTypes() {
		for _, f := range p.Fields {
			if f.IsArray && r.Types[f.FieldType] != nil {
				return true
			}
		}
	}
	return false
}
