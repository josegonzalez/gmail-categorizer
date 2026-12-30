package config

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetDefaults(t *testing.T) {
	v := viper.New()
	SetDefaults(v)

	assert.Equal(t, "imap.gmail.com", v.GetString("imap.server"))
	assert.Equal(t, 993, v.GetInt("imap.port"))
	assert.Equal(t, "INBOX", v.GetString("imap.mailbox"))
	assert.Equal(t, "table", v.GetString("output.format"))
	assert.Equal(t, "count", v.GetString("output.sort_by"))
	assert.Equal(t, "desc", v.GetString("output.sort_order"))
	assert.Equal(t, 0, v.GetInt("output.limit"))
	assert.Equal(t, []string{"admin@", "hi@", "email@"}, v.GetStringSlice("special.group_by_from"))
}

func TestLoad_Defaults(t *testing.T) {
	v := viper.New()
	cfg, err := Load(v, "")

	require.NoError(t, err)
	assert.Equal(t, "imap.gmail.com", cfg.IMAP.Server)
	assert.Equal(t, 993, cfg.IMAP.Port)
	assert.Equal(t, "INBOX", cfg.IMAP.Mailbox)
	assert.Equal(t, FormatTable, cfg.Output.Format)
	assert.Equal(t, SortByCount, cfg.Output.SortBy)
	assert.Equal(t, SortDesc, cfg.Output.SortOrder)
	assert.Equal(t, DefaultWebListen, cfg.Web.Listen)
}

func TestLoad_WebListenEnvOverride(t *testing.T) {
	t.Setenv("GMAIL_CATEGORIZER_WEB_LISTEN", "127.0.0.1:9090")

	v := viper.New()
	cfg, err := Load(v, "")

	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1:9090", cfg.Web.Listen)
}

func TestLoad_EnvOverrides(t *testing.T) {
	// Set environment variables
	t.Setenv("GMAIL_CATEGORIZER_IMAP_USERNAME", "test@gmail.com")
	t.Setenv("GMAIL_CATEGORIZER_IMAP_PASSWORD", "secret123")
	t.Setenv("GMAIL_CATEGORIZER_OUTPUT_FORMAT", "json")

	v := viper.New()
	cfg, err := Load(v, "")

	require.NoError(t, err)
	assert.Equal(t, "test@gmail.com", cfg.IMAP.Username)
	assert.Equal(t, "secret123", cfg.IMAP.Password)
	assert.Equal(t, "json", cfg.Output.Format)
}

func TestLoad_KeychainEnvOverride(t *testing.T) {
	t.Setenv("GMAIL_CATEGORIZER_IMAP_KEYCHAIN", "true")

	cfg, err := Load(viper.New(), "")

	require.NoError(t, err)
	assert.True(t, cfg.IMAP.Keychain)
}

func TestLoad_ConfigFile(t *testing.T) {
	// Create temporary config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "gmail-categorizer.yaml")

	configContent := `
imap:
  server: custom.imap.com
  port: 995
  username: config@example.com
  mailbox: "All Mail"
output:
  format: csv
  sort_by: address
  limit: 50
special:
  group_by_from:
    - support@
    - info@
web:
  listen: 127.0.0.1:3000
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	v := viper.New()
	cfg, err := Load(v, configPath)

	require.NoError(t, err)
	assert.Equal(t, "custom.imap.com", cfg.IMAP.Server)
	assert.Equal(t, 995, cfg.IMAP.Port)
	assert.Equal(t, "config@example.com", cfg.IMAP.Username)
	assert.Equal(t, "All Mail", cfg.IMAP.Mailbox)
	assert.Equal(t, "csv", cfg.Output.Format)
	assert.Equal(t, "address", cfg.Output.SortBy)
	assert.Equal(t, 50, cfg.Output.Limit)
	assert.Equal(t, []string{"support@", "info@"}, cfg.Special.GroupByFrom)
	assert.Equal(t, "127.0.0.1:3000", cfg.Web.Listen)
}

func TestLoad_SearchPaths(t *testing.T) {
	tests := []struct {
		name  string
		xdg   string // joined to the temp dir unless raw is set
		raw   bool
		files []string
		want  string
	}{
		{name: "xdg config home", xdg: "xdg", files: []string{"xdg", "home/.config"}, want: "xdg"},
		{name: "unset falls back to .config", files: []string{"xdg", "home/.config"}, want: "home/.config"},
		{name: "relative path is ignored", xdg: "xdg", raw: true, files: []string{"xdg", "home/.config"}, want: "home/.config"},
		{name: "home comes first", xdg: "xdg", files: []string{"home", "xdg"}, want: "home"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("HOME", filepath.Join(root, "home"))
			t.Setenv("USERPROFILE", filepath.Join(root, "home"))

			xdg := tt.xdg
			if xdg != "" && !tt.raw {
				xdg = filepath.Join(root, xdg)
			}
			t.Setenv("XDG_CONFIG_HOME", xdg)

			for _, dir := range tt.files {
				path := filepath.Join(root, dir)
				require.NoError(t, os.MkdirAll(path, 0755))
				content := "imap:\n  mailbox: " + dir + "\n"
				require.NoError(t, os.WriteFile(filepath.Join(path, "gmail-categorizer.yaml"), []byte(content), 0600))
			}

			cfg, err := Load(viper.New(), "")
			require.NoError(t, err)
			assert.Equal(t, tt.want, cfg.IMAP.Mailbox)
		})
	}
}

func TestLoad_MissingConfigFile(t *testing.T) {
	v := viper.New()
	cfg, err := Load(v, "/nonexistent/path/config.yaml")

	require.Error(t, err)
	assert.Nil(t, cfg)
}

func TestWriteYAML_RoundTrip(t *testing.T) {
	want := Config{
		IMAP: IMAPConfig{
			Server:   "imap.example.com",
			Port:     1993,
			Username: "you@example.com",
			Password: "secret123",
			Keychain: true,
			Timeout:  30 * time.Second,
			Mailbox:  "[Gmail]/All Mail",
		},
		Output:  OutputConfig{Format: FormatCSV, SortBy: SortByAddress, SortOrder: SortAsc, Limit: 5},
		Special: SpecialConfig{GroupByFrom: []string{"support@"}},
		Web:     WebConfig{Listen: "127.0.0.1:9000"},
	}

	var buf bytes.Buffer
	require.NoError(t, WriteYAML(&buf, &want))
	assert.Contains(t, buf.String(), "timeout: 30s")
	assert.NotContains(t, buf.String(), "password")
	assert.NotContains(t, buf.String(), "secret123")

	path := filepath.Join(t.TempDir(), "gmail-categorizer.yaml")
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0600))
	got, err := Load(viper.New(), path)
	require.NoError(t, err)

	want.IMAP.Password = ""
	assert.Equal(t, &want, got)
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name        string
		config      Config
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: Config{
				IMAP: IMAPConfig{
					Username: "user@gmail.com",
					Password: "password",
				},
				Output: OutputConfig{
					Format:    FormatTable,
					SortBy:    SortByCount,
					SortOrder: SortDesc,
				},
			},
			expectError: false,
		},
		{
			name: "missing username",
			config: Config{
				IMAP: IMAPConfig{
					Password: "password",
				},
				Output: OutputConfig{
					Format:    FormatTable,
					SortBy:    SortByCount,
					SortOrder: SortDesc,
				},
			},
			expectError: true,
			errorMsg:    "username is required",
		},
		{
			name: "missing password",
			config: Config{
				IMAP: IMAPConfig{
					Username: "user@gmail.com",
				},
				Output: OutputConfig{
					Format:    FormatTable,
					SortBy:    SortByCount,
					SortOrder: SortDesc,
				},
			},
			expectError: true,
			errorMsg:    "password is required",
		},
		{
			name: "invalid format",
			config: Config{
				IMAP: IMAPConfig{
					Username: "user@gmail.com",
					Password: "password",
				},
				Output: OutputConfig{
					Format:    "xml",
					SortBy:    SortByCount,
					SortOrder: SortDesc,
				},
			},
			expectError: true,
			errorMsg:    "invalid output format",
		},
		{
			name: "invalid sort field",
			config: Config{
				IMAP: IMAPConfig{
					Username: "user@gmail.com",
					Password: "password",
				},
				Output: OutputConfig{
					Format:    FormatTable,
					SortBy:    "invalid",
					SortOrder: SortDesc,
				},
			},
			expectError: true,
			errorMsg:    "invalid sort field",
		},
		{
			name: "invalid sort order",
			config: Config{
				IMAP: IMAPConfig{
					Username: "user@gmail.com",
					Password: "password",
				},
				Output: OutputConfig{
					Format:    FormatTable,
					SortBy:    SortByCount,
					SortOrder: "random",
				},
			},
			expectError: true,
			errorMsg:    "invalid sort order",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestConfig_ValidFormats(t *testing.T) {
	baseConfig := Config{
		IMAP: IMAPConfig{
			Username: "user@gmail.com",
			Password: "password",
		},
		Output: OutputConfig{
			SortBy:    SortByCount,
			SortOrder: SortDesc,
		},
	}

	formats := []string{FormatTable, FormatJSON, FormatCSV}
	for _, format := range formats {
		t.Run(format, func(t *testing.T) {
			cfg := baseConfig
			cfg.Output.Format = format
			assert.NoError(t, cfg.Validate())
		})
	}
}
