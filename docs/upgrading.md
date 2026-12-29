# Upgrading from v1.118

## The module has a new path

`github.com/ubiquiti-community/go-unifi` is now `oddparts.dev/go-unifi`. Change
every import, then run `go get oddparts.dev/go-unifi@latest` and
`go mod tidy`. Package names are the same.

## Fields you read are pointers

A string, bool or number on a struct the SDK reads is now a pointer: `*string`,
`*bool`, `*int64`. nil means the controller did not report the field. A pointer
to `false`, `0` or `""` means it reported that value. Settings structs follow
the same rule. Before, both came back as the zero value.

```go
// before
if wlan.Enabled { ... }
wlan := &unifi.WLAN{Name: "guest", Enabled: true}

// now
if wlan.Enabled != nil && *wlan.Enabled { ... }
wlan := &unifi.WLAN{Name: new("guest"), Enabled: new(true)}
```

`unifi.Ptr("guest")` does the same as `new("guest")`.

These stay plain values: the ids and the `attr_` fields, a setting's `Key`,
`ClientInfo.Id`, `NetworkMembersGroup.ID`, and `Network.Enabled`, which is true
when the controller leaves it out.

Look out for code that still compiles but means something else:

- `a.Name == b.Name` compares two pointers.
- `%v` prints an address.
- Copying a struct shares its values. Assign a new pointer instead of writing
  through the old one.

`Network.InternetAccessEnabled` used to read as true when it was missing. It is
nil now, and nil means the network has access.

A list the controller did not report is nil. Some, such as `WLAN.SaeGroups`,
came back empty.

## Writes send what they sent before

`CreateX`, `UpdateX` and `UpdateSetting` do not tell nil from zero. A field that
was always sent still goes out as `false`, `0` or `""` when you leave it nil. A
string or bool that was left out when empty is still left out when you point it
at `""` or `false`. To change one field, or to clear one, use `PatchX`.
`UpdateXFields` also sends exactly the fields you name.

What differs:

- `UpdateNetwork` leaves `internet_access_enabled` out when it is nil, so it
  cannot turn access off by accident. `CreateNetwork` still sends `false`.
- `UpdateXFields` with a named field left nil sends `""` or `false` for a string
  or bool, and `null` for an integer. Set the value you mean.
- `UpdateSetting`, `UpdateSettingFields` and `PatchSetting` replace the struct
  you pass with the controller's reply. A field the reply leaves out is nil.

`LANCreate` and the other network create types have not changed.

## The fact tables moved to package `meta`

`unifi` no longer exports what the controller's definitions and measurements
say about a field, only the types and the client. A program that needs those
facts imports `oddparts.dev/go-unifi/meta`.

| Removed from `unifi` and `unifi/settings` | In `meta` |
|---|---|
| `FieldConstraints`, `FieldValidationPatterns` | `FieldMeta.Constraint` |
| `NetworkVLANMin`, `WLANSecurityValues` and the like | `Constraint.Min`, `Max`, `MinLength`, `MaxLength`, `Values`, `Int64Values` |
| `BehaviorByRelease`, `BehaviorFor` | `FieldMeta.Measured`, `ResourceMeta.Measured`, `QuirksFor` |
| `PreferenceOwnedFields` and its per-release forms | `Measured.Owns`, `UOSExcludes` |
| `FieldLifecycle` | `Since`, `Until` |
| `ResourceCollections`, `EnvelopeFields` | `ResourceMeta.Collection`, `FieldMeta.Envelope` |
| `FieldCoercionFloors` | none; `schemas/behavior.json` in this module has them |
| package `wirecontract` | the whole of `meta` |

`meta.Lookup("unifi", "WLAN")` returns a type's fields.

## New

- `LANPatch.Purpose` moves a network between corporate, guest and vlan-only.
- `PatchSite` changes a site's description.

## The client reports more failures

- A v1 answer with `meta.rc` `"error"` is an error even when its status is 200.
  Most calls used to return an empty result, or success for a delete.
- `New` fails when it cannot tell what kind of controller it reached. Set
  `Config.ControllerKind` to skip the check.
- A 404, 401 or 429 now also matches `*APIError`, which has the status, method,
  path and code. Test for `*NotFoundError`, `*LoginRequiredError` or
  `*RateLimitError` first if you handle both. `errors.Is` with `ErrNotFound` or
  `ErrLoginRequired` works too.
- An answer that is not JSON is an `*APIError` with the text in `Body`.
- A 5xx is no longer retried when it carries an `api.err` code, or for a `PATCH`
  sent through `Do`.

With a username and password, the client logs in again when its session ends. A
`POST` is repeated afterwards only when the 401 shows it was never handled.

The default `User-Agent` is `go-unifi`. Set `Config.UserAgent` to your own.
