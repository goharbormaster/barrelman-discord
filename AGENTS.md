# AGENTS.md — HarborMaster barrelman: Discord

Guidance for AI assistants and maintainers working in this repository
(`goharbormaster/barrelman-discord`, a HarborMaster barrelman plugin).

## Layout

- `main.go` — plugin entry point (go-plugin serve, protocol 1
  handshake) and the `GetSchema` method.
- `discord.go` / `schema.go` — the Discord delivery implementation
  (webhook POST, embed rendering, truncation) and its connection
  fields.
- `discord_test.go` — fake Discord webhook server tests.
- `.github/workflows/` — CI (vet, race tests, cross-builds incl.
  windows/arm64) and `release.yml` (tagged releases only).

## Build and test

```bash
go vet ./...
go test ./...
gofmt -l .              # must print nothing
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -o /tmp/discord-windows-arm64.hbp .
```

`go.mod` requires the released SDK module. For local development against
an unreleased SDK, add a temporary `replace` to a sibling
`harbormaster` checkout and leave it uncommitted; CI rewrites it against
a fresh SDK checkout.

## Rules

- Protocol 1 (`HARBORMASTER_PLUGIN` / `HARBORMASTER_v1`) is additive
  only — never break older HarborMaster binaries.
- Every schema field needs a `Hint` (locales map is optional; the
  English hint is the fallback).
- Secrets are write-only: never log the webhook URL, its token, or
  other credential values. Error messages must not echo them.
- Respect Discord limits when rendering embeds (title 256,
  description 4096, field value 1024, 25 fields) - truncate, never
  send an oversized payload.
- Commits: one-line subjects. Releases: annotated `vX.Y.Z` tags from
  `main`; tags are immutable once pushed — fix forward with a patch
  tag.
- **No force-pushes** (branches or tags) without explicit maintainer
  instruction. Docs/CI-only pushes may use `[skip ci]` in the subject.
- CI checkouts initialize SHA-256 repos
  (`GIT_DEFAULT_HASH`/`GIT_DEFAULT_OBJECT_FORMAT` + pre-checkout
  `git config`); keep new workflows consistent with that pattern.
