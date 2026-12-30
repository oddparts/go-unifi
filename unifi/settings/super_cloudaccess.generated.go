// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type SuperCloudaccess struct {
	BaseSetting

	CertificateArn *string `json:"x_certificate_arn,omitempty"`
	CertificatePem *string `json:"x_certificate_pem,omitempty"`
	DeviceAuth     *string `json:"device_auth,omitempty"`
	DeviceID       *string `json:"device_id,omitempty"`
	Enabled        *bool   `json:"enabled"`
	PrivateKey     *string `json:"x_private_key,omitempty"`
	UbicUuid       *string `json:"ubic_uuid,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src SuperCloudaccess) MarshalJSON() ([]byte, error) {
	type Alias SuperCloudaccess
	src.CertificateArn = nonZero(src.CertificateArn)
	src.CertificatePem = nonZero(src.CertificatePem)
	src.DeviceAuth = nonZero(src.DeviceAuth)
	src.DeviceID = nonZero(src.DeviceID)
	src.Enabled = orZero(src.Enabled)
	src.PrivateKey = nonZero(src.PrivateKey)
	src.UbicUuid = nonZero(src.UbicUuid)
	return json.Marshal((*Alias)(&src))
}

func (dst *SuperCloudaccess) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias SuperCloudaccess
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	// First unmarshal base setting
	if err := json.Unmarshal(b, &dst.BaseSetting); err != nil {
		return fmt.Errorf("unable to unmarshal base setting: %w", err)
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

// SuperCloudaccessPatch is a partial write of SuperCloudaccess: unset fields are not sent.
type SuperCloudaccessPatch struct {
	CertificateArn types.Opt[string] `json:"x_certificate_arn,omitzero"`
	CertificatePem types.Opt[string] `json:"x_certificate_pem,omitzero"`
	DeviceAuth     types.Opt[string] `json:"device_auth,omitzero"`
	DeviceID       types.Opt[string] `json:"device_id,omitzero"`
	Enabled        types.Opt[bool]   `json:"enabled,omitzero"`
	PrivateKey     types.Opt[string] `json:"x_private_key,omitzero"`
	UbicUuid       types.Opt[string] `json:"ubic_uuid,omitzero"`
}

// SettingKey implements Patch.
func (*SuperCloudaccessPatch) SettingKey() string { return "super_cloudaccess" }
