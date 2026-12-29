package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	"oddparts.dev/go-unifi/unifi/settings"
)

type Setting struct {
	Id     string `json:"_id,omitempty"`
	SiteId string `json:"site_id,omitempty"`
	Key    string `json:"key"`
}

func GetSetting[T settings.Setting](c *ApiClient, ctx context.Context, site string) (*Setting, T, error) {
	// Create a zero value of T to determine the key
	var zeroValue T
	key, err := settings.GetSettingKey(zeroValue)
	if err != nil {
		return nil, zeroValue, fmt.Errorf("failed to determine setting key: %w", err)
	}

	setting, raw, err := c.settingDocument(ctx, site, key)
	if err != nil {
		return nil, zeroValue, err
	}

	var result T
	err = json.Unmarshal(raw, &result)
	if err != nil {
		return nil, zeroValue, err
	}

	return setting, result, nil
}

// settingDocument reads one section as stored, with its identity.
func (c *ApiClient) settingDocument(ctx context.Context, site, key string) (*Setting, json.RawMessage, error) {
	var respBody struct {
		Meta meta              `json:"meta"`
		Data []json.RawMessage `json:"data"`
	}

	if err := c.do(
		ctx,
		"GET",
		fmt.Sprintf("api/s/%s/get/setting/%s", site, key),
		nil,
		&respBody,
	); err != nil {
		return nil, nil, err
	}

	var setting *Setting
	for _, d := range respBody.Data {
		if err := json.Unmarshal(d, &setting); err != nil {
			return nil, nil, err
		}
		if setting.Key == key {
			return setting, d, nil
		}
	}
	return nil, nil, &NotFoundError{}
}

// ListSettings retrieves all settings for a site
// The endpoint returns an array of all setting objects identified by their 'key' attribute.
func (c *ApiClient) ListSettings(ctx context.Context, site string) ([]settings.RawSetting, error) {
	var respBody struct {
		Meta meta                  `json:"meta"`
		Data []settings.RawSetting `json:"data"`
	}

	err := c.do(
		ctx,
		"GET",
		fmt.Sprintf("api/s/%s/get/setting", site),
		nil,
		&respBody,
	)
	if err != nil {
		return nil, err
	}

	return respBody.Data, nil
}

// UpdateSetting updates a setting using the appropriate endpoint based on the setting type
// The setting's Key field will be automatically set based on the type.
func (c *ApiClient) UpdateSetting(ctx context.Context, site string, setting settings.Setting) error {
	// Determine the key from the setting type
	key, err := settings.GetSettingKey(setting)
	if err != nil {
		return fmt.Errorf("failed to determine setting key: %w", err)
	}

	// Set the key field
	setting.SetKey(key)

	var respBody struct {
		Meta meta              `json:"meta"`
		Data []json.RawMessage `json:"data"`
	}

	err = c.do(
		ctx,
		"PUT",
		fmt.Sprintf("api/s/%s/set/setting/%s", site, key),
		setting,
		&respBody,
	)
	if err != nil {
		return err
	}

	if len(respBody.Data) != 1 {
		return &NotFoundError{}
	}

	// Unmarshal the response back into the setting
	if err := decodeSetting(respBody.Data[0], setting); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return nil
}

// PatchSetting writes the fields set in patch to its section and decodes the
// stored section into out. An empty patch only reads; Delete() is refused.
func (c *ApiClient) PatchSetting(ctx context.Context, site string, patch settings.Patch, out settings.Setting) error {
	key, err := settings.GetSettingKey(out)
	if err != nil {
		return fmt.Errorf("failed to determine setting key: %w", err)
	}
	if key != patch.SettingKey() {
		return fmt.Errorf("a %q patch cannot be read into %T, the %q section", patch.SettingKey(), out, key)
	}
	body, err := encodePatch(patch)
	if err != nil {
		return err
	}
	if string(body) != "{}" {
		if body, err = addressSetting(body, key, out); err != nil {
			return err
		}
	}

	stored, err := mergePut(ctx, c, fmt.Sprintf("api/s/%s/set/setting/%s", site, key), body,
		func(ctx context.Context) (*json.RawMessage, error) {
			_, raw, err := c.settingDocument(ctx, site, key)
			return &raw, err
		})
	if err != nil {
		return err
	}
	if err := decodeSetting(*stored, out); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}
	return nil
}

// decodeSetting replaces out with the stored section. It decodes into a new
// value because json writes through pointers the caller may still share.
func decodeSetting(raw json.RawMessage, out settings.Setting) error {
	stored := reflect.New(reflect.TypeOf(out).Elem())
	if err := json.Unmarshal(raw, stored.Interface()); err != nil {
		return err
	}
	reflect.ValueOf(out).Elem().Set(stored.Elem())
	return nil
}

// addressSetting adds what a masked section write carries besides its fields:
// the key, and whatever identity out already holds.
func addressSetting(patch json.RawMessage, key string, out settings.Setting) (json.RawMessage, error) {
	out.SetKey(key)
	identity, err := maskedBody(out, []string{"key"})
	if err != nil {
		return nil, err
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(identity, &members); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(patch, &members); err != nil {
		return nil, err
	}
	return json.Marshal(members)
}

// UpdateSettingFields writes only the named wire fields of a setting section
// and leaves the rest of the stored section untouched. Names are the wire
// names of the section's own struct ("ntp_server_1"); the section key is
// carried along with the identity fields whether or not the mask names it.
//
// Measured on 10.4.57, set/setting/<key> merges a partial body -- a field the
// body leaves out keeps its stored value -- so this is a direct masked PUT.
// TestIntegrationSettingPartialWriteMerges pins that.
func (c *ApiClient) UpdateSettingFields(ctx context.Context, site string, setting settings.Setting, fields ...string) error {
	if len(fields) == 0 {
		return fmt.Errorf("a masked write needs at least one field; to write the whole section, use UpdateSetting")
	}

	key, err := settings.GetSettingKey(setting)
	if err != nil {
		return fmt.Errorf("failed to determine setting key: %w", err)
	}
	setting.SetKey(key)

	// The key addresses the section the way _id addresses an object.
	body, err := maskedBody(setting, append(slices.Clone(fields), "key"))
	if err != nil {
		return err
	}

	var respBody struct {
		Meta meta              `json:"meta"`
		Data []json.RawMessage `json:"data"`
	}
	if err := c.do(
		ctx,
		"PUT",
		fmt.Sprintf("api/s/%s/set/setting/%s", site, key),
		body,
		&respBody,
	); err != nil {
		return err
	}

	if len(respBody.Data) != 1 {
		return &NotFoundError{}
	}

	if err := decodeSetting(respBody.Data[0], setting); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return nil
}
