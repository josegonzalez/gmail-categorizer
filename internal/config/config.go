// Package config handles configuration loading from multiple sources.
package config

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
	"golang.org/x/term"
)

// Config holds all application configuration.
type Config struct {
	IMAP    IMAPConfig    `mapstructure:"imap" yaml:"imap"`
	Output  OutputConfig  `mapstructure:"output" yaml:"output"`
	Special SpecialConfig `mapstructure:"special" yaml:"special"`
	Web     WebConfig     `mapstructure:"web" yaml:"web"`
}

// IMAPConfig contains IMAP connection settings.
type IMAPConfig struct {
	Server   string `mapstructure:"server" yaml:"server"`
	Port     int    `mapstructure:"port" yaml:"port"`
	Username string `mapstructure:"username" yaml:"username,omitempty"`
	Password string `mapstructure:"password" yaml:"-"`
	// Keychain stores the password in, and reads it from, the OS keychain.
	Keychain bool          `mapstructure:"keychain" yaml:"keychain"`
	Timeout  time.Duration `mapstructure:"timeout" yaml:"timeout"`
	Mailbox  string        `mapstructure:"mailbox" yaml:"mailbox"`
}

// OutputConfig controls output formatting.
type OutputConfig struct {
	Format    string `mapstructure:"format" yaml:"format"`
	SortBy    string `mapstructure:"sort_by" yaml:"sort_by"`
	SortOrder string `mapstructure:"sort_order" yaml:"sort_order"`
	Limit     int    `mapstructure:"limit" yaml:"limit"`
}

// SpecialConfig defines addresses that receive special handling.
type SpecialConfig struct {
	GroupByFrom []string `mapstructure:"group_by_from" yaml:"group_by_from"`
}

// WebConfig controls the web UI server.
type WebConfig struct {
	// Listen is the address the web UI listens on, as host:port.
	Listen string `mapstructure:"listen" yaml:"listen"`
}

// DefaultWebListen is the default web UI address. It is loopback only because
// the web UI has no authentication.
const DefaultWebListen = "127.0.0.1:8080"

// Output format constants.
const (
	FormatTable = "table"
	FormatJSON  = "json"
	FormatCSV   = "csv"
)

// Sort field constants.
const (
	SortByCount   = "count"
	SortByAddress = "address"
)

// Sort order constants.
const (
	SortAsc  = "asc"
	SortDesc = "desc"
)

// SetDefaults configures default values in Viper.
func SetDefaults(v *viper.Viper) {
	// IMAP defaults
	v.SetDefault("imap.server", "imap.gmail.com")
	v.SetDefault("imap.port", 993)
	v.SetDefault("imap.keychain", false)
	v.SetDefault("imap.timeout", "30s")
	v.SetDefault("imap.mailbox", "INBOX")

	// Output defaults
	v.SetDefault("output.format", FormatTable)
	v.SetDefault("output.sort_by", SortByCount)
	v.SetDefault("output.sort_order", SortDesc)
	v.SetDefault("output.limit", 0)

	// Web UI defaults
	v.SetDefault("web.listen", DefaultWebListen)

	// Special addresses that trigger grouping by sender
	v.SetDefault("special.group_by_from", []string{"admin@", "hi@", "email@"})
}

// Load reads configuration from all sources with precedence:
// CLI flags > environment variables > config file > defaults.
func Load(v *viper.Viper, configPath string) (*Config, error) {
	SetDefaults(v)

	// Environment variables
	v.SetEnvPrefix("GMAIL_CATEGORIZER")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Explicitly bind environment variables for nested keys
	v.BindEnv("imap.username")
	v.BindEnv("imap.password")
	v.BindEnv("imap.keychain")
	v.BindEnv("imap.server")
	v.BindEnv("imap.port")
	v.BindEnv("imap.mailbox")
	v.BindEnv("output.format")
	v.BindEnv("output.sort_by")
	v.BindEnv("output.sort_order")
	v.BindEnv("output.limit")
	v.BindEnv("web.listen")

	// Config file
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		// Search in default locations
		v.SetConfigName("gmail-categorizer")
		v.SetConfigType("yaml")

		// Add search paths
		if home, err := os.UserHomeDir(); err == nil {
			v.AddConfigPath(home)
		}
		if dir := userConfigDir(); dir != "" {
			v.AddConfigPath(dir)
		}
		v.AddConfigPath(".")
	}

	// Read config file (ignore if not found)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			// Only return error if it's not a "file not found" error
			if configPath != "" {
				return nil, fmt.Errorf("reading config file: %w", err)
			}
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	return &cfg, nil
}

// userConfigDir returns $XDG_CONFIG_HOME, or ~/.config when it is unset or not an
// absolute path, which the XDG spec says to ignore. It returns an empty string
// if neither is available. os.UserConfigDir is not used because it ignores
// XDG_CONFIG_HOME on macOS.
func userConfigDir() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config")
}

// ReadPasswordFromStdin securely reads a password from terminal input.
func ReadPasswordFromStdin() (string, error) {
	fmt.Fprint(os.Stderr, "Enter App Password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr) // newline after hidden input
	if err != nil {
		return "", fmt.Errorf("reading password: %w", err)
	}
	return string(password), nil
}

// WriteYAML writes cfg to w as a YAML config file. The password is never written.
func WriteYAML(w io.Writer, cfg *Config) error {
	encoder := yaml.NewEncoder(w)
	encoder.SetIndent(2)
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	return nil
}

// Validate checks the configuration for required fields and valid values.
func (c *Config) Validate() error {
	if c.IMAP.Username == "" {
		return fmt.Errorf("username is required (set via --username, GMAIL_STATS_IMAP_USERNAME, or config file)")
	}

	if c.IMAP.Password == "" {
		return fmt.Errorf("password is required (set via --password, GMAIL_STATS_IMAP_PASSWORD, stdin, or config file)")
	}

	return c.Output.Validate()
}

// Validate checks that the output settings have valid values.
func (o *OutputConfig) Validate() error {
	// Validate output format
	switch o.Format {
	case FormatTable, FormatJSON, FormatCSV:
		// valid
	default:
		return fmt.Errorf("invalid output format %q (must be table, json, or csv)", o.Format)
	}

	// Validate sort field
	switch o.SortBy {
	case SortByCount, SortByAddress:
		// valid
	default:
		return fmt.Errorf("invalid sort field %q (must be count or address)", o.SortBy)
	}

	// Validate sort order
	switch o.SortOrder {
	case SortAsc, SortDesc:
		// valid
	default:
		return fmt.Errorf("invalid sort order %q (must be asc or desc)", o.SortOrder)
	}

	return nil
}
