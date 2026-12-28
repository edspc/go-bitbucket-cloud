# Development

Use the Go version in [go.mod](../go.mod) or later. Run `make build` from the
repository root. Before a commit follow the [change lifecycle](../.agents/rules/lifecycle.md).

| Command | Check |
| --- | --- |
| `make lint` | golangci-lint v2.14.0 |
| `make test` | All tests with the race detector and offline HTTP fixtures |
| `make snyk` | Snyk dependencies and code |
| `make osv` | OSV-Scanner v2.6.0 with Go call analysis disabled |

Install the tools on PATH and authenticate Snyk with `snyk auth` or
`SNYK_TOKEN`. Enable Snyk Code for the organization. GitHub Actions needs
the repository or organization secret `SNYK_TOKEN`.

CI runs lint and tests on pushes to main and pull requests. The test matrix
covers Linux and macOS on Intel and Apple Silicon. Security runs separately
and also gates [releases](releases.md). OSV checks all module dependencies.
Applications should scan their final binaries for Go runtime vulnerabilities.
