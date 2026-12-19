package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	plugins "github.com/goharbormaster/harbormaster/pkg/plugins"
)

func TestSchemaHints(t *testing.T) {
	d := &DiscordBarrelman{}
	schema, err := d.GetSchema()
	if err != nil {
		t.Fatal(err)
	}
	if len(schema) == 0 {
		t.Fatal("schema is empty")
	}
	for _, f := range schema {
		if f.Hint == "" {
			t.Errorf("field %q has no Hint", f.Key)
		}
	}
}

func TestInitRequiresWebhookURL(t *testing.T) {
	d := &DiscordBarrelman{}
	if err := d.Init(map[string]string{}); err == nil {
		t.Fatal("Init without webhookURL must fail")
	}
	if err := d.Init(map[string]string{"webhookURL": "   "}); err == nil {
		t.Fatal("Init with a blank webhookURL must fail")
	}
}

func TestInitDefaultsUsername(t *testing.T) {
	d := &DiscordBarrelman{}
	if err := d.Init(map[string]string{"webhookURL": "https://discord.example/hook"}); err != nil {
		t.Fatal(err)
	}
	if d.username != "HarborMaster" {
		t.Fatalf("username = %q, want HarborMaster default", d.username)
	}
}

func TestNotifyPostsEmbed(t *testing.T) {
	var got discordPayload
	var gotContentType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Errorf("webhook body is not a Discord payload: %v", err)
		}
		w.WriteHeader(http.StatusNoContent) // Discord answers 204 on success
	}))
	defer srv.Close()

	d := &DiscordBarrelman{}
	if err := d.Init(map[string]string{"webhookURL": srv.URL, "username": "OpsBot"}); err != nil {
		t.Fatal(err)
	}
	err := d.Notify(plugins.Alert{
		Event:       "job.failed",
		Severity:    "critical",
		Title:       "Deploy failed",
		Body:        "boom",
		ClusterName: "prod",
		JobID:       "job-1",
		Error:       "timeout",
		Timestamp:   time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if got.Username != "OpsBot" {
		t.Errorf("username = %q, want OpsBot", got.Username)
	}
	if len(got.Embeds) != 1 {
		t.Fatalf("embeds = %d, want 1", len(got.Embeds))
	}
	e := got.Embeds[0]
	if e.Title != "Deploy failed" {
		t.Errorf("title = %q", e.Title)
	}
	if e.Description != "boom" {
		t.Errorf("description = %q", e.Description)
	}
	if e.Color != 0xEF4444 {
		t.Errorf("critical color = %#x, want red", e.Color)
	}
	if e.Timestamp != "2026-12-18T10:00:00Z" {
		t.Errorf("timestamp = %q", e.Timestamp)
	}
	fields := map[string]string{}
	for _, f := range e.Fields {
		fields[f.Name] = f.Value
	}
	if fields["Event"] != "job.failed" || fields["Cluster"] != "prod" || fields["Error"] != "timeout" {
		t.Errorf("fields = %+v", fields)
	}
}

func TestNotifyTruncatesOversizedBody(t *testing.T) {
	var got discordPayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	d := &DiscordBarrelman{}
	if err := d.Init(map[string]string{"webhookURL": srv.URL}); err != nil {
		t.Fatal(err)
	}
	if err := d.Notify(plugins.Alert{Event: "big", Body: strings.Repeat("x", 5000)}); err != nil {
		t.Fatal(err)
	}
	desc := []rune(got.Embeds[0].Description)
	if len(desc) > discordMaxDescription {
		t.Fatalf("description = %d runes, want <= %d", len(desc), discordMaxDescription)
	}
	if !strings.HasSuffix(string(desc), "…") {
		t.Fatalf("truncated description must end with an ellipsis")
	}
}

func TestNotifyHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad webhook", http.StatusBadRequest)
	}))
	defer srv.Close()

	d := &DiscordBarrelman{}
	if err := d.Init(map[string]string{"webhookURL": srv.URL}); err != nil {
		t.Fatal(err)
	}
	err := d.Notify(plugins.Alert{Event: "e"})
	if err == nil || !strings.Contains(err.Error(), "400") || !strings.Contains(err.Error(), "bad webhook") {
		t.Fatalf("err = %v, want status + body snippet", err)
	}
}

func TestSeverityColor(t *testing.T) {
	cases := map[string]int{
		"critical": 0xEF4444,
		"warning":  0xF59E0B,
		"info":     0x3B82F6,
		"":         0x3B82F6,
		"other":    0x3B82F6,
	}
	for sev, want := range cases {
		if got := severityColor(sev); got != want {
			t.Errorf("severityColor(%q) = %#x, want %#x", sev, got, want)
		}
	}
}
