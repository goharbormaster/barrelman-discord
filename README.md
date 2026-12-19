# HarborMaster barrelman: Discord

<a href="#contributors"><img src="https://img.shields.io/badge/all_contributors-0-orange.svg?style=flat-square" alt="All Contributors"></a>

A [HarborMaster](https://github.com/goharbormaster/harbormaster)
**barrelman** (alerting) plugin that delivers alerts to a Discord
channel through an incoming webhook. Each alert becomes one Discord
embed: title, rendered body, structured fields (event, severity,
cluster, domain, job, action, error) and a severity-colored sidebar
(red critical, amber warning, blue info).

Barrelmen are standalone RPC binaries implementing `plugins.Alerter`
from the public SDK (`pkg/plugins` in the main repository). Full
guide: [docs/barrelmen.md](https://github.com/goharbormaster/harbormaster/blob/main/docs/barrelmen.md).

## Connection fields

| Field | Required | What |
|---|---|---|
| Discord webhook URL | yes | Channel webhook (Edit Channel → Integrations → Webhooks → Copy Webhook URL). Treated as a secret - it embeds a token. |
| Display name | no | Message author name in Discord (default `HarborMaster`). |

## Usage

1. In Discord: **Edit Channel → Integrations → Webhooks → New
   Webhook → Copy Webhook URL**.
2. In HarborMaster: **Settings → Barrelmen**, add this barrelman,
   paste the URL and use **Send test alert**.
3. Add rules (events/severities) and optionally a message template.
   Domain and cluster scopes have their own editors - scopes never
   inherit, so each scope needs its own connection.

## Build

The binary file stem is the barrelman name:

```bash
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -o discord.hbp .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o discord.hbp .
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -o discord.hbp .
```

Install it into HarborMaster by uploading it in the **Barrelmen**
view, or from the CLI:

```bash
harbormaster barrelman install ./discord.hbp --name discord
```

## Development

```bash
go test ./...
go vet ./...
gofmt -l .   # must print nothing
```

`go.mod` requires a released HarborMaster SDK module. When you need
unreleased SDK changes, add a temporary `replace` to a sibling
`harbormaster` checkout and leave it uncommitted.

## Contract notes

- Scopes never inherit: global, domain and cluster barrelmen each
  carry their own connections, templates and rules. The plugin only
  ever sees one scope's `Init` config.
- The host renders a message template (if configured) into
  `alert.Body` before `Notify`; titles stay as generated.
- `Notify` failures never fail the underlying job - the host retries
  once and logs delivery failures with rule/target context.
- Log structured JSON to stderr in hclog shape (`@message`/`@level`).

Licensed under Apache-2.0.

## Contributors

<!-- ALL-CONTRIBUTORS-LIST:START - Do not remove or modify this section -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->
<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->

This project follows the [all-contributors](https://github.com/all-contributors/all-contributors) specification. Contributions of any kind welcome!
