---
name: diagnose-bitbucket-api
description: Diagnose Bitbucket API authentication, access policy, rate limits, or pagination failures without exposing credentials.
---

# Diagnose a Bitbucket API failure

Read [Code and security](../../rules/code.md) and [Development](../../../docs/development.md).

1. Identify the method, workspace, repository and HTTP status. Redact sensitive
   data and never dump the environment or full response.
2. Distinguish input validation and project checks from upstream failures.
3. For 401/403, check the endpoint's supported authentication and documented scopes
   against the configured credential type. Existing repository-read access does
   not prove that a different endpoint supports that credential or permission.
4. For 429, preserve retry guidance from the shared client.
   Respect request pacing, retry limits and cancellation.
5. For pagination problems, inspect the contract of that endpoint. Numbered pages
   and opaque cursors are different; preserve required query/filter consistency,
   and keep the configured workspace and allowed scope on every page.
6. Reproduce the failure with an offline HTTP fixture. Follow the
   [Change lifecycle](../../rules/lifecycle.md).
