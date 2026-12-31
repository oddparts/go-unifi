# Contributing

Open a pull request and a maintainer will review and merge it. Read
[Where go-unifi's facts come from](docs/development/where-facts-come-from.md)
first: it says where every field and behaviour fact comes from, and what may
be written by hand.

## Generating

Generation reads the locked controller artifacts, which are not
redistributed, so a maintainer regenerates. If your change moves a generator
input, open the pull request without the regenerated files.
[Where go-unifi's facts come from](docs/development/where-facts-come-from.md#regenerating)
has the commands.

## Testing

The repository holds three Go modules: the SDK at the root, the generators in
`cmd` and the live tests in `integration`. The root requires nothing, so that
importing the SDK adds no dependencies. `go.work` joins them for local work.
`./...` stops at a module boundary, so run it in each:

```sh
for m in . cmd integration; do (cd "$m" && go test ./...) || break; done
```

Those are the unit and schema tests. They need no controller or Docker. The ones
that read the extracted definitions skip until `go generate` has run, and some
live tests need the definitions too.

`go test -tags integration ./...`, in `integration` or `cmd`, boots a real controller:
[testkit](https://github.com/oddparts/unifi-containers/tree/main/testkit) starts
a disposable simulation-mode controller from the published
`ghcr.io/oddparts/unifi-network` image, pinned in `integration/livetest`. The drift probe in
`cmd/fields` compares the v2 definitions read from the controller's classes
with the live API. Set
`UNIFI_TEST_URL` to reuse an existing controller, or `UNIFI_TEST_IMAGE` to pin a
build. Emulated devices need the external herder binary: point
`UNIFI_TEST_HERDER_BIN` at a release of
[unifi-emu](https://github.com/oddparts/unifi-emu) (its install-herder
action does this in CI). Without it the suite runs controller-only. CI runs
this gate on every schema change.

## Commits

Commit subjects take an area prefix and an imperative verb
(`unifi: record the BGP gate`), with a body that says why. A commit that
changes generator inputs carries its regenerated output, so every commit
builds and generates cleanly on its own.
