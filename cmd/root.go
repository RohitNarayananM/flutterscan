package cmd

import (
	"fmt"
	"os"
	"strings"

	"flutterscan/internal/formatters"
	"flutterscan/internal/runner"
	"flutterscan/internal/ui"

	"github.com/spf13/cobra"
)

var (
	outputJson          string
	outputSarif         string
	outputYaml          string
	outputHtml          string
	outputGithubComment string
	inputPath           string
	rulesDir            string
	quiet               bool
	noProgress          bool
	showVersion         bool
	ignoreComments      bool
	scanYaml            bool
	scanXml             bool
	showErrors          bool
)

var rootCmd = &cobra.Command{
	Use:   "flutterscan",
	Short: "🔍 Professional Flutter Security Analysis Tool",
	Long: `🔍  Flutterscan CLI Tool - Professional Security Analysis

A modern CLI tool for comprehensive Flutter & Dart security analysis with custom rules
and multiple output formats, featuring stunning terminal UI, and professional reports.

Examples:
  # Scan current directory with terminal output
  flutterscan

  # Scan specific directory with custom rules
  flutterscan -i ./src -r ./my-rules

  # Generate professional HTML report
  flutterscan -f html -o security-report.html

  # Output SARIF for CI/CD integration
  flutterscan -f sarif -o results.sarif -i ./src

  # Enable ignore comments and scan configurations
  flutterscan --ignore-comments --scan-yaml --scan-xml

  # Scan only Dart code (disable configuration scanning)
  flutterscan --scan-yaml=false --scan-xml=false

  # Quiet mode for scripts
  flutterscan -q -f json -o results.json `,
	Version: "1.0.0",
	Example: `# Basic usage
  flutterscan

  # Custom input and rules
  flutterscan -i ./src -r ./security-rules

  # Generate HTML report
  flutterscan -f html -o report.html

  # Scan with specific configuration types
  flutterscan --scan-yaml --scan-xml=false
  `,
	PreRunE: validateArgs,
	Run:     runAnalysis,
}

func init() {
	rootCmd.Flags().StringVar(&outputJson, "output-json", "", "Output JSON to specified file")
	rootCmd.Flags().StringVar(&outputSarif, "output-sarif", "", "Output SARIF to specified file")
	rootCmd.Flags().StringVar(&outputYaml, "output-yaml", "", "Output YAML to specified file")
	rootCmd.Flags().StringVar(&outputHtml, "output-html", "", "Output HTML to specified file")
	rootCmd.Flags().StringVar(&outputGithubComment, "output-github-comment", "", "Output Github Comment to specified file")

	rootCmd.Flags().StringVarP(&inputPath, "input", "i", ".",
		"Input path to scan (file or directory)")

	rootCmd.Flags().StringVarP(&rulesDir, "rules", "r", "flutter-rules",
		"Directory containing Flutter security analysis rules")

	rootCmd.Flags().BoolVarP(&quiet, "quiet", "q", false,
		"Suppress terminal output")

	rootCmd.Flags().BoolVar(&noProgress, "no-progress", false,
		"Suppress progress output and run in quiet mode")

	rootCmd.Flags().BoolVar(&ignoreComments, "ignore-comments", false,
		"Enable ignoring lines with 'flutterscan_ignore' comments")

	rootCmd.Flags().BoolVar(&showErrors, "show-errors", false,
		"Show parsing errors and warnings from security analysis")

	rootCmd.Flags().BoolVar(&scanYaml, "scan-yaml", true,
		"Scan YAML files (pubspec.yaml, config files) for security issues (enabled by default)")

	rootCmd.Flags().BoolVar(&scanXml, "scan-xml", true,
		"Scan XML files (AndroidManifest.xml) for security issues (enabled by default)")

	rootCmd.Flags().BoolVar(&showVersion, "version", false,
		"Show version information")

	rootCmd.SetUsageTemplate(getUsageTemplate())
	rootCmd.SetHelpTemplate(getHelpTemplate())

	rootCmd.CompletionOptions.DisableDefaultCmd = true
}

func Execute() error {
	return rootCmd.Execute()
}

func validateArgs(cmd *cobra.Command, args []string) error {

	return nil
}

func runAnalysis(cmd *cobra.Command, args []string) {
	var progress *ui.Progress
	if !noProgress {
		progress = ui.NewProgress()
		go progress.Start()
	}

	if progress != nil {
		progress.UpdateStatus("🔍 Initializing Flutter security analysis...")
	}

	analysisRunner := runner.NewAnalysisRunner(rulesDir, inputPath, ignoreComments, scanYaml, scanXml)

	if progress != nil {
		progress.UpdateStatus("🔍 Running Flutter security analysis...")
	}

	result, err := analysisRunner.Execute()
	if err != nil {
		if progress != nil {
			progress.Stop()
		}

        if strings.Contains(err.Error(), "static analysis engine is not installed") {
			fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
            fmt.Fprintf(os.Stderr, "To install the analysis engine (opengrep):\n")
            fmt.Fprintf(os.Stderr, "  - curl -fsSL https://raw.githubusercontent.com/opengrep/opengrep/main/install.sh | bash\n\n")
		} else {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		os.Exit(1)
	}

	if progress != nil {
		progress.UpdateStatus("📄 Formatting results...")
	}

	outputFiles := map[string]string{
		"json":           outputJson,
		"sarif":          outputSarif,
		"yaml":           outputYaml,
		"html":           outputHtml,
		"github-comment": outputGithubComment,
	}

	for format, outputFile := range outputFiles {
		if outputFile != "" {
			formatter := formatters.NewFormatterWithOptions(format, outputFile, showErrors)
			if formatter == nil {
				if progress != nil {
					progress.Stop()
				}
				fmt.Fprintf(os.Stderr, "Error: Failed to create formatter for format '%s'\n", format)
				os.Exit(1)
			}

			if err := formatter.Format(result); err != nil {
				if progress != nil {
					progress.Stop()
				}
				fmt.Fprintf(os.Stderr, "Error formatting output: %v\n", err)
				os.Exit(1)
			}
		}
	}

	// Stop progress before rendering terminal output to prevent overlap
	if progress != nil {
		progress.Stop()
	}

	if !quiet {
		terminalFormatter := formatters.NewFormatterWithOptions("terminal", "", showErrors)
		if terminalFormatter != nil {
			if err := terminalFormatter.Format(result); err != nil {
				fmt.Fprintf(os.Stderr, "Error generating terminal output: %v\n", err)
			}
		}
	}
}

func isDirectoryEmpty(path string) (bool, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			name := strings.ToLower(entry.Name())
			if strings.HasSuffix(name, ".yml") || strings.HasSuffix(name, ".yaml") {
				return false, nil
			}
		}
	}
	return true, nil
}

func getUsageTemplate() string {
	return `Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

Available Commands:{{range .Commands}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages}}{{end}}{{if .HasAvailableInheritedFlags}}

Global Flags:
{{.InheritedFlags.FlagUsages}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`
}

func getHelpTemplate() string {
	return `{{with (or .Long .Short)}}{{. | trimTrailingWhitespaces}}

{{end}}{{if or .Runnable .HasSubCommands}}{{.UsageString}}{{end}}`
}
