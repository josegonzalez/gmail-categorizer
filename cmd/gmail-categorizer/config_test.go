package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/josegonzalez/gmail-categorizer/internal/config"
)

func generateConfig(t *testing.T, args ...string) (string, error) {
	t.Helper()

	var stdout, stderr bytes.Buffer
	cmd := newConfigCmd()
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(append([]string{"generate"}, args...))
	err := cmd.Execute()
	return stdout.String(), err
}

func loadGenerated(t *testing.T, content string) *config.Config {
	t.Helper()

	path := filepath.Join(t.TempDir(), "gmail-categorizer.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	cfg, err := config.Load(viper.New(), path)
	require.NoError(t, err)
	return cfg
}

func TestConfigGenerate_Defaults(t *testing.T) {
	out, err := generateConfig(t)
	require.NoError(t, err)

	assert.Equal(t, `imap:
  server: imap.gmail.com
  port: 993
  keychain: false
  timeout: 30s
  mailbox: INBOX
output:
  format: table
  sort_by: count
  sort_order: desc
  limit: 0
special:
  group_by_from:
    - admin@
    - hi@
    - email@
web:
  listen: 127.0.0.1:8080
`, out)
}

func TestConfigGenerate_AllFlags(t *testing.T) {
	out, err := generateConfig(t,
		"-u", "you@example.com",
		"-k",
		"-m", "[Gmail]/All Mail",
		"--server", "imap.example.com",
		"--port", "1993",
		"--timeout", "1m30s",
		"-f", "json",
		"-l", "20",
		"--sort-by", "address",
		"--sort-order", "asc",
		"--group-by-from", "support@,info@",
		"--group-by-from", "contact@",
		"--listen", "127.0.0.1:9000",
	)
	require.NoError(t, err)

	assert.Equal(t, &config.Config{
		IMAP: config.IMAPConfig{
			Server:   "imap.example.com",
			Port:     1993,
			Username: "you@example.com",
			Keychain: true,
			Timeout:  90 * time.Second,
			Mailbox:  "[Gmail]/All Mail",
		},
		Output: config.OutputConfig{
			Format:    "json",
			SortBy:    "address",
			SortOrder: "asc",
			Limit:     20,
		},
		Special: config.SpecialConfig{GroupByFrom: []string{"support@", "info@", "contact@"}},
		Web:     config.WebConfig{Listen: "127.0.0.1:9000"},
	}, loadGenerated(t, out))
}

func TestConfigGenerate_IgnoresEnvironment(t *testing.T) {
	t.Setenv("GMAIL_CATEGORIZER_IMAP_USERNAME", "env@example.com")
	t.Setenv("GMAIL_CATEGORIZER_IMAP_PASSWORD", "secret123")

	out, err := generateConfig(t)
	require.NoError(t, err)

	assert.NotContains(t, out, "env@example.com")
	assert.NotContains(t, out, "secret123")
}

func TestConfigGenerate_InvalidValues(t *testing.T) {
	for _, flag := range []string{"--format", "--sort-by", "--sort-order"} {
		t.Run(flag, func(t *testing.T) {
			out, err := generateConfig(t, flag, "bad")
			require.ErrorContains(t, err, "invalid")
			assert.NotContains(t, out, "imap:")
		})
	}
}
