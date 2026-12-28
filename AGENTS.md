# Agent guide

## Project

`go-bitbucket-cloud` is a Go client for the Bitbucket Cloud REST API.
The root package is `bitbucket`. See [README.md](README.md) for usage.

## Commands

Run from the repository root with the Go version required by `go.mod` or later.

| Task | Command |
| --- | --- |
| Build | `make build` |
| Lint | `make lint` |
| Full race tests | `make test` |
| Dependency and code scans | `make snyk` |
| Module scan | `make osv` |
| Release snapshot | `make release-snapshot` |

Tool prerequisites and CI details are in [Development](docs/development.md).

## Rules and task workflows

Read [Repository conventions](.agents/rules/repository.md) and the
[Change lifecycle](.agents/rules/lifecycle.md) before changes. For Go work, also
read [Code and security](.agents/rules/code.md). The rules live in
`.agents/rules/`; task workflows are indexed in [Project skills](.agents/skills/README.md).

- [Add an API method](.agents/skills/add-api-method/SKILL.md)
- [Diagnose Bitbucket API failures](.agents/skills/diagnose-bitbucket-api/SKILL.md)
- [Release the module](.agents/skills/release-module/SKILL.md)

`.claude/rules` and `.claude/skills` are compatibility symlinks to the canonical
`.agents` directories.
