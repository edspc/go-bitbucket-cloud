# go-bitbucket-cloud

Go client for the Bitbucket Cloud REST API with OAuth 2.0 and API token
authentication, pagination, request pacing and opt-in batch retries.

## Install

Use the Go version in [go.mod](go.mod) or later.

```sh
go get github.com/edspc/go-bitbucket-cloud@latest
```

## Usage

The package name is `bitbucket`. This example looks up the current user's UUID
with an API token that has permission to read the account.

```go
package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/edspc/go-bitbucket-cloud"
)

func main() {
    client := bitbucket.New(&http.Client{Timeout: 30 * time.Second}, bitbucket.Config{
        Workspace: os.Getenv("BITBUCKET_WORKSPACE"),
        Email: os.Getenv("BITBUCKET_EMAIL"),
        Token: os.Getenv("BITBUCKET_API_TOKEN"),
        RequestInterval: 50 * time.Millisecond,
    })
    id, err := client.UserUUID(context.Background(), "me")
    if err != nil {
        log.Fatal(err)
    }
    log.Print(id)
}
```

For OAuth client credentials, set `OAuthClientID` and `OAuthClientSecret`
instead of `Email` and `Token`. Pass a non-nil HTTP client and reuse the
Bitbucket client to share request pacing and cached OAuth tokens.
Use `bitbucket.WithBatchRateLimitRetries(ctx)` to opt into bounded retries
for batch reads after HTTP 429 responses.

## Documentation

- [Package reference](https://pkg.go.dev/github.com/edspc/go-bitbucket-cloud)
- [Development](docs/development.md)
- [Releases](docs/releases.md)
- [Bitbucket Cloud REST API](https://developer.atlassian.com/cloud/bitbucket/rest/intro/)
