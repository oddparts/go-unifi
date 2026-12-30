# Release notes

`<tag>.md` here is the hand-written part of that release's notes. The release
workflow puts it at the top of the GitHub release, above the generated API,
wire and validator diffs, so it must be merged before the release is cut.

A release that breaks the Go API cannot publish without one. The diffs list
what moved; the note says why, and what a caller should do instead.

Write for someone upgrading: what changed, why, and what to do about it.

## Cutting a release

Run the `cut release` workflow from main, with the version and the full sha of
a commit on main. It tags that commit only if the newest result of each of
these passed on it: `generate`, `Lint`, `Test`, `yamllint` and a full run of
`integration.yaml`. A dispatch with `record` set or a narrowed `run` pattern is
not a full run. It lists whatever is missing.

The integration suite takes hours and runs nightly on main. Release the commit
last night's run tested, or dispatch `integration.yaml` while the commit is
the tip of a branch and wait for it. A run still in progress counts as not
passed.

The release workflow refuses any tag that was not cut this way, so do not tag
by hand. It also asks the publishing server for the newest push or dispatched run
of `ci.yaml` on the commit, waits for one still in progress, and refuses unless it
passed. If it failed there, run `ci.yaml` on the tag, then dispatch the release. Tags never move: fix a bad release with the next patch release.
