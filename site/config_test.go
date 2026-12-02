package main

import (
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestConfigDefaults(t *testing.T) {
	cfg, err := LoadConfig(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != ":8080" {
		t.Errorf("listen address %q, want :8080", cfg.ListenAddr)
	}
	if cfg.DashboardURL != "https://app.plsremind.com" {
		t.Errorf("dashboard %q, want https://app.plsremind.com", cfg.DashboardURL)
	}
	if cfg.DiscordURL != "" {
		t.Errorf("discord %q, want none", cfg.DiscordURL)
	}
}

func TestConfigReadsTheLinks(t *testing.T) {
	cfg, err := LoadConfig(env(map[string]string{
		"PLSREMIND_SITE_LISTEN_ADDR":   "127.0.0.1:9000",
		"PLSREMIND_SITE_DASHBOARD_URL": "https://dash.example.com/",
		"PLSREMIND_SITE_DISCORD_URL":   " https://discord.gg/example ",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:9000" {
		t.Errorf("listen address %q", cfg.ListenAddr)
	}
	if cfg.DashboardURL != "https://dash.example.com/" {
		t.Errorf("dashboard %q", cfg.DashboardURL)
	}
	if cfg.DiscordURL != "https://discord.gg/example" {
		t.Errorf("discord %q, want it trimmed", cfg.DiscordURL)
	}
}

func TestConfigRefusesLinksThatAreNotWebAddresses(t *testing.T) {
	for _, bad := range []string{"javascript:alert(1)", "discord.gg/example", "ftp://example.com", "https://", "//example.com"} {
		for _, key := range []string{"PLSREMIND_SITE_DASHBOARD_URL", "PLSREMIND_SITE_DISCORD_URL"} {
			_, err := LoadConfig(env(map[string]string{key: bad}))
			if err == nil {
				t.Errorf("%s=%q was accepted", key, bad)
				continue
			}
			if !strings.Contains(err.Error(), key) {
				t.Errorf("error %q does not name %s", err, key)
			}
		}
	}
}
