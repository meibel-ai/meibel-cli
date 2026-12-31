package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/meibel-ai/meibel-cli/internal/config"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tree"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	"github.com/meibel-ai/meibel-cli/internal/version"
	sdk "github.com/meibel-ai/meibel-go/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile      string
	jsonOutput   bool
	wideOutput   bool
	browseOutput bool
	debug        bool
	client       *sdk.MeibelClient
)

var rootCmd = &cobra.Command{
	Use:           "meibel",
	Short:         "meibel-ai-api CLI",
	Long:          `The Meibel API provides document parsing, datasource management, and AI agent orchestration. Read the docs at https://docs.meibel.ai to learn more.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Initialize configuration
		if err := config.Init(cfgFile); err != nil {
			return err
		}

		// Initialize SDK client
		opts := []sdk.ClientOption{
			sdk.WithTimeout(5 * time.Minute),
		}

		if baseURL := viper.GetString("base_url"); baseURL != "" {
			opts = append(opts, sdk.WithBaseURL(baseURL))
		}

		if apiKey := viper.GetString("api_key"); apiKey != "" {
			opts = append(opts, sdk.WithAPIKey(apiKey))
		}

		if token := viper.GetString("token"); token != "" {
			opts = append(opts, sdk.WithBearerToken(token))
		}

		client = sdk.NewClient(opts...)

		// Name lookups call the API directly, with the same address and credentials.
		lookupBase := viper.GetString("base_url")
		if lookupBase == "" {
			lookupBase = "https://api.meibel.ai/v2"
		}
		lookupHeaders := map[string]string{}
		if apiKey := viper.GetString("api_key"); apiKey != "" {
			lookupHeaders["Meibel-API-Key"] = apiKey
		}
		if token := viper.GetString("token"); token != "" {
			lookupHeaders["Authorization"] = "Bearer " + token
		}
		tree.Configure(lookupBase, lookupHeaders)

		// Set output format
		output.SetWide(wideOutput)
		output.SetBrowse(browseOutput)
		// Injected here so the output package need not import tui.
		output.BrowseFunc = tui.BrowseTable

		if jsonOutput {
			output.SetFormat(output.FormatJSON)
		}

		// A one-line mark on the terminal naming the organization and project, and the environment outside production.
		if !jsonOutput && marksEnvironment(cmd) {
			output.PrintEnvironment(viper.GetString("base_url"), "https://api.meibel.ai/v2", func() string {
				id, _ := tree.Me(cmd.Context())
				return id.Label()
			})
		}

		return nil
	},
}

// marksEnvironment reports whether cmd shows the project mark: not for help, version or
// shell completion, whose output is read by the shell.
func marksEnvironment(cmd *cobra.Command) bool {
	if !cmd.HasParent() {
		return false // the Assistant's chat draws the mark in its own header; -p and help need none
	}
	for c := cmd; c != nil; c = c.Parent() {
		switch c.Name() {
		case "completion", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd, "help", "version":
			return false
		}
	}
	return true
}

// Execute runs the root command.
func Execute() {
	buildTree()
	tree.OnRun = func(s tree.Spec) {
		output.SetDefaultColumns(s.Columns)
		tui.SetLabel(s.Short)
	}
	tree.InstallHelp(rootCmd)
	if err := rootCmd.Execute(); err != nil {
		output.PrintError(err.Error())
		os.Exit(1)
	}
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version of meibel CLI",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("meibel %s (commit: %s, built: %s)\n", version.Version, version.Commit, version.BuildDate)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.meibel/config.yaml)")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "output as JSON")
	rootCmd.PersistentFlags().BoolVar(&wideOutput, "wide", false, "show all columns in table output")
	rootCmd.PersistentFlags().BoolVar(&browseOutput, "interactive", false, "browse results in a scrollable table")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "enable debug logging")

	// Bind flags to viper
	viper.BindPFlag("json", rootCmd.PersistentFlags().Lookup("json"))
	viper.BindPFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))
}
