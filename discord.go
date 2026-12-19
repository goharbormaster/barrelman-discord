package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	plugins "github.com/goharbormaster/harbormaster/pkg/plugins"
)

// DiscordBarrelman delivers alerts to a Discord channel through an
// incoming webhook, rendering each alert as one embed (severity
// colors the sidebar, structured alert fields become embed fields).
type DiscordBarrelman struct {
	webhookURL string
	username   string
	client     *http.Client
}

// Discord embed/message limits.
// https://discord.com/developers/docs/resources/message#embed-object-embed-limits
const (
	discordMaxTitle       = 256
	discordMaxDescription = 4096
	discordMaxFieldValue  = 1024
	discordMaxFields      = 25
	discordMaxUsername    = 80
)

type discordEmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

type discordEmbed struct {
	Title       string              `json:"title,omitempty"`
	Description string              `json:"description,omitempty"`
	Color       int                 `json:"color,omitempty"`
	Fields      []discordEmbedField `json:"fields,omitempty"`
	Timestamp   string              `json:"timestamp,omitempty"`
}

type discordPayload struct {
	Username string         `json:"username,omitempty"`
	Embeds   []discordEmbed `json:"embeds"`
}

func (d *DiscordBarrelman) Init(config map[string]string) error {
	d.webhookURL = strings.TrimSpace(config["webhookURL"])
	if d.webhookURL == "" {
		return fmt.Errorf("discord barrelman: webhook URL is required")
	}
	d.username = strings.TrimSpace(config["username"])
	if d.username == "" {
		d.username = "HarborMaster"
	}
	d.client = &http.Client{Timeout: 15 * time.Second}
	return nil
}

func (d *DiscordBarrelman) Notify(alert plugins.Alert) error {
	if d.webhookURL == "" {
		return fmt.Errorf("discord barrelman: webhook URL is required")
	}
	body, err := json.Marshal(discordPayload{
		Username: truncate(d.username, discordMaxUsername),
		Embeds:   []discordEmbed{embedForAlert(alert)},
	})
	if err != nil {
		return fmt.Errorf("discord barrelman: marshal payload: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("discord barrelman: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("discord barrelman: deliver alert: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("discord barrelman: webhook returned %s: %s", resp.Status, strings.TrimSpace(string(snippet)))
	}
	slog.Info("alert delivered", "channel", "discord", "event", alert.Event, "severity", alert.Severity, "title", alert.Title)
	return nil
}

// embedForAlert renders one alert as a Discord embed, respecting the
// per-field limits so Discord never rejects the payload.
func embedForAlert(alert plugins.Alert) discordEmbed {
	title := strings.TrimSpace(alert.Title)
	if title == "" {
		title = alert.Event
	}
	ts := alert.Timestamp
	if ts.IsZero() {
		ts = time.Now()
	}
	embed := discordEmbed{
		Title:       truncate(title, discordMaxTitle),
		Description: truncate(alert.Body, discordMaxDescription),
		Color:       severityColor(alert.Severity),
		Timestamp:   ts.UTC().Format(time.RFC3339),
	}
	addField := func(name, value string) {
		value = strings.TrimSpace(value)
		if value == "" || len(embed.Fields) >= discordMaxFields {
			return
		}
		embed.Fields = append(embed.Fields, discordEmbedField{
			Name:   name,
			Value:  truncate(value, discordMaxFieldValue),
			Inline: true,
		})
	}
	addField("Event", alert.Event)
	addField("Severity", alert.Severity)
	if alert.ClusterName != "" {
		addField("Cluster", alert.ClusterName)
	} else {
		addField("Cluster", alert.ClusterID)
	}
	addField("Domain", alert.Domain)
	addField("Job", alert.JobID)
	addField("Action", alert.Action)
	addField("Error", alert.Error)
	return embed
}

// severityColor maps an alert severity to the embed sidebar color.
func severityColor(severity string) int {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "critical":
		return 0xEF4444 // red
	case "warning":
		return 0xF59E0B // amber
	default:
		return 0x3B82F6 // blue (info)
	}
}

// truncate shortens s to at most max runes, appending an ellipsis when cut.
func truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max == 1 {
		return string(r[:1])
	}
	return string(r[:max-1]) + "…"
}
