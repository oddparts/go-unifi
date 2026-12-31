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

## Updates are patches

`UpdateX` and `UpdateXFields` are gone. `PatchX` takes the object's id and
writes the fields you set. The controller keeps the rest.

```go
// before
wlan.Name = "guest"
client.UpdateWLAN(ctx, site, wlan)
client.UpdateWLANFields(ctx, site, wlan, "name")

// now
client.PatchWLAN(ctx, site, wlan.ID, &unifi.WLANPatch{Name: unifi.Set("guest")})
```

`Set("")`, `Set(false)` and `SetSlice` with an empty slice clear a field.

Inside a list or object that a patch writes whole, an explicit `false`, `0` or
`""` still goes out as it does in a create, so most are left out. An outlet
override's `RelayState` and `CycleEnabled` are always sent when set.

| Removed | Use |
|---|---|
| `UpdateNetwork`, `UpdateNetworkFields` | `PatchNetworkLAN`, `PatchNetworkVLAN`, `PatchNetworkWAN`, `PatchNetworkSiteVPN`, `PatchNetworkVPNClient`, `PatchNetworkUserVPN` |
| `UpdateDevicePortOverrides` | `PatchDevicePorts` |
| `UpdateDeviceRadioTable` | `PatchDeviceRadios` |
| `UpdateSetting`, `UpdateSettingFields` | `PatchSetting` |
| `UpdateSite` | `PatchSite` |
| `CreateDevice`, `DeleteDevice` | `AdoptDevice`, `ForgetDevice` |
| `NetworkEncodedFields`, `NetworkPurposes` | the fields of `LANCreate` and the other network create types |

`PatchSetting` replaces the struct you pass with the controller's reply. A field
the reply leaves out is nil.

`CreateX` does not tell nil from zero. A field that was always sent still goes
out as `false`, `0` or `""` when you leave it nil. A string or bool that was
left out when empty is still left out when you point it at `""` or `false`.

`CreateNetwork` refuses a network with no `Purpose`, and no longer sends the
`site_id` and `attr_` fields. `json.Marshal` of a `Network` writes the fields it
holds, not the body of a create; marshal `LANCreate` or another create type for
that. Those types have not changed.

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

`Measured.StoredOn` lists the branches where a written value was stored, and
`Measured.DeclaredOn` those whose class in the controller has the field. A
resource has one or the other.

`ClearWithEmpty` means that writing `""` cleared the field, also where the
field is a number. `ClearWithZero` means `0`, `false` or `[]`.

## New

- `LANPatch.Purpose` moves a network between corporate, guest and vlan-only.
- `PatchSite` changes a site's description, and reads the site if the answer lacks it.

## The client reports more failures

- A v1 answer with `meta.rc` `"error"` is an error even when its status is 200.
  Most calls used to return an empty result, or success for a delete.
- `New` fails when it cannot tell what kind of controller it reached. Set
  `Config.ControllerKind` to skip the check.
- A 404, 401 or 429 now also matches `*APIError`, which has the status, method,
  path and code. Test for `*NotFoundError`, `*LoginRequiredError` or
  `*RateLimitError` first if you handle both. `errors.Is` with `ErrNotFound` or
  `ErrLoginRequired` works too. A login that answers 404 matches only `*APIError`,
  with the login's path, so a failed login never looks like a missing object.
- `RC`, `Code` and `Message` of an `*APIError` hide every secret from the request,
  even inside a code. Test a code with `HasCode("api.err.MacUsed")`, which compares
  what the controller sent, not with those fields or the text of the error.
- `*NotFoundError` means that a list was read and lacks the object. After a 404
  for an object the client reads its list to find out, because a proxy without a
  route answers 404 too. Any other 404 is only an `*APIError` with `Status` 404:
  for a list, a create or a command, or for an object that is still listed. A
  WireGuard peer whose server was deleted is not found. `Do` still returns
  `*NotFoundError` for every 404, except after a redirect.
- An answer of `null` is an error when you asked for one object. It used to look
  like a deleted object. A list that is `null` is still empty, and a `null` inside
  a list is an error; it used to panic for most types.
- An object is not called missing while its list has an entry without the id,
  name, MAC address or key it is looked up by, which could be that object. The
  read returns an error instead.
- Blocking, unblocking, kicking or forgetting a client is `*NotFoundError` only
  when the site does not list the client. An answer that does not name that
  client, while the site lists it, matches `ErrOutcomeUnknown`.
- A create answered with no object matches `ErrOutcomeUnknown`. On the v2 API it
  used to return an empty object and no error, and on the v1 API `*NotFoundError`.
  An answer whose object has no id does too, except for `DpiApp` and
  `FirewallRule` on the release that `NotServed` lists for them. It answers their
  creates like that and stores nothing, which is `ErrCreateNotStored`.
- A patch that has to read an object and write all of it back is no longer sent
  again as it was, which could undo a change made meanwhile. If the controller
  refused it for its login or rate limit, the client reads again and reapplies the
  patch. If it may have been stored, as after a 5xx or a lost connection, the
  error matches `ErrOutcomeUnknown`: read the object before you repeat the patch.
  `DoFresh` gives a write to an endpoint the SDK does not model the same rules.
  Neither sends what it read before a login, or more than five seconds before the
  body was ready: after three such builds the write fails and nothing was sent.
  Two such writes of one client to the same path take turns, so neither loses the
  other's change. A write from another client or the UI can still come between.
- `CreateFirewallPolicy` and `PatchFirewallPolicy` refuse a source
  `matching_target` of `EXTERNAL_SOURCE`. On Network 10 and 11 one such policy
  makes the site's policy list answer 500, and no release is known to accept it.
- An empty site or id is an error. A delete or update without an id used to go to
  the whole collection.
- `CABundle` is refused with an `HTTPClient` whose transport sets `DialTLSContext`
  or `DialTLS`, as it is with `InsecureSkipVerify`: none of them would use it.
- One call waits at most two minutes between its attempts. A `Retry-After` beyond
  that returns the error at once, where the client used to sleep it out. A login
  has the same limit; it could wait fourteen minutes.
- A redirect to another scheme, host or port is an error, because the credentials
  would go along. If your controller redirects `http` to `https`, set `BaseURL` to
  the `https` address.
- A redirect of a write is never followed and matches `ErrOutcomeUnknown`. The
  answer of the page it led to used to count as the write's.
- An answer that is not JSON is an `*APIError` with the text in `Body`, whatever
  its status. A delete or a command answered with a login page used to succeed.
- A write that may have been carried out is no longer sent again. A `PUT` used to
  be, after a 5xx or a lost connection, and could undo a change someone made in
  between. Every write that fails like that now matches `ErrOutcomeUnknown`; the
  `*APIError` is still in it. Writes are repeated after a 429, after a connection
  that never opened and after a 401. A console that is starting answers 502 like a
  failing proxy, so a write sent then fails too.
- A write that succeeded matches `ErrOutcomeUnknown` too when the client has to
  read the object back and cannot. The cause is still in the error, so a read
  that finds no object matches both `ErrNotFound` and `ErrOutcomeUnknown`.
- `CreateFirewallZone` can match `ErrOutcomeUnknown` after a 404: Network 10
  stores the first zone of a site without the predefined ones all the same.
- A delete by id is still repeated, since that can only delete the same object. If
  it is refused after an attempt that may have worked, it matches
  `ErrOutcomeUnknown`.
  `DeleteBGPConfig` is not, nor is clearing a client's fingerprint override, nor
  a `DELETE` through `Do` whose path does not end in an id: there may be a new one
  by then.
- A 5xx is no longer retried when it carries an `api.err` code.

With a username and password, the client logs in again when its session ends. A
`POST` is repeated afterwards only when the 401 shows it was never handled.

The default `User-Agent` is `go-unifi`. Set `Config.UserAgent` to your own.

`json.Marshal` of a `Config` writes `[redacted]` for `APIKey` and `Password`, and
`BaseURL` without a user, a password or a query, so a `Config` saved that way
cannot be loaded again. Keep the credentials in a type of your own.
