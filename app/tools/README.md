# Tools

Go programs run at dev and build time, never shipped (those live in `cmd/`).

| Tool | What it does | Run with |
| --- | --- | --- |
| `dev-seed` | two users sharing a household, with example data | `task seed` |
| `generate-locales-keys` | Go keys from the locale yaml files | `go generate ./tools/...` |
| `generate-locales-languages` | the language list from the same files | `go generate ./tools/...` |
| `vapid-keys` | prints a new key pair for web push | `go run ./tools/vapid-keys` |
| `vendor-assets` | downloads the files pinned in `web/assets/vendor.json` | `task vendor` |

`task seed` is for development only and needs a database the server has
already migrated.

Each tool is kept self-contained, so some code is repeated between them on
purpose.
