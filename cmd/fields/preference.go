package main

import (
	"sync"

	"oddparts.dev/go-unifi/internal/fields"
)

var (
	preferenceTablesOnce sync.Once
	preferenceTablesMap  map[string]map[string]fields.Preference
)

// loadReleasePreferences reads every release's measured ownership. A
// variable so tests can hand the generator tables instead of the artifacts.
var loadReleasePreferences = fields.LoadReleasePreferences

// preferenceTables lazily loads the measured ownership tables: the ownership
// and uos_pins sections of schemas/behavior.json (see fields.LoadPreferences).
func preferenceTables() map[string]map[string]fields.Preference {
	preferenceTablesOnce.Do(func() {
		tables, err := fields.LoadPreferences()
		if err != nil {
			panic(err)
		}
		preferenceTablesMap = tables
	})
	return preferenceTablesMap
}
