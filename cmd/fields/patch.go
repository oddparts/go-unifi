package main

import (
	"fmt"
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

// Patches reports whether the resource gets a patch type: the ones whose
// UpdateX is the generated one and every settings section, unless overridden.
func (r *ResourceInfo) Patches() bool {
	switch p := resourceOverrides()[r.StructName].Patch; p {
	case nil:
		return r.Exports("Update") || r.PatchOnly()
	case false:
		return false
	case "type":
		return true
	default:
		panic(fmt.Sprintf("[%s] patch = %#v: want false or \"type\"", r.StructName, p))
	}
}

// PatchMethod reports whether the generator also writes the PatchX method.
func (r *ResourceInfo) PatchMethod() bool {
	return r.Patches() && !r.IsSetting() && resourceOverrides()[r.StructName].Patch == nil
}

func (f *FieldInfo) setPatch(v any) {
	switch v {
	case true, false:
		f.NoPatch, f.KeyedPatch = v == false, false
	case "keyed":
		f.NoPatch, f.KeyedPatch = true, true
	default:
		panic(fmt.Sprintf("%s: patch = %#v: want a boolean or \"keyed\"", f.JSONName, v))
	}
}

// PatchTypes lists the resource's patch type and one for each object a patch
// merges into. A merging endpoint takes objects whole, outside a keyed array.
func (r *ResourceInfo) PatchTypes() []patchType {
	if !r.Patches() {
		return nil
	}
	byName := map[string]patchType{}
	var add func(typeName string, merges bool)
	add = func(typeName string, merges bool) {
		of, pkg := typeName, ""
		if r.IsSetting() {
			// The settings package has no Opt aliases.
			pkg = "types."
			if typeName == r.StructName {
				of = r.CleanStructName()
			}
		}
		p := patchType{Name: of + "Patch", Of: of}
		if _, done := byName[p.Name]; done {
			return
		}
		for _, f := range r.patchFields(typeName) {
			var t string
			switch {
			case f.IsArray:
				t = pkg + "OptSlice[" + f.elemType() + "]"
			case merges && r.Types[f.FieldType] != nil:
				add(f.FieldType, merges)
				t = "Opt[" + f.FieldType + "Patch]"
			default:
				t = pkg + "Opt[" + f.FieldType + "]"
			}
			p.Fields = append(p.Fields, patchField{f, t})
		}
		byName[p.Name] = p
	}
	add(r.StructName, r.IsV2())
	for _, f := range r.Types[r.StructName].Fields {
		if f != nil && f.KeyedPatch {
			add(f.FieldType, true)
		}
	}

	out := make([]patchType, 0, len(byName))
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		out = append(out, byName[name])
	}
	return out
}

// elemType is an array field's element type as the read struct declares it.
func (f *FieldInfo) elemType() string {
	if f.OmitEmpty && f.IsPointer {
		return "*" + f.FieldType
	}
	return f.FieldType
}

// patchFields is the writable fields of one type, in the read struct's order.
func (r *ResourceInfo) patchFields(typeName string) []*FieldInfo {
	fields := r.Types[typeName].Fields
	var out []*FieldInfo
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		f := fields[key]
		envelope := f != nil && typeName == r.StructName &&
			(slices.Contains(envelopeJSONKeys, f.JSONName) || r.IsSetting() && f.JSONName == "key")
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
