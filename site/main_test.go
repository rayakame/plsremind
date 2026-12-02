package main

import (
	"net"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthCommandAsksTheRunningSite(t *testing.T) {
	server := httptest.NewServer(newSite(t, Config{}))
	defer server.Close()
	addr := strings.TrimPrefix(server.URL, "http://")
	code, handled := command([]string{"plsremind-site", "health"}, env(map[string]string{"PLSREMIND_SITE_LISTEN_ADDR": addr}))
	if !handled || code != 0 {
		t.Errorf("handled %v, code %d against a running site", handled, code)
	}
}

func TestHealthCommandFailsWithoutASite(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	listener.Close()
	code, handled := command([]string{"plsremind-site", "health"}, env(map[string]string{"PLSREMIND_SITE_LISTEN_ADDR": addr}))
	if !handled || code != 1 {
		t.Errorf("handled %v, code %d with nothing listening", handled, code)
	}
}

func TestHealthCommandReachesAnAddressWithoutHost(t *testing.T) {
	if got := probeURL(":8080"); got != "http://127.0.0.1:8080/healthz" {
		t.Errorf("probe %q", got)
	}
	if got := probeURL("0.0.0.0:9000"); got != "http://127.0.0.1:9000/healthz" {
		t.Errorf("probe %q", got)
	}
	if got := probeURL("[::]:9000"); got != "http://127.0.0.1:9000/healthz" {
		t.Errorf("probe %q", got)
	}
}

func TestHealthCommandAsksAnAddressOfItsOwnThere(t *testing.T) {
	if got := probeURL("[::1]:8080"); got != "http://[::1]:8080/healthz" {
		t.Errorf("probe %q", got)
	}
	if got := probeURL(" 192.168.1.5:9000 "); got != "http://192.168.1.5:9000/healthz" {
		t.Errorf("probe %q", got)
	}
}

func TestNoCommandRunsTheSite(t *testing.T) {
	if _, handled := command([]string{"plsremind-site"}, env(nil)); handled {
		t.Error("no argument was taken for a command")
	}
}
