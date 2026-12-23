package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/archon-ai/archon/internal/config"
	"github.com/spf13/cobra"
)

func newConfigCmd(stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage archon configuration",
		Long:  "Read and write .archon/config.yaml using dot-delimited keys.",
	}

	cmd.AddCommand(
		newConfigSetCmd(stdout, stderr),
		newConfigGetCmd(stdout, stderr),
		newConfigListCmd(stdout, stderr),
	)
	// The root command silences errors; an exitError is printed. Every subcommand
	// above sets Args and RunE.
	asExitError := func(run func(*cobra.Command, []string) error) func(*cobra.Command, []string) error {
		return func(cmd *cobra.Command, args []string) error {
			if err := run(cmd, args); err != nil {
				return &exitError{Code: 1, Err: err}
			}
			return nil
		}
	}
	for _, sub := range cmd.Commands() {
		sub.Args, sub.RunE = asExitError(sub.Args), asExitError(sub.RunE)
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return &exitError{Code: 1, Err: err} })

	return cmd
}

func newConfigSetCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a configuration value",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, value := args[0], args[1]

			projectDir, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			cfg := &config.Config{HomeDir: projectDir}
			projectFS := os.DirFS(projectDir)
			if err := cfg.Load(projectFS); err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			if strings.HasPrefix(key, "models.") && !strings.HasSuffix(key, ".base_url") {
				if w := config.Validate(value); w != "" {
					fmt.Fprintln(stderr, w)
				}
			}

			if err := setConfigValue(cfg, key, value); err != nil {
				return err
			}

			// REQ-3: advisory BaseURL validation at CLI set-time, after the
			// value has been written so the ref reflects the new BaseURL.
			if strings.HasSuffix(key, ".base_url") {
				if ref, ok := baseURLRefForKey(cfg, key); ok {
					config.ValidateBaseURL(ref, stderr)
				}
			}

			if err := cfg.Save(); err != nil {
				return fmt.Errorf("save config: %w", err)
			}

			fmt.Fprintf(stdout, "Set %s = %s\n", key, value)
			return nil
		},
	}
}

func newConfigGetCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "get <key>",
		Short: "Get a configuration value",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]

			projectDir, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			cfg := &config.Config{HomeDir: projectDir}
			projectFS := os.DirFS(projectDir)
			if err := cfg.Load(projectFS); err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			value, err := getConfigValue(cfg, key)
			if err != nil {
				return err
			}

			if value != "" {
				fmt.Fprintln(stdout, value)
			}
			return nil
		},
	}
}

func newConfigListCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all model configuration entries",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			projectDir, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			cfg := &config.Config{HomeDir: projectDir}
			projectFS := os.DirFS(projectDir)
			if err := cfg.Load(projectFS); err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			if !cfg.Models.HasAny() {
				fmt.Fprintln(stdout, "(none configured)")
				return nil
			}

			if cfg.Models.Default.FullID() != "" {
				fmt.Fprintf(stdout, "models.default = %s\n", cfg.Models.Default.FullID())
			}
			if cfg.Models.Default.BaseURL != "" {
				fmt.Fprintf(stdout, "models.default.base_url = %s\n", cfg.Models.Default.BaseURL)
			}

			if cfg.Models.Leader.FullID() != "" {
				fmt.Fprintf(stdout, "models.leader = %s\n", cfg.Models.Leader.FullID())
			}
			if cfg.Models.Leader.BaseURL != "" {
				fmt.Fprintf(stdout, "models.leader.base_url = %s\n", cfg.Models.Leader.BaseURL)
			}

			if len(cfg.Models.Phases) > 0 {
				phases := make([]string, 0, len(cfg.Models.Phases))
				for k := range cfg.Models.Phases {
					phases = append(phases, k)
				}
				sort.Strings(phases)
				for _, phase := range phases {
					if cfg.Models.Phases[phase].FullID() != "" {
						fmt.Fprintf(stdout, "models.phases.%s = %s\n", phase, cfg.Models.Phases[phase].FullID())
					}
					if baseURL := cfg.Models.Phases[phase].BaseURL; baseURL != "" {
						fmt.Fprintf(stdout, "models.phases.%s.base_url = %s\n", phase, baseURL)
					}
				}
			}

			for _, role := range config.RoleOrder {
				ref := cfg.Models.Roles[role]
				if ref.FullID() != "" {
					fmt.Fprintf(stdout, "models.roles.%s = %s\n", role, ref.FullID())
				}
				if ref.BaseURL != "" {
					fmt.Fprintf(stdout, "models.roles.%s.base_url = %s\n", role, ref.BaseURL)
				}
			}

			return nil
		},
	}
}

// baseURLRefForKey returns the ModelRef addressed by a "*.base_url" set key
// (models.default.base_url or models.phases.<phase>.base_url) so its current
// BaseURL can be advisory-validated after the value has been written.
func baseURLRefForKey(cfg *config.Config, key string) (config.ModelRef, bool) {
	switch {
	case key == "models.default.base_url":
		return cfg.Models.Default, true
	case key == "models.leader.base_url":
		return cfg.Models.Leader, true
	case strings.HasPrefix(key, "models.phases.") && strings.HasSuffix(key, ".base_url"):
		phase := strings.TrimSuffix(strings.TrimPrefix(key, "models.phases."), ".base_url")
		return cfg.Models.Phases[phase], true
	case strings.HasPrefix(key, "models.roles.") && strings.HasSuffix(key, ".base_url"):
		role := strings.TrimSuffix(strings.TrimPrefix(key, "models.roles."), ".base_url")
		return cfg.Models.Roles[role], true
	default:
		return config.ModelRef{}, false
	}
}

// roleKey parses models.roles.<role>[.base_url]. isRole reports whether the key
// is in the roles namespace; err is set when the role name is not valid.
func roleKey(key string) (role string, baseURL, isRole bool, err error) {
	rest, ok := strings.CutPrefix(key, "models.roles.")
	if !ok {
		return "", false, false, nil
	}
	role, baseURL = strings.CutSuffix(rest, ".base_url")
	if !config.ValidRoles[role] {
		return "", false, true, fmt.Errorf("unknown role %q (valid: %s)", role, strings.Join(config.RoleOrder, ", "))
	}
	return role, baseURL, true, nil
}

func parseBool(key, value string) (bool, error) {
	b, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid boolean for %q: %q (use true/false)", key, value)
	}
	return b, nil
}

const supportedConfigKeys = "models.default, models.default.base_url, models.leader, models.leader.base_url, models.phases.<phase>, models.phases.<phase>.base_url, models.roles.<role>, models.roles.<role>.base_url, playwright.enabled, playwright.test_dir, playwright.base_url, mutation_testing.enabled, security.enabled, security.profile, autonomy.delivery, autonomy.sdd_approval"

func unknownKeyErr(key string) error {
	return fmt.Errorf("unknown config key %q (supported: %s)", key, supportedConfigKeys)
}

func setConfigValue(cfg *config.Config, key, value string) error {
	switch key {
	case "models.default":
		ref := config.ParseModelRef(value)
		ref.BaseURL = cfg.Models.Default.BaseURL
		cfg.Models.Default = ref
		return nil
	case "models.default.base_url":
		cfg.Models.Default.BaseURL = value
		return nil
	case "models.leader":
		ref := config.ParseModelRef(value)
		ref.BaseURL = cfg.Models.Leader.BaseURL
		cfg.Models.Leader = ref
		return nil
	case "models.leader.base_url":
		cfg.Models.Leader.BaseURL = value
		return nil
	case "playwright.enabled":
		b, err := parseBool(key, value)
		if err != nil {
			return err
		}
		cfg.Playwright.Enabled = b
		return nil
	case "playwright.test_dir":
		cfg.Playwright.TestDir = value
		return nil
	case "playwright.base_url":
		cfg.Playwright.BaseURL = value
		return nil
	case "mutation_testing.enabled":
		b, err := parseBool(key, value)
		if err != nil {
			return err
		}
		cfg.MutationTesting.Enabled = b
		return nil
	case "security.enabled":
		b, err := parseBool(key, value)
		if err != nil {
			return err
		}
		cfg.Security.Enabled = b
		return nil
	case "security.profile":
		if value != "cli" && value != "web" {
			return fmt.Errorf("invalid profile %q for security.profile (supported: cli, web)", value)
		}
		cfg.Security.Profile = value
		return nil
	case "autonomy.delivery":
		if !slices.Contains(config.DeliveryModes, value) {
			return fmt.Errorf("invalid value %q for %s (supported: %s)", value, key, strings.Join(config.DeliveryModes, ", "))
		}
		cfg.Autonomy.Delivery = value
		return nil
	case "autonomy.sdd_approval":
		if !slices.Contains(config.SDDApprovalModes, value) {
			return fmt.Errorf("invalid value %q for %s (supported: %s)", value, key, strings.Join(config.SDDApprovalModes, ", "))
		}
		cfg.Autonomy.SDDApproval = value
		return nil
	default:
		if role, isURL, ok, err := roleKey(key); ok {
			if err != nil {
				return err
			}
			if cfg.Models.Roles == nil {
				cfg.Models.Roles = make(map[string]config.ModelRef)
			}
			ref := cfg.Models.Roles[role]
			if isURL {
				ref.BaseURL = value
			} else {
				base := ref.BaseURL
				ref = config.ParseModelRef(value)
				ref.BaseURL = base
			}
			cfg.Models.Roles[role] = ref
			return nil
		}
		if strings.HasPrefix(key, "models.phases.") {
			rest := strings.TrimPrefix(key, "models.phases.")
			if phase, ok := strings.CutSuffix(rest, ".base_url"); ok {
				if !config.ValidPhases[phase] {
					return fmt.Errorf("unknown phase %q (valid: explore, propose, spec, design, tasks, apply, verify, judge, archive)", phase)
				}
				if cfg.Models.Phases == nil {
					cfg.Models.Phases = make(map[string]config.ModelRef)
				}
				ref := cfg.Models.Phases[phase]
				ref.BaseURL = value
				cfg.Models.Phases[phase] = ref
				return nil
			}
			phase := rest
			if !config.ValidPhases[phase] {
				return fmt.Errorf("unknown phase %q (valid: explore, propose, spec, design, tasks, apply, verify, judge, archive)", phase)
			}
			if cfg.Models.Phases == nil {
				cfg.Models.Phases = make(map[string]config.ModelRef)
			}
			existing := cfg.Models.Phases[phase]
			ref := config.ParseModelRef(value)
			ref.BaseURL = existing.BaseURL
			cfg.Models.Phases[phase] = ref
			return nil
		}
		return unknownKeyErr(key)
	}
}

func getConfigValue(cfg *config.Config, key string) (string, error) {
	switch key {
	case "models.default":
		return cfg.Models.Default.FullID(), nil
	case "models.default.base_url":
		return cfg.Models.Default.BaseURL, nil
	case "models.leader":
		return cfg.Models.Leader.FullID(), nil
	case "models.leader.base_url":
		return cfg.Models.Leader.BaseURL, nil
	case "playwright.enabled":
		return strconv.FormatBool(cfg.Playwright.Enabled), nil
	case "playwright.test_dir":
		return cfg.Playwright.TestDir, nil
	case "playwright.base_url":
		return cfg.Playwright.BaseURL, nil
	case "mutation_testing.enabled":
		return strconv.FormatBool(cfg.MutationTesting.Enabled), nil
	case "security.enabled":
		return strconv.FormatBool(cfg.Security.Enabled), nil
	case "security.profile":
		return cfg.Security.Profile, nil
	case "autonomy.delivery":
		return cfg.Autonomy.EffectiveDelivery(), nil
	case "autonomy.sdd_approval":
		return cfg.Autonomy.EffectiveSDDApproval(), nil
	default:
		if role, isURL, ok, err := roleKey(key); ok {
			if err != nil {
				return "", err
			}
			if isURL {
				return cfg.Models.Roles[role].BaseURL, nil
			}
			return cfg.Models.Roles[role].FullID(), nil
		}
		if strings.HasPrefix(key, "models.phases.") {
			rest := strings.TrimPrefix(key, "models.phases.")
			if phase, ok := strings.CutSuffix(rest, ".base_url"); ok {
				if !config.ValidPhases[phase] {
					return "", fmt.Errorf("unknown phase %q (valid: explore, propose, spec, design, tasks, apply, verify, judge, archive)", phase)
				}
				return cfg.Models.Phases[phase].BaseURL, nil
			}
			phase := rest
			if !config.ValidPhases[phase] {
				return "", fmt.Errorf("unknown phase %q (valid: explore, propose, spec, design, tasks, apply, verify, judge, archive)", phase)
			}
			return cfg.Models.Phases[phase].FullID(), nil
		}
		return "", unknownKeyErr(key)
	}
}
