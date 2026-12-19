package main

import plugins "github.com/goharbormaster/harbormaster/pkg/plugins"

// Connection fields rendered by the host UI in every scope editor
// (Settings → Barrelmen, domain detail, cluster Barrelmen tab).
// Values arrive in Init keyed by schema key.
var ConnectionSchema = []plugins.ConnFieldSchema{
	{
		Key:         "webhookURL",
		Label:       "Discord webhook URL",
		Type:        "password",
		Placeholder: "https://discord.com/api/webhooks/<id>/<token>",
		Hint:        "Incoming webhook URL from the Discord channel settings (Edit Channel → Integrations → Webhooks → Copy Webhook URL). It embeds a token, so treat it as a secret.",
		Required:    true,
	},
	{
		Key:     "username",
		Label:   "Display name",
		Type:    "text",
		Default: "HarborMaster",
		Hint:    "Name Discord shows as the message author. Defaults to HarborMaster.",
	},
}
