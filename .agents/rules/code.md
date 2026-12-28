---
paths:
  - "**/*.go"
---

# Code

- Simplest working solution first: stdlib before a library, existing helpers
  before new ones, no interfaces or abstractions with a single user, no code
  "for later".
- Reuse a single `err` variable — no `writeErr`, `scanErr`. Keep
  `if err := ...; err != nil` as is.
- No global variables. Pass dependencies (logger, HTTP client, config) via
  struct fields or function parameters.
- Return errors to the caller. Leave logging and user interaction to applications.
- Use the shared Client for authentication, pacing and Bitbucket requests.
- Accept credentials from callers. Never log tokens, Authorization headers or
  full responses. Keep credentials out of URLs, errors and returned data.
- Split a package into files by responsibility; no large files.
- Comments explain why, not what. No commented-out code.
