package unifi

// What a create computes beyond the fields the caller set, matching what
// Network.MarshalJSON computes for a Network without an _id.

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
