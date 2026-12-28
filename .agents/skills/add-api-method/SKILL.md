---
name: add-api-method
description: Add or extend a typed Bitbucket Cloud REST API method and its offline tests.
---

# Add an API method

Read [Code and security](../../rules/code.md) and [Change lifecycle](../../rules/lifecycle.md).

1. Check the endpoint, scopes, documented request fields and pagination.
2. Implement the method on Client. Pass context through every request and
   reuse the shared authentication, path validation and error handling.
3. Preserve repository identity and project checks across pages and retries.
4. Test requests, responses, failures and sensitive data handling with offline
   fixtures. Document exported behavior and run all checks.
