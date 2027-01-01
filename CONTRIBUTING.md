# Contributing

## Development setup

- [mise](https://mise.jdx.dev/) provides the entire toolchain (Go, linters, terraform,
  goreleaser, fnox) — run `mise install` after cloning.
- `mise run ci:build`, `mise run ci:lint`, `mise run ci:docs` build, lint, and regenerate docs.

## Running the tests

Unit tests need no credentials and never touch the live API:

```sh
mise run ci:test-unit
```

The pre-push hook runs exactly this, so pushing never hits the live
Forward Email account.

Acceptance tests hit the real Forward Email API and need an API key
(`FORWARDEMAIL_API_KEY`). Either export it in your shell:

```sh
FORWARDEMAIL_API_KEY=... mise run ci:test
```

or create a personal `fnox.local.toml` (git-ignored) that pulls it from your own
secret manager. For example, with Bitwarden Secrets Manager:

```toml
[providers.bws]
type = "bitwarden-sm"
project_id = "<your project id>"

[secrets]
FORWARDEMAIL_API_KEY = { provider = "bws", value = "<secret key name>" }
```

Any [fnox provider](https://fnox.jdx.dev/providers/overview) works (age, 1Password,
OS keychain, ...). Without a key the tests skip.

`mise run ci:test` runs the acceptance suite and then the resource sweepers
(**warning: the sweepers destroy resources**), so run it deliberately, not from
a hook. Acceptance tests also run in CI, but only in the release workflow when
publishing a new version — never on pull requests or pushes to `main`.

Please defer to the [GitHub Contributing document](https://github.com/github/.github/blob/master/CONTRIBUTING.md)
for everything else.
