# Unifi Go SDK [![Go Reference](https://pkg.go.dev/badge/oddparts.dev/go-unifi.svg)](https://pkg.go.dev/oddparts.dev/go-unifi)

A Go client for the UniFi Network controller. It speaks the API that the UniFi
UI itself uses, so a program can read and change networks, WiFi, firewall
rules, VPNs, devices and settings.

It is for Go programs that automate or test a controller. The
[oddparts/unifi provider](https://github.com/oddparts/terraform-provider-unifi)
and [ubitofu](https://github.com/oddparts/ubitofu) are built on it.
[oddparts.dev/unifi](https://oddparts.dev/unifi) shows how they fit together.

Ubiquiti does not document this API and changes it between releases.
`unifi.FloorVersion` and `unifi.UnifiVersion` name the oldest and newest
UniFi Network releases your copy serves.

## Why this fork exists

go-unifi began as a fork of
[ubiquiti-community/go-unifi](https://github.com/ubiquiti-community/go-unifi).
We keep our own because our tools need more from the client than its types:

- `Patch` methods write only the fields you set, zero values included. The
  controller keeps the rest.
- Fields you read are pointers, so a setting the controller did not report is
  not mistaken for `false` or `0`.
- Package `meta` says how the controller treats each field: accepted values,
  secrets, and what happens when you leave it out or clear it.
- The code is generated from one exact controller release, pinned by checksum.
- It needs only the standard library.

[Upgrading](docs/upgrading.md) lists what to change if you come from
v1.118 or from the old module path.

## Installation

```bash
go get oddparts.dev/go-unifi
```

The module has no dependencies outside the standard library.

## Quick start

Turn off a wireless network, leaving its other settings alone:

```go
package main

import (
	"context"
	"log"
	"os"

	"oddparts.dev/go-unifi/unifi"
)

func main() {
	ctx := context.Background()
	client, err := unifi.New(ctx, &unifi.Config{
		BaseURL: os.Getenv("UNIFI_API"), // https://192.168.1.1
		APIKey:  os.Getenv("UNIFI_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	wlans, err := client.ListWLAN(ctx, "default")
	if err != nil {
		log.Fatal(err)
	}
	for _, wlan := range wlans {
		if wlan.Name == nil || *wlan.Name != "guest" {
			continue
		}
		// Only the fields set here are sent. The controller keeps the rest.
		_, err := client.PatchWLAN(ctx, "default", wlan.ID, &unifi.WLANPatch{
			Enabled:         unifi.Set(false),
			ScheduleEnabled: unifi.Set(false),
		})
		if err != nil {
			log.Fatal(err)
		}
	}
}
```

`Config` also takes a username and password, a CA bundle for a console with its
own certificate, and your own `*http.Client`. Match errors with
`errors.Is(err, unifi.ErrNotFound)`, or test the controller's code with
`HasCode` on `*unifi.APIError`. `client.Do` reaches endpoints the SDK does not model.

## Versioning

Each release names the UniFi Network version it was generated and tested
against. Semantic versioning tracks the Go API, with one deviation:
controller-forced breaking changes ship in documented minor releases rather
than a `/vN` bump per controller train. Pin an exact version for module-strict
guarantees.

The [compatibility policy](docs/compatibility.md) covers how upstream schema
drift is absorbed, and why older SDK tags stay the way to target older
controllers.

The [architecture notes](docs/development/architecture.md) describe the
whole pipeline: capture, locked generation and measured overrides. The
[new-controller runbook](docs/development/new-controller.md) covers moving to
a new controller version.

[Where go-unifi's facts come from](docs/development/where-facts-come-from.md)
explains where every field and behaviour fact comes from, and what may and may
not be written by hand. Read it before changing a field, a fact or an
override.

## Code generation

The generator builds data models and basic REST methods from the JSON field
definitions in `internal-dependencies.jar`. These definitions contain field
names plus regex and enum validation. They extract into a gitignored cache
under [schemas/](schemas). Controller bytes and extracted definitions stay
outside Git.

[`schemas/capture.lock.json`](schemas/capture.lock.json) identifies the exact
controller artifact and expected extracted snapshots. Put the retained artifact
in a restricted content-addressed store and set `GO_UNIFI_CONTENT_STORE`. Then
run `go generate ./...`. Generation fails if the retained bytes are missing or
changed. A successful run re-stamps the lock's input digests and
`schemas/GENERATED_SHA256`, so the tree it leaves is consistent. Generation never
looks up "latest," downloads a replacement, or changes which artifact the lock
names.

Maintainers capture a new artifact separately with `cmd/schema-capture`. That
command stores the bytes by SHA-256 and proposes a new lock. Ordinary generation
remains offline. See [schemas/README.md](schemas/README.md) for the capture
procedure.

Nothing about the controller is typed by hand. Fields come from the locked
controller's own definitions, and behaviour (required fields, clearing
semantics, capability gates) is measured against a real controller and
recorded in `schemas/behavior.json`. The v2 objects, which the jar's field
definitions do not cover, are read from its compiled classes: obfuscation
renamed them, but their route and JSON annotations survive.
[Where go-unifi's facts come from](docs/development/where-facts-come-from.md)
has the rules for changing any of this.

## Contributing

Open a pull request and a maintainer will review and merge it.
[CONTRIBUTING.md](CONTRIBUTING.md) covers building, testing and how commits
are written.
