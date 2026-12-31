//go:build integration

// integration/clearing_client_integration_test.go
package unifi_test

import (
	"context"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	"oddparts.dev/go-unifi/internal/probe"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationClearingThroughTheClient asks whether a caller holding this
// client can actually clear a field the controller clears on "".
//
// TestIntegrationClearingSemantics already answers the controller half of
// that question, by PUTting raw documents: on 10.6.101 domain_name,
// mac_override, native_networkconf_id and charged_as all accept "", all
// clear on it, and all keep their stored value when the key is left out.
// None of that says the client can express it: an unset field and one set to
// "" have to come out differently.
//
// So this probe drives the public methods instead of the wire, and measures
// three things per field, in order:
//
//	SEEDED     a non-default value written through the client is stored
//	SURVIVES   a patch that does not set the field leaves it alone
//	CLEARED    the clearing call empties it in the stored document
//
// SURVIVES is the one that would catch this going wrong. Making an empty
// string reach the wire is easy; making it reach the wire ONLY when the
// caller asked for it is the whole problem, and a fix that sent "" on every
// write would trade a missing feature for silent data loss. Each SURVIVES
// step therefore also asserts that its write landed -- a rejected write, or
// one the encoder rendered into nothing, preserves every field there is, and
// would pass an assertion that only looked at the field under test.
//
// Every verdict comes from a plain GET of the stored document. Never from
// the write's own response: a v1 PUT that changed nothing answers 200 with
// an empty data array, so a field read out of that response looks cleared
// whatever the controller did. That is the exact mistake that put
// OMIT-CLEARS in schemas/behavior.json for 39 fields the controller was
// preserving.
//
// TestIntegrationDHCPSlotsClearWithAnEmptyString is the same question asked
// of the eight DHCP slots, which were measured first.
func TestIntegrationClearingThroughTheClient(t *testing.T) {
	ctx, c, s := livetest.MutatingHarness(t, 20*time.Minute)
	client := harnessClient(ctx, t, c)

	t.Run("networkconf/domain_name", func(t *testing.T) {
		created, err := client.CreateNetwork(ctx, c.Site, &Network{
			Name: strPtr("clear-client-domain"), Purpose: new(PurposeCorporate), Enabled: true,
			IPSubnet: strPtr("10.98.1.1/24"), VLANEnabled: new(true), VLAN: ptrInt64(981),
			NetworkGroup: strPtr("LAN"), DomainName: strPtr("clear.example"),
		})
		if err != nil {
			t.Fatalf("CreateNetwork: %v", err)
		}
		defer client.DeleteNetwork(context.WithoutCancel(ctx), c.Site, created.ID, "") //nolint:errcheck
		read := networkReader(ctx, t, s, c.Site, created.ID)

		wantStored(t, read(), "domain_name", "clear.example", "seeded through CreateNetwork")

		if _, err := client.PatchNetworkLAN(ctx, c.Site, created.ID, &LANPatch{Name: Set("clear-client-domain-renamed")}); err != nil {
			t.Fatalf("PatchNetworkLAN leaving domain_name unset: %v", err)
		}
		after := read()
		wantWriteLanded(t, after, "name", "clear-client-domain-renamed")
		wantStored(t, after, "domain_name", "clear.example", "a patch that left DomainName unset")

		if _, err := client.PatchNetworkLAN(ctx, c.Site, created.ID, &LANPatch{DomainName: Set("")}); err != nil {
			t.Fatalf("PatchNetworkLAN clearing domain_name: %v", err)
		}
		wantCleared(t, read(), "domain_name", `PatchNetworkLAN with DomainName set to ""`)
	})

	t.Run("networkconf/mac_override", func(t *testing.T) {
		created, err := client.CreateNetwork(ctx, c.Site, &Network{
			Name: strPtr("clear-client-mac"), Purpose: new(PurposeCorporate), Enabled: true,
			IPSubnet: strPtr("10.98.2.1/24"), VLANEnabled: new(true), VLAN: ptrInt64(982),
			NetworkGroup:       strPtr("LAN"),
			MACOverrideEnabled: new(true), MACOverride: new("00:11:22:33:44:66"),
		})
		if err != nil {
			t.Fatalf("CreateNetwork: %v", err)
		}
		defer client.DeleteNetwork(context.WithoutCancel(ctx), c.Site, created.ID, "") //nolint:errcheck
		read := networkReader(ctx, t, s, c.Site, created.ID)

		wantStored(t, read(), "mac_override", "00:11:22:33:44:66", "seeded through CreateNetwork")

		if _, err := client.PatchNetworkLAN(ctx, c.Site, created.ID, &LANPatch{Name: Set("clear-client-mac-renamed")}); err != nil {
			t.Fatalf("PatchNetworkLAN leaving mac_override unset: %v", err)
		}
		after := read()
		wantWriteLanded(t, after, "name", "clear-client-mac-renamed")
		wantStored(t, after, "mac_override", "00:11:22:33:44:66", "a patch that left MACOverride unset")

		if _, err := client.PatchNetworkLAN(ctx, c.Site, created.ID, &LANPatch{MACOverride: Set("")}); err != nil {
			t.Fatalf("PatchNetworkLAN clearing mac_override: %v", err)
		}
		wantCleared(t, read(), "mac_override", `PatchNetworkLAN with MACOverride set to ""`)
	})

	t.Run("portconf/native_networkconf_id", func(t *testing.T) {
		native := clearingClientNetwork(ctx, t, client, c.Site,
			"clear-client-native", "10.98.3.1/24", 983)

		created, err := client.CreatePortProfile(ctx, c.Site, &PortProfile{
			Name: new("clear-client-port"), Forward: new("all"), PoeMode: new("auto"), OpMode: new("switch"),
			NATiveNetworkID: new(native),
		})
		if err != nil {
			t.Fatalf("CreatePortProfile: %v", err)
		}
		defer client.DeletePortProfile(context.WithoutCancel(ctx), c.Site, created.ID) //nolint:errcheck
		read := storedReader(ctx, t, s, c.Site, "portconf", created.ID)

		wantStored(t, read(), "native_networkconf_id", native, "seeded through CreatePortProfile")

		if _, err := client.PatchPortProfile(ctx, c.Site, created.ID, &PortProfilePatch{Name: Set("clear-client-port-renamed")}); err != nil {
			t.Fatalf("PatchPortProfile leaving native_networkconf_id unset: %v", err)
		}
		after := read()
		wantWriteLanded(t, after, "name", "clear-client-port-renamed")
		wantStored(t, after, "native_networkconf_id", native, "a patch that left NATiveNetworkID unset")

		if _, err := client.PatchPortProfile(ctx, c.Site, created.ID, &PortProfilePatch{NATiveNetworkID: Set("")}); err != nil {
			t.Fatalf("PatchPortProfile clearing native_networkconf_id: %v", err)
		}
		wantCleared(t, read(), "native_networkconf_id", `PatchPortProfile with NATiveNetworkID set to ""`)
	})

	t.Run("hotspotpackage/charged_as", func(t *testing.T) {
		// The controller's sanitizer refuses a package carrying both
		// duration fields and refuses one carrying neither, so
		// TrialDurationMinutes is here and Hours must stay nil.
		created, err := client.CreateHotspotPackage(ctx, c.Site, &HotspotPackage{
			Name: new("clear-client-package"), ChargedAs: new("hour"), Currency: new("USD"),
			TrialDurationMinutes: ptrInt64(60), TrialReset: new(float64(24)),
		})
		if err != nil {
			t.Fatalf("CreateHotspotPackage: %v", err)
		}
		defer client.DeleteHotspotPackage(context.WithoutCancel(ctx), c.Site, created.ID) //nolint:errcheck
		read := storedReader(ctx, t, s, c.Site, "hotspotpackage", created.ID)

		wantStored(t, read(), "charged_as", "hour", "seeded through CreateHotspotPackage")

		// Each patch sets the duration as well, and has to. The sanitizer
		// runs on the request body rather than on the merged result, so a
		// write that carries neither duration field is refused with
		// api.err.InvalidHotspotPackageDuration even though the stored
		// package has one -- measured on 10.6.101.
		if _, err := client.PatchHotspotPackage(ctx, c.Site, created.ID, &HotspotPackagePatch{
			Name: Set("clear-client-package-renamed"), TrialDurationMinutes: Set(int64(60)),
		}); err != nil {
			t.Fatalf("PatchHotspotPackage leaving charged_as unset: %v", err)
		}
		after := read()
		wantWriteLanded(t, after, "name", "clear-client-package-renamed")
		wantStored(t, after, "charged_as", "hour", "a patch that left ChargedAs unset")

		if _, err := client.PatchHotspotPackage(ctx, c.Site, created.ID, &HotspotPackagePatch{
			ChargedAs: Set(""), TrialDurationMinutes: Set(int64(60)),
		}); err != nil {
			t.Fatalf("PatchHotspotPackage clearing charged_as: %v", err)
		}
		wantCleared(t, read(), "charged_as", `PatchHotspotPackage with ChargedAs set to ""`)
	})
}

// storedReader returns a function that reads one v1 object back as the
// controller holds it.
//
// The indirection is the point: nothing in this probe may take a verdict
// from a write's own response, and a helper that only knows how to GET
// cannot be used that way by accident.
func storedReader(
	ctx context.Context,
	t *testing.T,
	s *livetest.Session,
	site, collection, id string,
) func() map[string]any {
	t.Helper()
	path := "/api/s/" + site + "/rest/" + collection + "/" + id
	return func() map[string]any {
		body, status, err := s.GetJSON(ctx, path)
		mustTransport(t, err)
		doc := firstData(t, body)
		if status != 200 || doc == nil {
			t.Fatalf("re-reading %s answered HTTP %d with %v; a verdict cannot be taken from a "+
				"document that did not come back", path, status, body)
		}
		if err := probe.SameObject(map[string]any{"_id": id}, doc); err != nil {
			t.Fatal(err)
		}
		return doc
	}
}

func networkReader(
	ctx context.Context,
	t *testing.T,
	s *livetest.Session,
	site, id string,
) func() map[string]any {
	t.Helper()
	return storedReader(ctx, t, s, site, "networkconf", id)
}

// mustGetNetwork reads a network back through the client, which is how a
// caller gets the object it is about to edit.
func mustGetNetwork(ctx context.Context, t *testing.T, client *ApiClient, site, id string) *Network {
	t.Helper()
	net, err := client.GetNetwork(ctx, site, id)
	if err != nil {
		t.Fatalf("GetNetwork: %v", err)
	}
	return net
}

// clearingClientNetwork creates a corporate network for another object to
// point at, and returns its id.
func clearingClientNetwork(
	ctx context.Context,
	t *testing.T,
	client *ApiClient,
	site, name, subnet string,
	vlan int64,
) string {
	t.Helper()
	net, err := client.CreateNetwork(ctx, site, &Network{
		Name: strPtr(name), Purpose: new(PurposeCorporate), Enabled: true,
		IPSubnet: strPtr(subnet), VLANEnabled: new(true), VLAN: ptrInt64(vlan),
		NetworkGroup: strPtr("LAN"),
	})
	if err != nil {
		t.Fatalf("create the network %s to reference: %v", name, err)
	}
	t.Cleanup(func() {
		client.DeleteNetwork(context.WithoutCancel(ctx), site, net.ID, "") //nolint:errcheck
	})
	return net.ID
}

// wantStored fails when the stored document does not hold want for wire.
func wantStored(t *testing.T, doc map[string]any, wire string, want any, after string) {
	t.Helper()
	if !jsonEqual(doc[wire], want) {
		t.Errorf("%s is %v after %s, want %v", wire, doc[wire], after, want)
	}
}

// wantCleared fails when the field is still set. blankValue is what decides:
// the controller spells a cleared field as "" on some collections and as a
// dropped key on others, and both mean the same thing to a caller.
func wantCleared(t *testing.T, doc map[string]any, wire, how string) {
	t.Helper()
	if !blankValue(doc[wire]) {
		t.Errorf("%s is still %v after %s.\n\n"+
			"The controller clears this field on an explicit \"\" and preserves it when the key "+
			"is absent, so a caller with no way to send \"\" cannot clear it at all -- they get a "+
			"200 and no change.", wire, doc[wire], how)
	}
}

// wantWriteLanded fails when the write meant to leave a field alone did not
// itself do anything. Preservation measured across a write the controller
// refused is not a measurement.
func wantWriteLanded(t *testing.T, doc map[string]any, wire string, want any) {
	t.Helper()
	if !jsonEqual(doc[wire], want) {
		t.Fatalf("the write did not land: %s is %v, want %v. Nothing this write preserved counts "+
			"for anything until it is known to have changed something.", wire, doc[wire], want)
	}
}
