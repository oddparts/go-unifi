package unifi

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"
)

const (
	PurposeCorporate = "corporate"
	PurposeGuest     = "guest"
	PurposeVLANOnly  = "vlan-only"
	PurposeWAN       = "wan"
	PurposeSiteVPN   = "site-vpn"
	PurposeVPNClient = "vpn-client"
	PurposeUserVPN   = "remote-user-vpn"
)

// WANNetworkGroupDefault is the wan_networkgroup value that identifies a
// site's single default (primary) WAN network, as opposed to a secondary
// uplink in "WAN2".."WAN9" or the cellular failover slot "WAN_LTE_FAILOVER"
// (wan_networkgroup's own pattern: WAN[2-9]?|WAN_LTE_FAILOVER).
//
// This is not a naming convention a caller could pick differently -- it is
// the controller's own bookkeeping. Measured on 10.6.101: a WAN network
// created with wan_networkgroup omitted from the request comes back with
// wan_networkgroup and attr_hidden_id both stored as "WAN", and a second WAN
// create that explicitly names wan_networkgroup "WAN" is then refused
// (api.err.WanConfigurationForNetworkGroupAlreadyExists) -- the omitted key
// and the literal string collide, so the server treats them as the same
// slot. See TestIntegrationDefaultWANNetworkIdentity.
const WANNetworkGroupDefault = "WAN"

// CreateNetwork creates a network from the fields of d its purpose has, and
// refuses one without a purpose.
func (c *ApiClient) CreateNetwork(ctx context.Context, site string, d *Network) (*Network, error) {
	body, err := d.createBody()
	if err != nil {
		return nil, err
	}
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/networkconf", site), body, func(v *Network) string { return v.ID })
}

// What a create computes beyond the fields the caller set.

// derive fills the DHCP range the controller requires on a new LAN.
func (c *LANCreate) derive() {
	if c.IPSubnet == nil {
		return
	}
	// No range for a subnet that cannot hold one.
	start, stop, err := dhcpRange(*c.IPSubnet)
	if err != nil {
		return
	}
	if c.DHCPDStart == nil || *c.DHCPDStart == "" {
		c.DHCPDStart = &start
	}
	if c.DHCPDStop == nil || *c.DHCPDStop == "" {
		c.DHCPDStop = &stop
	}
}

// derive turns VLAN tagging on with an id, and names the default group.
func (c *VLANCreate) derive() {
	c.VLANEnabled = c.VLANEnabled || (c.VLAN != nil && *c.VLAN > 0)
	if c.NetworkGroup == nil || *c.NetworkGroup == "" {
		c.NetworkGroup = new("LAN")
	}
}

// ipv6Enabled follows wan_type_v6, which the controller does not do itself.
func (c *WANCreate) ipv6Enabled() bool {
	v6 := c.WANTypeV6
	return v6 != nil && *v6 != "" && *v6 != "disabled"
}

// nonEmpty drops "" from an optional string the controller rejects empty.
func nonEmpty(s *string) *string {
	if s != nil && *s == "" {
		return nil
	}
	return s
}

// dhcpRange derives the controller's default DHCP range for a subnet.
func dhcpRange(cidr string) (start, end string, err error) {
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil {
		return "", "", err
	}

	// Only support IPv4
	if !prefix.Addr().Is4() {
		return "", "", fmt.Errorf("only IPv4 supported")
	}

	networkAddr := prefix.Masked().Addr()
	bits := prefix.Bits()

	// Calculate the number of host addresses
	hostBits := 32 - bits
	numHosts := uint32(1) << hostBits

	// UniFi's rules based on subnet size:
	// /30 or smaller (4 or fewer IPs): No DHCP (too small)
	// /29 (8 IPs): Start at +2, End at -2 (gives 4 usable IPs)
	// /28 to /24: Start at +6, End at -1 (broadcast)
	// /23 and larger: Start at +6, End at -1

	if bits >= 30 {
		return "", "", fmt.Errorf("subnet too small for DHCP (/%d)", bits)
	}

	// Convert network address to uint32 for arithmetic
	ip4 := networkAddr.As4()
	baseIP := uint32(ip4[0])<<24 | uint32(ip4[1])<<16 | uint32(ip4[2])<<8 | uint32(ip4[3])

	var startOffset, endOffset uint32

	if bits == 29 {
		// /29: 8 IPs total
		// Network: .0, Gateway: .1, DHCP: .2-.5, Reserved: .6, Broadcast: .7
		startOffset = 2
		endOffset = 2
	} else {
		// /28 and larger
		// Network: .0, Gateway: .1, Reserved: .2-.5, DHCP: .6 to (broadcast-1)
		startOffset = 6
		endOffset = 1
	}

	startIP := baseIP + startOffset
	endIP := baseIP + numHosts - 1 - endOffset

	// Convert back to netip.Addr
	start = netip.AddrFrom4([4]byte{
		byte(startIP >> 24),
		byte(startIP >> 16),
		byte(startIP >> 8),
		byte(startIP),
	}).String()

	end = netip.AddrFrom4([4]byte{
		byte(endIP >> 24),
		byte(endIP >> 16),
		byte(endIP >> 8),
		byte(endIP),
	}).String()

	return start, end, nil
}
