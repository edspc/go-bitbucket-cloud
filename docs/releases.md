# Releases

Run [Release](../.github/workflows/release.yml) on the intended branch.
Choose patch, minor or major. The initial VERSION is 0.0.0, so a minor
bump creates v0.1.0.
A major version of 2 or higher requires the corresponding /vN module path.

The workflow runs Security, raises VERSION with the pinned bump action,
checks for conflicts and runs the race tests. It pushes the version commit
and annotated tag atomically. GoReleaser publishes GitHub release notes.
Go resolves the module from the tag. GitHub provides source downloads.

If publication fails after the tag was pushed, run Release on that tag.
The retry verifies VERSION, runs security checks and tests again and refuses
to overwrite a published release. Never move a published module tag.

Use GoReleaser v2.18.3 and `make release-snapshot` for local verification.
[Release check](../.github/workflows/release-check.yml) tests the snapshot
and version bump on pull requests affecting the release configuration.
