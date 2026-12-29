package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Network is one controller object whose purposes send different fields, so
// each gets a Create and a Patch type of its own.

// networkPurpose is one [[Network.purpose]] table.
type networkPurpose struct {
	// Name is the suffix of the unifi.PurposeX constant.
	Name string `toml:"name"`
	// Type names the Create and Patch types; purposes may share one.
	Type   string   `toml:"type"`
	Fields []string `toml:"fields"`
	// Without makes the purpose its type's first one minus these fields.
	Without []string `toml:"without"`
	// Derive calls the hand-written derive method before encoding a create.
	Derive bool `toml:"derive"`
	// PatchFields are common fields a patch of the type sends although its
	// create does not hold them.
	PatchFields []string `toml:"patch_fields"`
}

// networkSynthetic is a listed wire key the struct does not have: create
// computes it with the Create method, and a patch sets it.
type networkSynthetic struct {
	Name   string `toml:"name"`
	Type   string `toml:"type"`
	Create string `toml:"create"`
	Wire   string `toml:"-"`
}

type networkData struct {
	Lists                           []networkList
	Clearable, DropEmpty, AllArrays []string
	Types                           []*networkType
}

type networkList struct {
	Purpose string
	Fields  []string
}

type networkType struct {
	Name, Path, Method     string
	Purposes               []networkVariant
	Derive                 bool
	Create                 []networkField
	Patch                  []patchField
	EmptyArrays, DropEmpty []string
	Synthetic              []networkSynthetic
	PatchFields            []string
}

type networkVariant struct {
	Name string
	// Clear is the type's fields this purpose does not send.
	Clear []string
}

type networkField struct {
	*FieldInfo
	Type, Tag string
}

func (f *FieldInfo) setNetworkFlags(o fieldOverride) {
	f.Clearable = f.Clearable || o.Clearable
	f.DropEmpty = f.DropEmpty || o.DropEmpty
	f.AlwaysArray = f.AlwaysArray || o.AlwaysArray
	f.CreateDefault = f.CreateDefault || o.CreateDefault
}

// Network is nil for every resource but Network.
func (r *ResourceInfo) Network() *networkData {
	spec := resourceOverrides()[r.StructName]
	if len(spec.Purpose) == 0 {
		return nil
	}
	byWire := wireIndex(r.Types[r.StructName])
	data := &networkData{}
	for _, wire := range slices.Sorted(maps.Keys(byWire)) {
		f := byWire[wire]
		if f.Clearable {
			data.Clearable = append(data.Clearable, wire)
		}
		if f.DropEmpty {
			data.DropEmpty = append(data.DropEmpty, wire)
		}
		if f.AlwaysArray {
			data.AllArrays = append(data.AllArrays, wire)
		}
	}

	types := map[string]*networkType{}
	fieldsOf := map[string][]string{} // a type's own fields, without the common ones
	for _, p := range spec.Purpose {
		fields := p.Fields
		t := types[p.Type]
		if t == nil {
			t = &networkType{Name: p.Type, Path: r.ResourcePath, Method: r.CreateMethod, Derive: p.Derive, PatchFields: p.PatchFields}
			types[p.Type], fieldsOf[p.Type] = t, p.Fields
			data.Types = append(data.Types, t)
		}
		variant := networkVariant{Name: p.Name}
		if len(p.Without) > 0 {
			fields = slices.DeleteFunc(slices.Clone(fieldsOf[p.Type]), func(wire string) bool {
				return slices.Contains(p.Without, wire)
			})
			for _, wire := range p.Without {
				f := byWire[wire]
				if f == nil || !f.IsPointer || !f.OmitEmpty || !slices.Contains(fieldsOf[p.Type], wire) {
					panic(fmt.Sprintf("network purpose %s: without %q is not an optional field of %s", p.Name, wire, p.Type))
				}
				variant.Clear = append(variant.Clear, f.FieldName)
			}
		}
		t.Purposes = append(t.Purposes, variant)
		data.Lists = append(data.Lists, networkList{p.Name, slices.Concat(spec.CommonFields, fields)})
	}

	common := slices.DeleteFunc(slices.Clone(spec.CommonFields), func(wire string) bool {
		return wire == "purpose" || slices.Contains(envelopeJSONKeys, wire)
	})
	for _, t := range data.Types {
		t.fill(byWire, spec.Synthetic, slices.Concat(common, fieldsOf[t.Name]))
	}
	return data
}

// fill gives the type its members, in the read struct's order.
func (t *networkType) fill(byWire map[string]*FieldInfo, synthetic map[string]networkSynthetic, wires []string) {
	var members []*FieldInfo
	for _, wire := range wires {
		if s, ok := synthetic[wire]; ok {
			s.Wire = wire
			t.Synthetic = append(t.Synthetic, s)
			members = append(members, &FieldInfo{FieldName: s.Name, JSONName: wire, FieldType: s.Type})
			continue
		}
		f := byWire[wire]
		if f == nil {
			panic(fmt.Sprintf("network type %s lists %q, which is not a Network field", t.Name, wire))
		}
		members = append(members, f)
	}
	for _, wire := range t.PatchFields {
		f := byWire[wire]
		if f == nil {
			panic(fmt.Sprintf("network type %s patches %q, which is not a Network field", t.Name, wire))
		}
		t.Patch = append(t.Patch, patchField{f, "Opt[" + f.FieldType + "]"})
	}
	slices.SortFunc(members, func(a, b *FieldInfo) int { return strings.Compare(a.FieldName, b.FieldName) })

	for _, f := range members {
		if f.ReadOnly {
			continue
		}
		if !f.NoPatch {
			opt := "Opt[" + f.FieldType + "]"
			if f.IsArray {
				opt = "OptSlice[" + f.elemType() + "]"
			}
			t.Patch = append(t.Patch, patchField{f, opt})
		}
		if _, ok := synthetic[f.JSONName]; ok {
			continue
		}

		typ, omitEmpty := f.FieldType, f.OmitEmpty
		optionalString := !f.IsArray && f.IsPointer && f.OmitEmpty && typ == "string"
		switch {
		case f.IsArray:
			typ = "[]" + f.elemType()
		case f.IsPointer && f.OmitEmpty:
			typ = "*" + typ
		}
		if f.AlwaysArray {
			omitEmpty = false
			t.EmptyArrays = append(t.EmptyArrays, f.FieldName)
		}
		if f.DropEmpty {
			omitEmpty = true
		}
		if optionalString && !f.Clearable {
			t.DropEmpty = append(t.DropEmpty, f.FieldName)
		}
		tag := f.JSONName
		if omitEmpty {
			tag += ",omitempty"
		}
		t.Create = append(t.Create, networkField{f, typ, tag})
	}
	slices.SortFunc(t.Patch, func(a, b patchField) int { return strings.Compare(a.FieldName, b.FieldName) })
}
