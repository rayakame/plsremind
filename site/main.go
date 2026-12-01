// Command plsremind-site serves the product page of plsremind.com.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	if code, handled := command(os.Args, os.Getenv); handled {
		os.Exit(code)
	}
	if err := run(); err != nil {
		slog.Error("plsremind-site stopped", "err", err)
		os.Exit(1)
	}
}

func command(args []string, getenv func(string) string) (code int, handled bool) {
	if len(args) < 2 || args[1] != "health" {
		return 0, false
	}
	// The image has no shell or curl, so its healthcheck runs the binary itself.
	listen := getenv("PLSREMIND_SITE_LISTEN_ADDR")
	if listen == "" {
		listen = ":8080"
	}
	client := http.Client{Timeout: 3 * time.Second}
	response, err := client.Get(probeURL(listen))
	if err != nil {
		return 1, true
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return 1, true
	}
	return 0, true
}

func probeURL(listen string) string {
	host, port, err := net.SplitHostPort(strings.TrimSpace(listen))
	if err != nil {
		host, port = "", "8080"
	}
	switch host {
	case "", "0.0.0.0", "::":
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/healthz"
}

func run() error {
	cfg, err := LoadConfig(os.Getenv)
	if err != nil {
		return err
	}
	site, err := NewSite(cfg)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           site,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	failed := make(chan error, 1)
	go func() {
		slog.Info("plsremind-site listening", "addr", cfg.ListenAddr, "dashboard", cfg.DashboardURL, "discord", cfg.DiscordURL != "")
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
	}()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdown)
}
