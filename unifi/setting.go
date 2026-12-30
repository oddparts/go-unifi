package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"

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
		return nil, nil, confirmMissing(err, key, func() error {
			all, err := notNull(c.ListSettings(ctx, site))
			if err == nil {
				_, err = findBy(all, &NotFoundError{Attr: "key", Value: key}, func(s *settings.RawSetting) string { return s.GetKey() })
			}
			return err
		})
	}

	if respBody.Data == nil {
		return nil, nil, fmt.Errorf("%w: the %q setting", errNoList, key)
	}
	unnamed := false
	for _, d := range respBody.Data {
		var setting Setting
		if !isJSONObject(d) {
			return nil, nil, fmt.Errorf("an entry of the answer for the %q setting is not an object", key)
		}
		if err := json.Unmarshal(d, &setting); err != nil {
			return nil, nil, err
		}
		if setting.Key == key {
			return &setting, d, nil
		}
		unnamed = unnamed || setting.Key == ""
	}
	return nil, nil, notListed(&NotFoundError{Attr: "key", Value: key}, unnamed)
}

// ListSettings retrieves all settings for a site
// The endpoint returns an array of all setting objects identified by their 'key' attribute.
func (c *ApiClient) ListSettings(ctx context.Context, site string) ([]settings.RawSetting, error) {
	return envelopeList[settings.RawSetting](ctx, c, fmt.Sprintf("api/s/%s/get/setting", site))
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
	if reflect.ValueOf(out).IsNil() {
		return fmt.Errorf("the %q section cannot be read into a nil %T", key, out)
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
		err = fmt.Errorf("failed to unmarshal response: %w", err)
		if string(body) != "{}" {
			err = afterWrite(err)
		}
		return err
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

// addressSetting adds what a section write carries besides its fields: the key,
// and the ids out already holds.
func addressSetting(patch json.RawMessage, key string, out settings.Setting) (json.RawMessage, error) {
	encoded, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	var held, members map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &held); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(patch, &members); err != nil {
		return nil, err
	}
	for _, wire := range []string{"_id", "site_id"} {
		if id, ok := held[wire]; ok {
			members[wire] = id
		}
	}
	members["key"] = json.RawMessage(strconv.Quote(key))
	return json.Marshal(members)
}
