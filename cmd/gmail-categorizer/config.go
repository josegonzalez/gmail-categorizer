package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/josegonzalez/gmail-categorizer/internal/config"
)

// configFlagKeys maps config generate flags to the config keys they set.
var configFlagKeys = map[string]string{
	"username":      "imap.username",
	"keychain":      "imap.keychain",
	"mailbox":       "imap.mailbox",
	"server":        "imap.server",
	"port":          "imap.port",
	"timeout":       "imap.timeout",
	"format":        "output.format",
	"limit":         "output.limit",
	"sort-by":       "output.sort_by",
	"sort-order":    "output.sort_order",
	"group-by-from": "special.group_by_from",
	"listen":        "web.listen",
}

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Work with the config file",
		Long:  `Commands for working with the config file.`,
	}

	cmd.AddCommand(newConfigGenerateCmd())

	return cmd
}

func newConfigGenerateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Print a config file built from flags",
		Long: `Prints a YAML config file to stdout, built from the given flags and the defaults.

Environment variables and any existing config file are ignored. The password is
never included; provide it via the keychain, an environment variable or the prompt.`,
		Example: `  gmail-categorizer config generate -u you@gmail.com > ~/gmail-categorizer.yaml`,
		Args:    cobra.NoArgs,
		RunE:    runConfigGenerate,
	}

	defaults := viper.New()
	config.SetDefaults(defaults)

	// IMAP flags
	cmd.Flags().StringP("username", "u", "", "Gmail username/email address")
	cmd.Flags().BoolP("keychain", "k", defaults.GetBool("imap.keychain"), "Set imap.keychain, so commands use the OS keychain without --keychain")
	cmd.Flags().StringP("mailbox", "m", defaults.GetString("imap.mailbox"), "Mailbox to analyze")
	cmd.Flags().String("server", defaults.GetString("imap.server"), "IMAP server")
	cmd.Flags().Int("port", defaults.GetInt("imap.port"), "IMAP port")
	cmd.Flags().Duration("timeout", defaults.GetDuration("imap.timeout"), "How long to wait for the IMAP server")

	// Output flags
	cmd.Flags().StringP("format", "f", defaults.GetString("output.format"), "Value for output.format, used by stats: table, json, csv (the config file is always YAML)")
	cmd.Flags().IntP("limit", "l", defaults.GetInt("output.limit"), "Limit number of results (0 = unlimited)")
	cmd.Flags().String("sort-by", defaults.GetString("output.sort_by"), "Sort by: count, address")
	cmd.Flags().String("sort-order", defaults.GetString("output.sort_order"), "Sort order: asc, desc")

	// Grouping flags
	cmd.Flags().StringSlice("group-by-from", defaults.GetStringSlice("special.group_by_from"), "Addresses to group by sender (repeatable or comma-separated, replaces the defaults)")

	// Server flags
	cmd.Flags().String("listen", defaults.GetString("web.listen"), "Address the web UI listens on (host:port)")

	return cmd
}

func runConfigGenerate(cmd *cobra.Command, args []string) error {
	// Use a separate viper without env or config file support so that only flags
	// and defaults can reach the output.
	gen := viper.New()
	config.SetDefaults(gen)
	for flag, key := range configFlagKeys {
		if err := gen.BindPFlag(key, cmd.Flags().Lookup(flag)); err != nil {
			return fmt.Errorf("binding --%s: %w", flag, err)
		}
	}

	var cfg config.Config
	if err := gen.Unmarshal(&cfg); err != nil {
		return fmt.Errorf("building config: %w", err)
	}

	if err := cfg.Output.Validate(); err != nil {
		return err
	}

	return config.WriteYAML(cmd.OutOrStdout(), &cfg)
}
