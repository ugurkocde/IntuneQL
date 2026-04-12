package cmd

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/ugurkocde/IntuneQL/internal/ai"
	"github.com/ugurkocde/IntuneQL/internal/app"
	"github.com/ugurkocde/IntuneQL/internal/schema"
)

var (
	// Version is set at build time via ldflags.
	Version string

	// CLI flags
	flagMode           string
	flagOllamaEndpoint string
	flagOllamaModel    string
	flagVersion        bool
)

// rootCmd is the root Cobra command for intuneql.
var rootCmd = &cobra.Command{
	Use:   "intuneql",
	Short: "IntuneQL -- keyboard-driven terminal workspace for Intune admins",
	Long: `IntuneQL is a keyboard-driven terminal workspace for Microsoft Intune administration.
Build, run, and manage Graph API queries with a full TUI interface.`,
	SilenceUsage: true,
	RunE:         run,
}

func init() {
	rootCmd.Flags().StringVar(&flagMode, "mode", "query", "Initial mode: query or library")
	rootCmd.Flags().StringVar(&flagOllamaEndpoint, "ollama-endpoint", "", "Ollama API endpoint (overrides config)")
	rootCmd.Flags().StringVar(&flagOllamaModel, "ollama-model", "", "Ollama model name (overrides config)")
	rootCmd.Flags().BoolVar(&flagVersion, "version", false, "Print version and exit")
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// SetVersion sets the version string from main.
func SetVersion(v string) {
	Version = v
}

func run(_ *cobra.Command, _ []string) error {
	if flagVersion {
		fmt.Printf("intuneql %s\n", Version)
		return nil
	}

	// Load configuration
	cfg, err := app.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not load config: %v (using defaults)\n", err)
		cfg = app.DefaultConfig()
	}

	// CLI flags override config values
	if flagOllamaEndpoint != "" {
		cfg.AI.Endpoint = flagOllamaEndpoint
	}
	if flagOllamaModel != "" {
		cfg.AI.Model = flagOllamaModel
	}

	// Load schema
	s, err := schema.LoadSchema()
	if err != nil {
		return fmt.Errorf("failed to load schema: %w", err)
	}

	// Create AI client (optional -- nil if disabled)
	var aiClient *ai.Client
	if cfg.AI.Enabled {
		aiClient = ai.NewClient(cfg.AI.Endpoint, cfg.AI.Model)
		aiClient.Timeout = cfg.AI.Timeout
	}

	// Create the application model
	model := app.New(s, aiClient, Version, cfg.Auth.Scopes)

	// Set initial mode from flag
	// Mode switching is handled internally; we just note it here for startup

	// Start the Bubble Tea program
	p := tea.NewProgram(model)

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("application error: %w", err)
	}

	return nil
}
