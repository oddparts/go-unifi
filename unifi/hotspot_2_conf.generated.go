// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"oddparts.dev/go-unifi/unifi/types"
)

type Hotspot2Conf struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	AnqpDomainID            *int64                              `json:"anqp_domain_id,omitempty"` // ^0|[1-9][0-9]{0,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5]|$
	Capab                   []Hotspot2ConfCapab                 `json:"capab,omitempty"`
	CellularNetworkList     []Hotspot2ConfCellularNetworkList   `json:"cellular_network_list,omitempty"`
	DeauthReqTimeout        *int64                              `json:"deauth_req_timeout,omitempty"` // [1-9][0-9]|[1-9][0-9][0-9]|[1-2][0-9][0-9][0-9]|3[0-5][0-9][0-9]|3600
	DisableDgaf             *bool                               `json:"disable_dgaf"`
	DomainNameList          []string                            `json:"domain_name_list,omitempty"` // .{1,128}
	FriendlyName            []Hotspot2ConfFriendlyName          `json:"friendly_name,omitempty"`
	GasAdvanced             *bool                               `json:"gas_advanced"`
	GasComebackDelay        *int64                              `json:"gas_comeback_delay,omitempty"`
	GasFragLimit            *int64                              `json:"gas_frag_limit,omitempty"`
	Hessid                  *string                             `json:"hessid"` // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$|^$
	HessidUsed              *bool                               `json:"hessid_used"`
	IPaddrTypeAvailV4       *int64                              `json:"ipaddr_type_avail_v4,omitempty"` // 0|1|2|3|4|5|6|7
	IPaddrTypeAvailV6       *int64                              `json:"ipaddr_type_avail_v6,omitempty"` // 0|1|2
	Icons                   []Hotspot2ConfIcons                 `json:"icons,omitempty"`
	MetricsDownlinkLoad     *int64                              `json:"metrics_downlink_load,omitempty"`
	MetricsDownlinkLoadSet  *bool                               `json:"metrics_downlink_load_set"`
	MetricsDownlinkSpeed    *int64                              `json:"metrics_downlink_speed,omitempty"`
	MetricsDownlinkSpeedSet *bool                               `json:"metrics_downlink_speed_set"`
	MetricsInfoAtCapacity   *bool                               `json:"metrics_info_at_capacity"`
	MetricsInfoLinkStatus   *string                             `json:"metrics_info_link_status,omitempty"` // up|down|test
	MetricsInfoSymmetric    *bool                               `json:"metrics_info_symmetric"`
	MetricsMeasurement      *int64                              `json:"metrics_measurement,omitempty"`
	MetricsMeasurementSet   *bool                               `json:"metrics_measurement_set"`
	MetricsStatus           *bool                               `json:"metrics_status"`
	MetricsUplinkLoad       *int64                              `json:"metrics_uplink_load,omitempty"`
	MetricsUplinkLoadSet    *bool                               `json:"metrics_uplink_load_set"`
	MetricsUplinkSpeed      *int64                              `json:"metrics_uplink_speed,omitempty"`
	MetricsUplinkSpeedSet   *bool                               `json:"metrics_uplink_speed_set"`
	NaiRealmList            []Hotspot2ConfNaiRealmList          `json:"nai_realm_list,omitempty"`
	Name                    *string                             `json:"name,omitempty"` // .{1,128}
	NetworkAccessAsra       *bool                               `json:"network_access_asra"`
	NetworkAccessEsr        *bool                               `json:"network_access_esr"`
	NetworkAccessInternet   *bool                               `json:"network_access_internet"`
	NetworkAccessUesa       *bool                               `json:"network_access_uesa"`
	NetworkAuthType         *int64                              `json:"network_auth_type,omitempty"` // -1|0|1|2|3
	NetworkAuthUrl          *string                             `json:"network_auth_url,omitempty"`
	NetworkType             *int64                              `json:"network_type,omitempty"` // 0|1|2|3|4|5|14|15
	Osu                     []Hotspot2ConfOsu                   `json:"osu,omitempty"`
	OsuSSID                 *string                             `json:"osu_ssid,omitempty"`
	QOSMapDcsp              []Hotspot2ConfQOSMapDcsp            `json:"qos_map_dcsp,omitempty"`
	QOSMapExceptions        []Hotspot2ConfQOSMapExceptions      `json:"qos_map_exceptions,omitempty"`
	QOSMapStatus            *bool                               `json:"qos_map_status"`
	RoamingConsortiumList   []Hotspot2ConfRoamingConsortiumList `json:"roaming_consortium_list,omitempty"`
	SaveTimestamp           *string                             `json:"save_timestamp,omitempty"`
	TCFilename              *string                             `json:"t_c_filename,omitempty"` // .{1,256}
	TCTimestamp             *int64                              `json:"t_c_timestamp,omitempty"`
	VenueGroup              *int64                              `json:"venue_group,omitempty"` // 0|1|2|3|4|5|6|7|8|9|10|11
	VenueName               []Hotspot2ConfVenueName             `json:"venue_name,omitempty"`
	VenueType               *int64                              `json:"venue_type,omitempty"` // 0|1|2|3|4|5|6|7|8|9|10|11|12|13|14|15
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2Conf) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2Conf
	src.DisableDgaf = orZero(src.DisableDgaf)
	src.GasAdvanced = orZero(src.GasAdvanced)
	src.Hessid = orZero(src.Hessid)
	src.HessidUsed = orZero(src.HessidUsed)
	src.MetricsDownlinkLoadSet = orZero(src.MetricsDownlinkLoadSet)
	src.MetricsDownlinkSpeedSet = orZero(src.MetricsDownlinkSpeedSet)
	src.MetricsInfoAtCapacity = orZero(src.MetricsInfoAtCapacity)
	src.MetricsInfoLinkStatus = nonZero(src.MetricsInfoLinkStatus)
	src.MetricsInfoSymmetric = orZero(src.MetricsInfoSymmetric)
	src.MetricsMeasurementSet = orZero(src.MetricsMeasurementSet)
	src.MetricsStatus = orZero(src.MetricsStatus)
	src.MetricsUplinkLoadSet = orZero(src.MetricsUplinkLoadSet)
	src.MetricsUplinkSpeedSet = orZero(src.MetricsUplinkSpeedSet)
	src.Name = nonZero(src.Name)
	src.NetworkAccessAsra = orZero(src.NetworkAccessAsra)
	src.NetworkAccessEsr = orZero(src.NetworkAccessEsr)
	src.NetworkAccessInternet = orZero(src.NetworkAccessInternet)
	src.NetworkAccessUesa = orZero(src.NetworkAccessUesa)
	src.NetworkAuthUrl = nonZero(src.NetworkAuthUrl)
	src.OsuSSID = nonZero(src.OsuSSID)
	src.QOSMapStatus = orZero(src.QOSMapStatus)
	src.SaveTimestamp = nonZero(src.SaveTimestamp)
	src.TCFilename = nonZero(src.TCFilename)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2Conf) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2Conf")
	}
	type Alias Hotspot2Conf
	aux := &struct {
		AnqpDomainID         *types.Number `json:"anqp_domain_id"`
		DeauthReqTimeout     *types.Number `json:"deauth_req_timeout"`
		GasComebackDelay     *types.Number `json:"gas_comeback_delay"`
		GasFragLimit         *types.Number `json:"gas_frag_limit"`
		IPaddrTypeAvailV4    *types.Number `json:"ipaddr_type_avail_v4"`
		IPaddrTypeAvailV6    *types.Number `json:"ipaddr_type_avail_v6"`
		MetricsDownlinkLoad  *types.Number `json:"metrics_downlink_load"`
		MetricsDownlinkSpeed *types.Number `json:"metrics_downlink_speed"`
		MetricsMeasurement   *types.Number `json:"metrics_measurement"`
		MetricsUplinkLoad    *types.Number `json:"metrics_uplink_load"`
		MetricsUplinkSpeed   *types.Number `json:"metrics_uplink_speed"`
		NetworkAuthType      *types.Number `json:"network_auth_type"`
		NetworkType          *types.Number `json:"network_type"`
		TCTimestamp          *types.Number `json:"t_c_timestamp"`
		VenueGroup           *types.Number `json:"venue_group"`
		VenueType            *types.Number `json:"venue_type"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.AnqpDomainID != nil {
		if val, err := aux.AnqpDomainID.Int64(); err == nil {
			dst.AnqpDomainID = &val
		} else if string(*aux.AnqpDomainID) == "" {
			dst.AnqpDomainID = new(int64)
		}
	}
	if aux.DeauthReqTimeout != nil {
		if val, err := aux.DeauthReqTimeout.Int64(); err == nil {
			dst.DeauthReqTimeout = &val
		} else if string(*aux.DeauthReqTimeout) == "" {
			dst.DeauthReqTimeout = new(int64)
		}
	}
	if aux.GasComebackDelay != nil {
		if val, err := aux.GasComebackDelay.Int64(); err == nil {
			dst.GasComebackDelay = &val
		} else if string(*aux.GasComebackDelay) == "" {
			dst.GasComebackDelay = new(int64)
		}
	}
	if aux.GasFragLimit != nil {
		if val, err := aux.GasFragLimit.Int64(); err == nil {
			dst.GasFragLimit = &val
		} else if string(*aux.GasFragLimit) == "" {
			dst.GasFragLimit = new(int64)
		}
	}
	if aux.IPaddrTypeAvailV4 != nil {
		if val, err := aux.IPaddrTypeAvailV4.Int64(); err == nil {
			dst.IPaddrTypeAvailV4 = &val
		} else if string(*aux.IPaddrTypeAvailV4) == "" {
			dst.IPaddrTypeAvailV4 = new(int64)
		}
	}
	if aux.IPaddrTypeAvailV6 != nil {
		if val, err := aux.IPaddrTypeAvailV6.Int64(); err == nil {
			dst.IPaddrTypeAvailV6 = &val
		} else if string(*aux.IPaddrTypeAvailV6) == "" {
			dst.IPaddrTypeAvailV6 = new(int64)
		}
	}
	if aux.MetricsDownlinkLoad != nil {
		if val, err := aux.MetricsDownlinkLoad.Int64(); err == nil {
			dst.MetricsDownlinkLoad = &val
		} else if string(*aux.MetricsDownlinkLoad) == "" {
			dst.MetricsDownlinkLoad = new(int64)
		}
	}
	if aux.MetricsDownlinkSpeed != nil {
		if val, err := aux.MetricsDownlinkSpeed.Int64(); err == nil {
			dst.MetricsDownlinkSpeed = &val
		} else if string(*aux.MetricsDownlinkSpeed) == "" {
			dst.MetricsDownlinkSpeed = new(int64)
		}
	}
	if aux.MetricsMeasurement != nil {
		if val, err := aux.MetricsMeasurement.Int64(); err == nil {
			dst.MetricsMeasurement = &val
		} else if string(*aux.MetricsMeasurement) == "" {
			dst.MetricsMeasurement = new(int64)
		}
	}
	if aux.MetricsUplinkLoad != nil {
		if val, err := aux.MetricsUplinkLoad.Int64(); err == nil {
			dst.MetricsUplinkLoad = &val
		} else if string(*aux.MetricsUplinkLoad) == "" {
			dst.MetricsUplinkLoad = new(int64)
		}
	}
	if aux.MetricsUplinkSpeed != nil {
		if val, err := aux.MetricsUplinkSpeed.Int64(); err == nil {
			dst.MetricsUplinkSpeed = &val
		} else if string(*aux.MetricsUplinkSpeed) == "" {
			dst.MetricsUplinkSpeed = new(int64)
		}
	}
	if aux.NetworkAuthType != nil {
		if val, err := aux.NetworkAuthType.Int64(); err == nil {
			dst.NetworkAuthType = &val
		} else if string(*aux.NetworkAuthType) == "" {
			dst.NetworkAuthType = new(int64)
		}
	}
	if aux.NetworkType != nil {
		if val, err := aux.NetworkType.Int64(); err == nil {
			dst.NetworkType = &val
		} else if string(*aux.NetworkType) == "" {
			dst.NetworkType = new(int64)
		}
	}
	if aux.TCTimestamp != nil {
		if val, err := aux.TCTimestamp.Int64(); err == nil {
			dst.TCTimestamp = &val
		} else if string(*aux.TCTimestamp) == "" {
			dst.TCTimestamp = new(int64)
		}
	}
	if aux.VenueGroup != nil {
		if val, err := aux.VenueGroup.Int64(); err == nil {
			dst.VenueGroup = &val
		} else if string(*aux.VenueGroup) == "" {
			dst.VenueGroup = new(int64)
		}
	}
	if aux.VenueType != nil {
		if val, err := aux.VenueType.Int64(); err == nil {
			dst.VenueType = &val
		} else if string(*aux.VenueType) == "" {
			dst.VenueType = new(int64)
		}
	}

	return nil
}

type Hotspot2ConfCapab struct {
	Port     *int64  `json:"port,omitempty"`     // ^(0|[1-9][0-9]{0,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5])|$
	Protocol *string `json:"protocol,omitempty"` // icmp|tcp_udp|tcp|udp|esp
	Status   *string `json:"status,omitempty"`   // closed|open|unknown
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2ConfCapab) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2ConfCapab
	src.Protocol = nonZero(src.Protocol)
	src.Status = nonZero(src.Status)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2ConfCapab) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfCapab")
	}
	type Alias Hotspot2ConfCapab
	aux := &struct {
		Port *types.Number `json:"port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Port != nil {
		if val, err := aux.Port.Int64(); err == nil {
			dst.Port = &val
		} else if string(*aux.Port) == "" {
			dst.Port = new(int64)
		}
	}

	return nil
}

type Hotspot2ConfCellularNetworkList struct {
	Mcc  *int64  `json:"mcc,omitempty"`
	Mnc  *int64  `json:"mnc,omitempty"`
	Name *string `json:"name,omitempty"` // .{1,128}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2ConfCellularNetworkList) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2ConfCellularNetworkList
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2ConfCellularNetworkList) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfCellularNetworkList")
	}
	type Alias Hotspot2ConfCellularNetworkList
	aux := &struct {
		Mcc *types.Number `json:"mcc"`
		Mnc *types.Number `json:"mnc"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Mcc != nil {
		if val, err := aux.Mcc.Int64(); err == nil {
			dst.Mcc = &val
		} else if string(*aux.Mcc) == "" {
			dst.Mcc = new(int64)
		}
	}
	if aux.Mnc != nil {
		if val, err := aux.Mnc.Int64(); err == nil {
			dst.Mnc = &val
		} else if string(*aux.Mnc) == "" {
			dst.Mnc = new(int64)
		}
	}

	return nil
}

type Hotspot2ConfDescription struct {
	Language *string `json:"language,omitempty"` // [a-z]{3}
	Text     *string `json:"text,omitempty"`     // .{1,128}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2ConfDescription) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2ConfDescription
	src.Language = nonZero(src.Language)
	src.Text = nonZero(src.Text)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2ConfDescription) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfDescription")
	}
	type Alias Hotspot2ConfDescription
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

type Hotspot2ConfFriendlyName struct {
	Language *string `json:"language,omitempty"` // [a-z]{3}
	Text     *string `json:"text,omitempty"`     // .{1,128}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2ConfFriendlyName) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2ConfFriendlyName
	src.Language = nonZero(src.Language)
	src.Text = nonZero(src.Text)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2ConfFriendlyName) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfFriendlyName")
	}
	type Alias Hotspot2ConfFriendlyName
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

type Hotspot2ConfIcon struct {
	Name *string `json:"name,omitempty"` // .{1,128}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2ConfIcon) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2ConfIcon
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2ConfIcon) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfIcon")
	}
	type Alias Hotspot2ConfIcon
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

type Hotspot2ConfIcons struct {
	Data     *string `json:"data,omitempty"`
	Filename *string `json:"filename,omitempty"` // .{1,256}
	Height   *int64  `json:"height,omitempty"`
	Language *string `json:"language,omitempty"` // [a-z]{3}
	Media    *string `json:"media,omitempty"`    // .{1,256}
	Name     *string `json:"name,omitempty"`     // .{1,256}
	Size     *int64  `json:"size,omitempty"`
	Width    *int64  `json:"width,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2ConfIcons) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2ConfIcons
	src.Data = nonZero(src.Data)
	src.Filename = nonZero(src.Filename)
	src.Language = nonZero(src.Language)
	src.Media = nonZero(src.Media)
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2ConfIcons) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfIcons")
	}
	type Alias Hotspot2ConfIcons
	aux := &struct {
		Height *types.Number `json:"height"`
		Size   *types.Number `json:"size"`
		Width  *types.Number `json:"width"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Height != nil {
		if val, err := aux.Height.Int64(); err == nil {
			dst.Height = &val
		} else if string(*aux.Height) == "" {
			dst.Height = new(int64)
		}
	}
	if aux.Size != nil {
		if val, err := aux.Size.Int64(); err == nil {
			dst.Size = &val
		} else if string(*aux.Size) == "" {
			dst.Size = new(int64)
		}
	}
	if aux.Width != nil {
		if val, err := aux.Width.Int64(); err == nil {
			dst.Width = &val
		} else if string(*aux.Width) == "" {
			dst.Width = new(int64)
		}
	}

	return nil
}

type Hotspot2ConfNaiRealmList struct {
	AuthIDs   *string `json:"auth_ids,omitempty"`
	AuthVals  *string `json:"auth_vals,omitempty"`
	EapMethod *int64  `json:"eap_method,omitempty"` // 13|21|18|23|50
	Encoding  *int64  `json:"encoding,omitempty"`   // 0|1
	Name      *string `json:"name,omitempty"`       // .{1,128}
	Status    *bool   `json:"status"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2ConfNaiRealmList) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2ConfNaiRealmList
	src.AuthIDs = nonZero(src.AuthIDs)
	src.AuthVals = nonZero(src.AuthVals)
	src.Name = nonZero(src.Name)
	src.Status = orZero(src.Status)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2ConfNaiRealmList) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfNaiRealmList")
	}
	type Alias Hotspot2ConfNaiRealmList
	aux := &struct {
		EapMethod *types.Number `json:"eap_method"`
		Encoding  *types.Number `json:"encoding"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.EapMethod != nil {
		if val, err := aux.EapMethod.Int64(); err == nil {
			dst.EapMethod = &val
		} else if string(*aux.EapMethod) == "" {
			dst.EapMethod = new(int64)
		}
	}
	if aux.Encoding != nil {
		if val, err := aux.Encoding.Int64(); err == nil {
			dst.Encoding = &val
		} else if string(*aux.Encoding) == "" {
			dst.Encoding = new(int64)
		}
	}

	return nil
}

type Hotspot2ConfOsu struct {
	Description      []Hotspot2ConfDescription  `json:"description,omitempty"`
	FriendlyName     []Hotspot2ConfFriendlyName `json:"friendly_name,omitempty"`
	Icon             []Hotspot2ConfIcon         `json:"icon,omitempty"`
	MethodOmaDm      *bool                      `json:"method_oma_dm"`
	MethodSoapXmlSpp *bool                      `json:"method_soap_xml_spp"`
	Nai              *string                    `json:"nai,omitempty"`
	Nai2             *string                    `json:"nai2,omitempty"`
	OperatingClass   *string                    `json:"operating_class,omitempty"` // [0-9A-Fa-f]{12}
	ServerUri        *string                    `json:"server_uri,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2ConfOsu) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2ConfOsu
	src.MethodOmaDm = orZero(src.MethodOmaDm)
	src.MethodSoapXmlSpp = orZero(src.MethodSoapXmlSpp)
	src.Nai = nonZero(src.Nai)
	src.Nai2 = nonZero(src.Nai2)
	src.OperatingClass = nonZero(src.OperatingClass)
	src.ServerUri = nonZero(src.ServerUri)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2ConfOsu) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfOsu")
	}
	type Alias Hotspot2ConfOsu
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

type Hotspot2ConfQOSMapDcsp struct {
	High *int64 `json:"high,omitempty"`
	Low  *int64 `json:"low,omitempty"`
}

func (dst *Hotspot2ConfQOSMapDcsp) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfQOSMapDcsp")
	}
	type Alias Hotspot2ConfQOSMapDcsp
	aux := &struct {
		High *types.Number `json:"high"`
		Low  *types.Number `json:"low"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.High != nil {
		if val, err := aux.High.Int64(); err == nil {
			dst.High = &val
		} else if string(*aux.High) == "" {
			dst.High = new(int64)
		}
	}
	if aux.Low != nil {
		if val, err := aux.Low.Int64(); err == nil {
			dst.Low = &val
		} else if string(*aux.Low) == "" {
			dst.Low = new(int64)
		}
	}

	return nil
}

type Hotspot2ConfQOSMapExceptions struct {
	Dcsp *int64 `json:"dcsp,omitempty"`
	Up   *int64 `json:"up,omitempty"` // [0-7]
}

func (dst *Hotspot2ConfQOSMapExceptions) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfQOSMapExceptions")
	}
	type Alias Hotspot2ConfQOSMapExceptions
	aux := &struct {
		Dcsp *types.Number `json:"dcsp"`
		Up   *types.Number `json:"up"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Dcsp != nil {
		if val, err := aux.Dcsp.Int64(); err == nil {
			dst.Dcsp = &val
		} else if string(*aux.Dcsp) == "" {
			dst.Dcsp = new(int64)
		}
	}
	if aux.Up != nil {
		if val, err := aux.Up.Int64(); err == nil {
			dst.Up = &val
		} else if string(*aux.Up) == "" {
			dst.Up = new(int64)
		}
	}

	return nil
}

type Hotspot2ConfRoamingConsortiumList struct {
	Name *string `json:"name,omitempty"` // .{1,128}
	Oid  *string `json:"oid,omitempty"`  // .{1,128}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2ConfRoamingConsortiumList) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2ConfRoamingConsortiumList
	src.Name = nonZero(src.Name)
	src.Oid = nonZero(src.Oid)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2ConfRoamingConsortiumList) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfRoamingConsortiumList")
	}
	type Alias Hotspot2ConfRoamingConsortiumList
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

type Hotspot2ConfVenueName struct {
	Language *string `json:"language,omitempty"` // [a-z]{3}
	Name     *string `json:"name,omitempty"`
	Url      *string `json:"url,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Hotspot2ConfVenueName) MarshalJSON() ([]byte, error) {
	type Alias Hotspot2ConfVenueName
	src.Language = nonZero(src.Language)
	src.Name = nonZero(src.Name)
	src.Url = nonZero(src.Url)
	return json.Marshal((*Alias)(&src))
}

func (dst *Hotspot2ConfVenueName) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a Hotspot2ConfVenueName")
	}
	type Alias Hotspot2ConfVenueName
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

func (c *ApiClient) ListHotspot2Conf(ctx context.Context, site string) ([]Hotspot2Conf, error) {
	return envelopeList[Hotspot2Conf](ctx, c, fmt.Sprintf("api/s/%s/rest/hotspot2conf", site))
}

func (c *ApiClient) GetHotspot2Conf(ctx context.Context, site string, id string) (*Hotspot2Conf, error) {
	return envelopeOne[Hotspot2Conf](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/hotspot2conf/%s", site, id), nil)
}

func (c *ApiClient) DeleteHotspot2Conf(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/hotspot2conf/%s", site, id))
}

func (c *ApiClient) CreateHotspot2Conf(ctx context.Context, site string, d *Hotspot2Conf) (*Hotspot2Conf, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/hotspot2conf", site), d, func(v *Hotspot2Conf) string { return v.ID })
}

// Hotspot2ConfPatch is a partial write of Hotspot2Conf: unset fields are not sent.
type Hotspot2ConfPatch struct {
	AnqpDomainID            Opt[int64]                                  `json:"anqp_domain_id,omitzero"` // ^0|[1-9][0-9]{0,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5]|$
	Capab                   OptSlice[Hotspot2ConfCapab]                 `json:"capab,omitzero"`
	CellularNetworkList     OptSlice[Hotspot2ConfCellularNetworkList]   `json:"cellular_network_list,omitzero"`
	DeauthReqTimeout        Opt[int64]                                  `json:"deauth_req_timeout,omitzero"` // [1-9][0-9]|[1-9][0-9][0-9]|[1-2][0-9][0-9][0-9]|3[0-5][0-9][0-9]|3600
	DisableDgaf             Opt[bool]                                   `json:"disable_dgaf,omitzero"`
	DomainNameList          OptSlice[string]                            `json:"domain_name_list,omitzero"` // .{1,128}
	FriendlyName            OptSlice[Hotspot2ConfFriendlyName]          `json:"friendly_name,omitzero"`
	GasAdvanced             Opt[bool]                                   `json:"gas_advanced,omitzero"`
	GasComebackDelay        Opt[int64]                                  `json:"gas_comeback_delay,omitzero"`
	GasFragLimit            Opt[int64]                                  `json:"gas_frag_limit,omitzero"`
	Hessid                  Opt[string]                                 `json:"hessid,omitzero"` // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$|^$
	HessidUsed              Opt[bool]                                   `json:"hessid_used,omitzero"`
	IPaddrTypeAvailV4       Opt[int64]                                  `json:"ipaddr_type_avail_v4,omitzero"` // 0|1|2|3|4|5|6|7
	IPaddrTypeAvailV6       Opt[int64]                                  `json:"ipaddr_type_avail_v6,omitzero"` // 0|1|2
	Icons                   OptSlice[Hotspot2ConfIcons]                 `json:"icons,omitzero"`
	MetricsDownlinkLoad     Opt[int64]                                  `json:"metrics_downlink_load,omitzero"`
	MetricsDownlinkLoadSet  Opt[bool]                                   `json:"metrics_downlink_load_set,omitzero"`
	MetricsDownlinkSpeed    Opt[int64]                                  `json:"metrics_downlink_speed,omitzero"`
	MetricsDownlinkSpeedSet Opt[bool]                                   `json:"metrics_downlink_speed_set,omitzero"`
	MetricsInfoAtCapacity   Opt[bool]                                   `json:"metrics_info_at_capacity,omitzero"`
	MetricsInfoLinkStatus   Opt[string]                                 `json:"metrics_info_link_status,omitzero"` // up|down|test
	MetricsInfoSymmetric    Opt[bool]                                   `json:"metrics_info_symmetric,omitzero"`
	MetricsMeasurement      Opt[int64]                                  `json:"metrics_measurement,omitzero"`
	MetricsMeasurementSet   Opt[bool]                                   `json:"metrics_measurement_set,omitzero"`
	MetricsStatus           Opt[bool]                                   `json:"metrics_status,omitzero"`
	MetricsUplinkLoad       Opt[int64]                                  `json:"metrics_uplink_load,omitzero"`
	MetricsUplinkLoadSet    Opt[bool]                                   `json:"metrics_uplink_load_set,omitzero"`
	MetricsUplinkSpeed      Opt[int64]                                  `json:"metrics_uplink_speed,omitzero"`
	MetricsUplinkSpeedSet   Opt[bool]                                   `json:"metrics_uplink_speed_set,omitzero"`
	NaiRealmList            OptSlice[Hotspot2ConfNaiRealmList]          `json:"nai_realm_list,omitzero"`
	Name                    Opt[string]                                 `json:"name,omitzero"` // .{1,128}
	NetworkAccessAsra       Opt[bool]                                   `json:"network_access_asra,omitzero"`
	NetworkAccessEsr        Opt[bool]                                   `json:"network_access_esr,omitzero"`
	NetworkAccessInternet   Opt[bool]                                   `json:"network_access_internet,omitzero"`
	NetworkAccessUesa       Opt[bool]                                   `json:"network_access_uesa,omitzero"`
	NetworkAuthType         Opt[int64]                                  `json:"network_auth_type,omitzero"` // -1|0|1|2|3
	NetworkAuthUrl          Opt[string]                                 `json:"network_auth_url,omitzero"`
	NetworkType             Opt[int64]                                  `json:"network_type,omitzero"` // 0|1|2|3|4|5|14|15
	Osu                     OptSlice[Hotspot2ConfOsu]                   `json:"osu,omitzero"`
	OsuSSID                 Opt[string]                                 `json:"osu_ssid,omitzero"`
	QOSMapDcsp              OptSlice[Hotspot2ConfQOSMapDcsp]            `json:"qos_map_dcsp,omitzero"`
	QOSMapExceptions        OptSlice[Hotspot2ConfQOSMapExceptions]      `json:"qos_map_exceptions,omitzero"`
	QOSMapStatus            Opt[bool]                                   `json:"qos_map_status,omitzero"`
	RoamingConsortiumList   OptSlice[Hotspot2ConfRoamingConsortiumList] `json:"roaming_consortium_list,omitzero"`
	SaveTimestamp           Opt[string]                                 `json:"save_timestamp,omitzero"`
	TCFilename              Opt[string]                                 `json:"t_c_filename,omitzero"` // .{1,256}
	TCTimestamp             Opt[int64]                                  `json:"t_c_timestamp,omitzero"`
	VenueGroup              Opt[int64]                                  `json:"venue_group,omitzero"` // 0|1|2|3|4|5|6|7|8|9|10|11
	VenueName               OptSlice[Hotspot2ConfVenueName]             `json:"venue_name,omitzero"`
	VenueType               Opt[int64]                                  `json:"venue_type,omitzero"` // 0|1|2|3|4|5|6|7|8|9|10|11|12|13|14|15
}

// PatchHotspot2Conf writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchHotspot2Conf(ctx context.Context, site, id string, p *Hotspot2ConfPatch) (*Hotspot2Conf, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/hotspot2conf/%s", site, id), p, func(ctx context.Context) (*Hotspot2Conf, error) {
		return c.GetHotspot2Conf(ctx, site, id)
	})
}
