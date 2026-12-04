package main

import (
	"fmt"
	"net/url"
	"strings"
)

type Config struct {
	ListenAddr   string
	DashboardURL string
	// DiscordURL is the support server's invite; without one the page shows no Discord link.
	DiscordURL string
}

func LoadConfig(getenv func(string) string) (Config, error) {
	cfg := Config{
		ListenAddr:   strings.TrimSpace(getenv("PLSREMIND_SITE_LISTEN_ADDR")),
		DashboardURL: strings.TrimSpace(getenv("PLSREMIND_SITE_DASHBOARD_URL")),
		DiscordURL:   strings.TrimSpace(getenv("PLSREMIND_SITE_DISCORD_URL")),
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = ":8080"
	}
	if cfg.DashboardURL == "" {
		cfg.DashboardURL = "https://app.plsremind.com"
	}
	if err := webAddress("PLSREMIND_SITE_DASHBOARD_URL", cfg.DashboardURL); err != nil {
		return Config{}, err
	}
	if cfg.DiscordURL != "" {
		if err := webAddress("PLSREMIND_SITE_DISCORD_URL", cfg.DiscordURL); err != nil {
			return Config{}, err
		}
	}
	return cfg, nil
}

func webAddress(name, value string) error {
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return fmt.Errorf("%s must be an http or https address, not %q", name, value)
	}
	return nil
}

// DashboardHost is the dashboard's host name, as the privacy policy names it.
func (c Config) DashboardHost() string {
	parsed, err := url.Parse(c.DashboardURL)
	if err != nil {
		return c.DashboardURL
	}
	return parsed.Host
}
