package config_test

import (
	"errors"
	"testing"

	"github.com/maksflex/mcp/internal/config"
)

const fakeToken = "mfx_at_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

// Covers: AGENT-13
func TestConfig_NoTokenIsAnError(t *testing.T) {
	_, err := config.Load(env(nil))
	if !errors.Is(err, config.ErrNoToken) {
		t.Errorf("err = %v, want ErrNoToken", err)
	}
}

// Covers: AGENT-13
func TestConfig_DefaultURL(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{config.EnvToken: " " + fakeToken + "\n"}))
	if err != nil || cfg.APIURL != "https://app.maksflex.com" || cfg.Token != fakeToken {
		t.Errorf("cfg = %+v, err = %v", cfg, err)
	}
}

// Covers: AGENT-13
func TestConfig_URLRules(t *testing.T) {
	cases := map[string]bool{
		"https://example.com":        true,
		"https://example.com/":       true,
		"http://localhost:8080":      true,
		"http://127.0.0.1:8080":      true,
		"http://[::1]:8080":          true,
		"http://example.com":         false,
		"http://localhost.evil.test": false,
		"ftp://localhost":            false,
		"localhost:8080":             false,
		"https://user:pw@host.test":  false,
		"not a url":                  false,
		"HTTP://LOCALHOST:8080":      true,
		"http://localhost.:8080":     false,
		"http://127.0.0.1.evil.test": false,
		"http://[::ffff:127.0.0.1]":  false,
		"http://user@localhost":      false,
		"https://:8080":              false,
		"https://example.com?a=1":    false,
		"https://example.com?":       false,
		"https://example.com#top":    false,
	}
	for raw, ok := range cases {
		_, err := config.Load(env(map[string]string{config.EnvToken: fakeToken, config.EnvAPIURL: raw}))
		if (err == nil) != ok {
			t.Errorf("%q: err = %v, want ok = %v", raw, err, ok)
		}
	}
}

func TestConfig_ExitCodeIs2(t *testing.T) {
	if config.ExitCodeConfig != 2 {
		t.Errorf("ExitCodeConfig = %d, want 2", config.ExitCodeConfig)
	}
}

// Covers: AGENT-13
func TestConfig_TrailingSlashIsRemoved(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{config.EnvToken: fakeToken, config.EnvAPIURL: "https://example.com/"}))
	if err != nil || cfg.APIURL != "https://example.com" {
		t.Errorf("cfg = %+v, err = %v", cfg, err)
	}
}
