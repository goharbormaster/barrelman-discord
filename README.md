# Discord Barrelman

<a href="#contributors"><img src="https://img.shields.io/badge/all_contributors-0-orange.svg?style=flat-square" alt="All Contributors"></a>

Delivers each alert to a Discord channel through an incoming webhook, rendered as one rich embed: the alert title, the rendered body, and structured fields (event, severity, cluster, domain, job, action, error) with a severity-colored sidebar — red for critical, amber for warning, blue for info.

Text is truncated to Discord's embed limits (title 256, description 4096, field value 1024, 25 fields), so a large alert never makes Discord reject the payload.

## Installation via HarborMaster CLI

Install this barrelman into HarborMaster from its GitHub release
(SHA-256-verified) with one command:

```bash
harbormaster barrelman install goharbormaster/barrelman-discord
```

Requires the `barrelmen:manage` permission on the HarborMaster server.
Afterwards the barrelman appears in the Barrelmen view — configure its
connection and routing in Settings → Barrelmen (global scope), a domain's
detail view, or a cluster's Barrelmen tab. Building from source is covered
below.

## Connection fields

| Field | Required | Default | Description |
|---|---|---|---|
| `webhookURL` | yes | — | Discord incoming webhook URL (channel settings → Integrations → Webhooks). Stored write-only — it embeds a token. |
| `username` | no | `HarborMaster` | Display name Discord shows as the message author |

## Setup

1. In Discord: **Edit Channel → Integrations → Webhooks → New Webhook →
   Copy Webhook URL**.
2. In HarborMaster, add this barrelman to a scope (Settings → Barrelmen for
   the global scope, a domain detail, or a cluster's Barrelmen tab), paste
   the URL, add a routing rule targeting `discord`, and use the editor's
   **Send test alert** button to verify delivery (a non-2xx response is
   reported as a delivery failure).

## Example rule

```json
{
  "name": "all-prod-events",
  "events": ["job.*"],
  "domains": ["prod"],
  "targets": ["discord"]
}
```

## Binary

Built by `cmd/tools/buildplugins` into `plugins/barrelmen/<os>/<arch>/discord.hbp` (+ this README as `discord.md`) like every plugin, or upload the binary in the Barrelmen view / `harbormaster barrelman install`.

## Notes

- **Scopes are unique:** each scope (global/domain/cluster) configures its own webhook. Settings never inherit between scopes.
- **Message templates:** the reserved `template` connection key (same editor) replaces the alert `body` with a Go `text/template` rendering over the alert fields (`.Title`, `.Severity`, `.Domain`, `.Labels.scope`, …) — see the [Barrelmen documentation](../../../docs/barrelmen.md#message-templates). The rest of the embed is unchanged.
- Requests time out after 15s; the host retries a failed delivery once.
- The webhook URL is stored write-only (redacted in API responses).

## Contributors

<!-- ALL-CONTRIBUTORS-LIST:START - Do not remove or modify this section -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->
<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->

This project follows the [all-contributors](https://github.com/all-contributors/all-contributors) specification. Contributions of any kind welcome!
