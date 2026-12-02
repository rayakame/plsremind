package core

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DatabaseURL string
	PublicURL   string
	ListenAddr  string
	// ProxyHeader names the header a reverse proxy puts the client address in.
	ProxyHeader string
	SecretKey   [32]byte
	// MetricsAddr is where /metrics is served; empty means nowhere.
	MetricsAddr string
	// MaxOpenItems caps the open items of one user; zero means no cap.
	MaxOpenItems int
	// SetupToken, when set, has to come with the request that creates the first account.
	SetupToken string
	// DatabasePassword is empty unless it is kept apart from DatabaseURL.
	DatabasePassword string
}

// LoadConfig reads the configuration from PLSREMIND_* environment variables.
func LoadConfig() (Config, error) {
	cfg := Config{
		DatabaseURL: os.Getenv("PLSREMIND_DATABASE_URL"),
		PublicURL:   strings.TrimRight(os.Getenv("PLSREMIND_PUBLIC_URL"), "/"),
		ListenAddr:  os.Getenv("PLSREMIND_LISTEN_ADDR"),
		ProxyHeader: os.Getenv("PLSREMIND_PROXY_HEADER"),
		MetricsAddr: os.Getenv("PLSREMIND_METRICS_ADDR"),
	}
	setupToken, err := secret("PLSREMIND_SETUP_TOKEN")
	if err != nil {
		return Config{}, err
	}
	cfg.SetupToken = strings.TrimSpace(setupToken)
	if cfg.DatabasePassword, err = readSecretFile("PLSREMIND_DATABASE_PASSWORD_FILE"); err != nil {
		return Config{}, err
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = ":8080"
	}
	cfg.MaxOpenItems = 5000
	if v := strings.TrimSpace(os.Getenv("PLSREMIND_MAX_OPEN_ITEMS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return Config{}, errors.New("PLSREMIND_MAX_OPEN_ITEMS must be a whole number, 0 for no limit")
		}
		cfg.MaxOpenItems = n
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("PLSREMIND_DATABASE_URL is required")
	}
	u, err := url.Parse(cfg.PublicURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Config{}, errors.New("PLSREMIND_PUBLIC_URL must be an http or https URL")
	}
	encoded, err := secret("PLSREMIND_SECRET_KEY")
	if err != nil {
		return Config{}, err
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) != len(cfg.SecretKey) {
		return Config{}, fmt.Errorf("PLSREMIND_SECRET_KEY must be %d bytes, base64 encoded", len(cfg.SecretKey))
	}
	copy(cfg.SecretKey[:], key)
	return cfg, nil
}

func secret(name string) (string, error) {
	value := os.Getenv(name)
	if os.Getenv(name+"_FILE") == "" {
		return value, nil
	}
	// A stale value left next to the file would otherwise win or lose without anyone noticing.
	if value != "" {
		return "", fmt.Errorf("%s and %s_FILE are both set; keep one", name, name)
	}
	return readSecretFile(name + "_FILE")
}

func readSecretFile(name string) (string, error) {
	path := os.Getenv(name)
	if path == "" {
		return "", nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return strings.TrimRight(string(content), "\r\n"), nil
}
