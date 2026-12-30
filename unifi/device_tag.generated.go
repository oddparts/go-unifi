// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"encoding/json"
	"errors"
	"fmt"
)

type DeviceTag struct {
	ID string `json:"_id,omitempty"`

	DeviceMACAdditions []string `json:"device_mac_additions,omitempty"`
	DeviceMACRemovals  []string `json:"device_mac_removals,omitempty"`
	MemberDeviceMacs   []string `json:"member_device_macs"`
	Name               *string  `json:"name"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src DeviceTag) MarshalJSON() ([]byte, error) {
	type Alias DeviceTag
	src.Name = orZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceTag) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a DeviceTag")
	}
	type Alias DeviceTag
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
