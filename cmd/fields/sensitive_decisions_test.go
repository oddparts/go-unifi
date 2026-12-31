package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/meta"
)

// Every text field whose name suggests a credential, decided by hand. A new one
// fails the test until it is on a list. Keep them independent of secretNameRe.
var (
	credentialFields = strings.Fields(`
	auth_token community device_auth google_maps_api_key lte_password lte_sim_pin openvpn_configuration password
	plain_text_authentication_key preshared_key psk sso_token ubic_2fa_token wireguard_client_configuration_file
	wireguard_client_preshared_key x_auth_key x_authorize_transactionkey x_baresip_password x_ca_key
	x_client_private_key x_client_private_key_password x_dh_key x_element_psk x_external_authorization_secret
	x_facebook_app_secret x_google_client_secret x_guest_data_webhook_secret x_iapp_key x_ippay_terminalid
	x_ipsec_pre_shared_key x_merchantwarrior_apikey x_merchantwarrior_apipassphrase x_mesh_psk x_mgmt_key
	x_openvpn_password x_openvpn_shared_secret_key x_passphrase x_password x_paypal_password x_paypal_signature
	x_pptpc_password x_private_key x_quickpay_apikey x_secret x_server_key x_shared_client_key x_ssh_md5passwd
	x_ssh_password x_ssh_sha512passwd x_stripe_api_key x_uplink_password x_wan_ipip_password x_wan_password
	x_wechat_app_secret x_wechat_secret_key x_wep x_wireguard_private_key
	`)
	// Ids, usernames, certificates, public keys, URLs and settings. OSPFRouter's
	// key is secret inside md5_authentication_keys alone, and frr_bgpd_config is
	// redacted from errors although reading it stays possible.
	plainFields = strings.Fields(`
	auth auth_ids auth_port auth_type auth_url auth_vals authentication_type baresip_auth_user config
	deauth_req_timeout external_authorization_timeout_message external_authorization_timeout_seconds
	frr_bgpd_config group_rekey igmp_mcrtrexpiretime ipsec_key_exchange key lcm_tracker_seed lte_auth_type
	network_auth_type network_auth_url personal_wifi_password_network_id personal_wifi_password_wlan_id
	portal_customized_authentication_text portal_customized_unsplash_author_name
	portal_customized_unsplash_author_username public_key radius_auth_type signature token_id wep_idx
	wireguard_client_peer_public_key wireguard_public_key wpa_psk_radius x_authorize_loginid x_ca_crt
	x_certificate_arn x_certificate_pem x_client_crt x_client_crt_filename x_client_private_key_filename
	x_element_essid x_external_authorization_url x_guest_data_webhook_url x_merchantwarrior_merchantuuid
	x_mesh_essid x_paypal_username x_quickpay_agreementid x_quickpay_merchantid x_server_crt x_shared_client_crt
	x_ssh_keys x_ssh_username zone_key
	`)
)

var suggestsCredential = regexp.MustCompile(`(?i)^x_|pass|pwd|secret|token|key|auth|cred|_pin$|psk|wep|community|signat|cert|crt|priv|seed|webhook|config(uration)?(_file)?$`)

func TestEveryCredentialFieldIsDecided(t *testing.T) {
	files, err := filepath.Glob("../../schemas/union/fields/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no definitions: %v", err)
	}
	seen := map[string]bool{}
	var walk func(name string, v any)
	walk = func(name string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, inner := range v {
				walk(k, inner)
			}
		case []any:
			for _, inner := range v {
				walk(name, inner)
			}
		case string:
			boolean := slices.Contains([]string{"true|false", "false|true", "true", "false"}, v)
			if !boolean && name != "<key>" && suggestsCredential.MatchString(name) {
				seen[name] = true
			}
		}
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		walk("", v)
	}
	for name := range seen {
		if slices.Contains(credentialFields, name) == slices.Contains(plainFields, name) {
			t.Errorf("%s: decide whether it holds a credential", name)
		}
	}
	for _, name := range slices.Concat(credentialFields, plainFields) {
		if !seen[name] {
			t.Errorf("%s: no definition has it", name)
		}
	}
}

func TestMetaMarksTheDecidedCredentials(t *testing.T) {
	marked := 0
	for _, n := range newMetaTree(t).nodes {
		if text := n.field.Type == "string" || n.field.Type == "array<string>"; !text || n.field.GoName == "" {
			continue
		}
		want := slices.Contains(credentialFields, n.field.Wire) || strings.HasSuffix(n.id, ".md5_authentication_keys.key")
		if n.field.Sensitive != want {
			t.Errorf("%s: sensitive = %t, want %t", n.id, n.field.Sensitive, want)
		}
		if want {
			marked++
		}
	}
	if marked < len(credentialFields)/2 || len(meta.Resources) == 0 {
		t.Errorf("only %d fields were compared", marked)
	}
}
