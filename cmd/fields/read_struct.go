package main

import (
	"slices"

	"oddparts.dev/go-unifi/internal/fields"
)

var scalarTypes = []string{
	fields.Bool, fields.String, fields.Int, fields.Number, "float64", "DeviceState",
}

// pointToScalars makes every scalar outside the envelope a pointer, nil when
// the controller did not report it. pointer = false in overrides/fields.toml
// opts a field out.
//
// What a whole-object write sends stays what a plain field sends: a field with
// omitempty drops its zero, because the controller refuses or replaces several
// of them empty, and one without sends its zero when unset. Network has its
// own encoder for this.
func (r *ResourceInfo) pointToScalars() {
	for name, t := range r.Types {
		for _, f := range t.Fields {
			if f == nil || f.IsArray || f.KeepValue || !slices.Contains(scalarTypes, f.FieldType) ||
				name == r.StructName && r.isEnvelope(f) {
				continue
			}
			switch wasPointer := f.IsPointer && f.OmitEmpty; {
			case wasPointer:
			case f.ReadOnly:
				f.OmitEmpty = true
			default:
				f.OmitZero, f.SendZero = f.OmitEmpty, !f.OmitEmpty
			}
			f.IsPointer = true
			if f.FieldType == fields.Number {
				f.CustomUnmarshalType, f.CustomUnmarshalFunc = "", "" // it decodes itself
			}
		}
	}
}

func (r *ResourceInfo) isEnvelope(f *FieldInfo) bool {
	return slices.Contains(envelopeJSONKeys, f.JSONName) || r.IsSetting() && f.JSONName == "key"
}
