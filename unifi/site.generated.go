// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Site struct {
	ID string `json:"_id,omitempty"`

	Description *string `json:"desc"`
	Name        *string `json:"name"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Site) MarshalJSON() ([]byte, error) {
	type Alias Site
	src.Description = orZero(src.Description)
	src.Name = orZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *Site) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Site")
	}
	type Alias Site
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

// SitePatch is a partial write of Site: unset fields are not sent.
type SitePatch struct {
	Description Opt[string] `json:"desc,omitzero"`
}
