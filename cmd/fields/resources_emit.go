package main

import "slices"

// resourceIndexEntry is what the generator knows about one generated
// resource that a consumer cannot recover from the Go type alone.
type resourceIndexEntry struct {
	// Collection is the controller's collection name, the key
	// SensitiveFieldsByCollection uses.
	Collection string
	// Envelope lists the wire names of the document envelope the type
	// carries, after overrides retagged or removed any of them.
	Envelope []string
}

// envelopeFieldKeys are the keys NewResource files the envelope's fields
// under in a resource's base type. Other fields share the leading spaces,
// which only sort them to the top of the struct (Device's mac, Client's
// display_name), so the envelope is named key by key.
var envelopeFieldKeys = []string{"   ID", "   SiteID", "  Hidden", "  HiddenID", "  NoDelete", "  NoEdit"}

// resourceIndex returns r's entry. Overrides retag the envelope's fields
// (NetworkMembersGroup's _id is id on the wire) or remove them (a true v2
// object has no site_id), but their keys survive either way, so what is
// left under them is exactly the envelope the generated type carries.
func resourceIndex(r *ResourceInfo) resourceIndexEntry {
	entry := resourceIndexEntry{Collection: r.Collection, Envelope: []string{}}
	base := r.Types[r.StructName].Fields
	for _, key := range envelopeFieldKeys {
		if f := base[key]; f != nil {
			entry.Envelope = append(entry.Envelope, f.JSONName)
		}
	}
	slices.Sort(entry.Envelope)
	return entry
}
