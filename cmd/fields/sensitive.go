package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"oddparts.dev/go-unifi/internal/fields"
)

// sensitiveIndex maps a controller collection name (lowercased schema file
// base name, e.g. "wlanconf") to the set of wire field leaf names UniFi
// lists in sensitive_metadata.json.
type sensitiveIndex map[string]map[string]bool

// loadSensitiveMetadata builds a sensitiveIndex from the controller's
// sensitive_metadata.json. A missing or empty one is an error: it would
// publish an empty redaction list.
func loadSensitiveMetadata(path string) (sensitiveIndex, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Values are usually lists of field names, but single-field entries ship
	// as a bare string (e.g. "rogue": "essid" in the distinct section).
	var meta struct {
		ByCollection         map[string]any `json:"sensitive_db_fields_by_collection"`
		DistinctByCollection map[string]any `json:"sensitive_distinct_db_fields_by_collection"`
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		return nil, fmt.Errorf("unable to parse sensitive metadata: %w", err)
	}

	index := make(sensitiveIndex)
	addLeaf := func(collection string, field string) {
		leaves := index[collection]
		if leaves == nil {
			leaves = make(map[string]bool)
			index[collection] = leaves
		}
		// Nested entries are dotted paths (auth_servers.x_secret);
		// FieldInfo carries leaf wire names, so index the leaf.
		parts := strings.Split(field, ".")
		leaves[parts[len(parts)-1]] = true
	}

	for _, byCollection := range []map[string]any{meta.ByCollection, meta.DistinctByCollection} {
		for collection, value := range byCollection {
			switch entry := value.(type) {
			case string:
				addLeaf(collection, entry)
			case []any:
				for _, field := range entry {
					name, ok := field.(string)
					if !ok {
						return nil, fmt.Errorf("unexpected sensitive metadata entry %v for %s", field, collection)
					}
					addLeaf(collection, name)
				}
			default:
				return nil, fmt.Errorf("unexpected sensitive metadata shape %T for %s", value, collection)
			}
		}
	}

	if len(index) == 0 {
		return nil, fmt.Errorf("%s lists no sensitive fields", path)
	}
	return index, nil
}

// secretNameRe separates secret material from the anonymization-only entries
// in sensitive_metadata.json (name, hostname, serial, usernames,
// certificates, ...). ipsec_key_exchange is a protocol setting, which is why
// the key match is suffix-anchored. The names at the end hold a key and do not
// look it: the terminal's id is all that guest access stores for IPpay, an FRR
// configuration has its neighbors' passwords, and a webhook is its URL.
var secretNameRe = regexp.MustCompile(`(?i)passw|passphrase|secret|token|psk|sim_pin|private_key|auth_?key|api_?key|authentication_keys|_key$` +
	`|^(x_wep|x_vwirekey|x_ssh_hostkey|x_authorize_transactionkey|x_paypal_signature|x_ippay_terminalid|community|device_auth` +
	`|wireguard_client_configuration_file|openvpn_configuration|frr_bgpd_config|x_guest_data_webhook_url|x_external_authorization_url)$`)

// notSecretRe takes back what secretNameRe matches by accident.
var notSecretRe = regexp.MustCompile(`(?i)public_key$|^zone_key$|_(id|filename|alert|psk_radius)$`)

func isSecretName(name string) bool {
	return secretNameRe.MatchString(name) && !notSecretRe.MatchString(name)
}

// addNamedSecrets adds the string fields named like a secret to the index. The
// controller's list leaves out most of them, such as the payment keys.
func addNamedSecrets(index sensitiveIndex, r *ResourceInfo) {
	collection := r.Collection
	if r.IsSetting() {
		collection = "setting" // the controller keeps every section in one
	}
	for _, t := range r.Types {
		for _, f := range t.Fields {
			if f == nil || f.FieldType != fields.String || !isSecretName(f.JSONName) {
				continue
			}
			if index[collection] == nil {
				index[collection] = map[string]bool{}
			}
			index[collection][f.JSONName] = true
		}
	}
}

// addSensitiveOverrides adds the fields overrides/fields.toml marks sensitive
// to the index, under the resource's collection. A nested field whose own name
// says nothing, such as "key", is indexed as "parent.name" and redacted with
// its parent. A mark that would redact nothing is an error.
func addSensitiveOverrides(index sensitiveIndex, r *ResourceInfo) error {
	for _, typeName := range slices.Sorted(maps.Keys(r.Types)) {
		for name, fo := range resourceOverrides()[typeName].Field {
			if !fo.Sensitive {
				continue
			}
			if !isSecretName(name) {
				parent := r.parentOf(typeName)
				if !isSecretName(parent) {
					return fmt.Errorf("%s field %q is marked sensitive, but the secret-name rule does not match it, so it would never be redacted", typeName, name)
				}
				name = parent + "." + name
			}
			if index[r.Collection] == nil {
				index[r.Collection] = map[string]bool{}
			}
			index[r.Collection][name] = true
		}
	}
	return nil
}

// parentOf is the wire name of the field that holds a nested type.
func (r *ResourceInfo) parentOf(typeName string) string {
	for _, t := range r.Types {
		for _, f := range t.Fields {
			if f != nil && f.FieldType == typeName {
				return f.JSONName
			}
		}
	}
	return ""
}
