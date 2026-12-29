package meta

// Quirks is what differs between controller majors and a client has to act on
// at run time.
type Quirks struct {
	// NotServed lists the types whose create the controller no longer stores.
	NotServed []string
	// WANLoadBalanceTypeRequired: a WAN create needs wan_load_balance_type.
	WANLoadBalanceTypeRequired bool
	// NATRuleIndex bounds rule_index, which the controller never assigns.
	NATRuleIndex Range
	// IGMPPrimaryQuerierRequired: enabled IGMP snooping in querier_mode
	// PRIMARY_AND_FAILOVER needs primary_querier.
	IGMPPrimaryQuerierRequired bool
	// ExternalSourceAccepted: a firewall policy may match EXTERNAL_SOURCE.
	// Where it may not, one such create breaks the policy list.
	ExternalSourceAccepted bool
}

// UnknownVersionError is a controller version of no measured major.
type UnknownVersionError string

func (e UnknownVersionError) Error() string {
	return "meta: no quirks measured for UniFi Network version \"" + string(e) + "\""
}

// QuirksFor returns the quirks of version's major, for any minor of it.
// Another major, or an unreadable version, is an error.
func QuirksFor(version string) (Quirks, error) {
	major := version
	for i := range len(version) {
		if version[i] == '.' {
			major = version[:i]
			break
		}
	}
	natRuleIndex := Range{Min: 0, Max: 1<<31 - 1}
	switch major {
	case "10":
		return Quirks{NATRuleIndex: natRuleIndex}, nil
	case "11":
		return Quirks{
			NotServed:                  []string{"ChannelPlan", "DpiApp", "DpiGroup", "FirewallRule", "WLANGroup"},
			WANLoadBalanceTypeRequired: true,
			NATRuleIndex:               natRuleIndex,
			IGMPPrimaryQuerierRequired: true,
		}, nil
	}
	return Quirks{}, UnknownVersionError(version)
}
