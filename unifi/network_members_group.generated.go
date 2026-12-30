// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"encoding/json"
	"errors"
	"fmt"
)

type NetworkMembersGroup struct {
	ID      string   `json:"id,omitempty"`
	Members []string `json:"members"` // .{1,100}
	Name    *string  `json:"name"`    // .{1,100}
	Type    *string  `json:"type"`    // CLIENTS|USERS
}

// MarshalJSON fixes up the write shape of this type.
//
// Slices marked nil-as-empty are sent as [] rather than null. They serialize
// unconditionally by design -- an empty list has to reach the wire to clear
// the value -- but a caller that never touched the field holds nil, and the
// controller rejects null where it expects an array.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src NetworkMembersGroup) MarshalJSON() ([]byte, error) {
	type Alias NetworkMembersGroup
	src.Name = orZero(src.Name)
	src.Type = orZero(src.Type)
	return json.Marshal(&struct {
		Members []string `json:"members"`
		*Alias
	}{
		Members: emptyIfNil(src.Members),
		Alias:   (*Alias)(&src),
	})
}

func (dst *NetworkMembersGroup) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a NetworkMembersGroup")
	}
	type Alias NetworkMembersGroup
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

// NetworkMembersGroupPatch is a partial write of NetworkMembersGroup: unset fields are not sent.
type NetworkMembersGroupPatch struct {
	Members OptSlice[string] `json:"members,omitzero"` // .{1,100}
	Name    Opt[string]      `json:"name,omitzero"`    // .{1,100}
	Type    Opt[string]      `json:"type,omitzero"`    // CLIENTS|USERS
}
