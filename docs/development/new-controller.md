# Moving to a new controller release

Follow these steps to generate, measure and release go-unifi against a new
UniFi Network release. Where each field and fact comes from is described in
[where-facts-come-from.md](where-facts-come-from.md).

1. [unifi-containers](https://github.com/oddparts/unifi-containers)
   publishes the release's UniFi OS Server image,
   `unifi-os-server:<network>-uos<uos>`, and its `-seeded` variant (the one
   prerequisite outside this repo).
2. Dispatch the **capture** workflow with that image, on the branch the
   change should merge into:

   ```sh
   gh workflow run capture.yaml --ref <branch> \
     -f image=ghcr.io/oddparts/unifi-os-server:<network>-uos<uos>
   ```

   It captures the image, pins its seeded variant for the live tests,
   regenerates, pushes `schema-update-<network>-<branch>` and opens the pull
   request with an apidiff summary. Its measure jobs then record behaviour onto
   that branch, one commit each. A red measure job left its probes' facts
   unrecorded; fix the probe and dispatch again on that branch with
   `measure_only=true`. `schemas/MEASURED` lists the runs that finished on the
   captured artifact, and CI fails until all of them have. A run comes off the
   list when it starts, so a repeat that fails has to be made again. The workflow needs the
   `SCHEMA_UPDATE_TOKEN` secret.

   Asking again for an image that `main` or a pushed branch already captures
   does nothing. A second image of the same release is refused while the first
   one's branch exists.

   The same change from a machine with Docker and
   [unifi-emu-herder](https://github.com/oddparts/unifi-emu):

   ```sh
   export GO_UNIFI_CONTENT_STORE=<store> UNIFI_TEST_HERDER_BIN=<herder>
   go run ./cmd/schema-capture -complete -body pr.md \
     -image ghcr.io/oddparts/unifi-os-server:<network>-uos<uos>
   ```

3. The **integration** suite and the drift probe
   (`go test -tags integration ./cmd/fields -run TestIntegrationV2Drift`)
   run against the new controller on the schema PR. A drift-probe failure
   is a field the controller writes that its DTO classes, as read, do not
   declare: a gap in `cmd/fields/v2classes.go`, not a field to type in.
4. The capture records behaviour on the captured release only. If the floor
   release or its harnesses changed, re-record those with the integration
   workflow (`record=true`), and for UniFi OS ownership pins run
   `TestIntegrationPreferenceOwnership` on the `uos` harness.
5. Merge, then tag the release commit by hand: the next minor, or a /v2
   major if apidiff found a break that cannot ship as a documented minor.
   Nothing tags automatically.

Every step is reproducible from public inputs: the same capture,
integration, and rebuild commands run from a laptop with nothing but this
repository, Docker, and the published images.
