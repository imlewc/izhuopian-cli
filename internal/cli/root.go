package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/client"
	"github.com/imlewc/izhuopian-cli/internal/config"
	"github.com/imlewc/izhuopian-cli/internal/output"
	"github.com/imlewc/izhuopian-cli/internal/updater"
	"github.com/imlewc/izhuopian-cli/internal/version"
)

// App holds shared runtime flags and resolved helpers for subcommands.
type App struct {
	OutputMode string
	JSONFlag   bool
	ServerFlag string
	APIKeyFlag string
	Timeout    time.Duration
	Stdout     io.Writer
	Stderr     io.Writer
	ExitCode   int

	printer     *output.Printer
	eff         config.Effective
	commandName string
}

// Execute runs the root izhuopian command and returns a process exit code.
func Execute(args []string) int {
	app := &App{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}
	cmd := NewRootCmd(app)
	cmd.SetArgs(args)
	cmd.SetOut(app.Stdout)
	cmd.SetErr(app.Stderr)

	if err := cmd.Execute(); err != nil {
		if app.ExitCode != 0 {
			return app.ExitCode
		}
		if p, pErr := output.New(app.OutputMode, app.JSONFlag, app.Stdout, app.Stderr); pErr == nil {
			return p.Error(output.ExitUsage, "invalid_argument", err.Error(), 0)
		}
		_, _ = fmt.Fprintf(app.Stderr, "Error: %v\n", err)
		return output.ExitUsage
	}
	return app.ExitCode
}

// NewRootCmd constructs the Cobra command tree.
func NewRootCmd(app *App) *cobra.Command {
	root := &cobra.Command{
		Use:           "izhuopian",
		Short:         "i琢片 CLI — analyze & download Douyin, Xiaohongshu, Bilibili, and X videos",
		Long:          "Official CLI & AI Agent Skill for i琢片 (https://top9.cc).",
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			p, err := output.New(app.OutputMode, app.JSONFlag, app.Stdout, app.Stderr)
			if err != nil {
				return err
			}
			app.printer = p
			app.commandName = normalizeCommandName(cmd.CommandPath())

			if cmd.Name() == "help" || cmd.Name() == "__complete" {
				return nil
			}
			eff, err := config.Resolve(app.ServerFlag, app.APIKeyFlag)
			if err != nil {
				app.ExitCode = p.Error(output.ExitUsage, "invalid_config", err.Error(), 0)
				return err
			}
			app.eff = eff

			// Passive 24h update notice (skip during self update / skill read / skill install --sync).
			if shouldPassiveCheck(cmd) {
				if latest := updater.PassiveCheck(context.Background(), eff.ConfigDir); latest != "" {
					app.printer.UpdateAvailable = latest
				}
			}
			return nil
		},
	}

	root.SetVersionTemplate(fmt.Sprintf("izhuopian %s (commit=%s, built=%s)\n", version.Version, version.Commit, version.BuildDate))
	pf := root.PersistentFlags()
	pf.StringVar(&app.OutputMode, "output", "auto", "Output format: auto, json, or text")
	pf.BoolVar(&app.JSONFlag, "json", false, "Shorthand for --output json")
	pf.StringVar(&app.ServerFlag, "server", "", "API server base URL (default https://top9.cc; env IZHUOPIAN_SERVER)")
	pf.StringVar(&app.APIKeyFlag, "api-key", "", "API Key (prefer IZHUOPIAN_API_KEY env or izhuopian auth login)")
	pf.DurationVar(&app.Timeout, "timeout", 30*time.Second, "Per-request HTTP timeout")

	root.AddCommand(
		newAuthCmd(app),
		newAnalyzeCmd(app),
		newSpyCmd(app),
		newAskCmd(app),
		newTopicCmd(app),
		newWechatCmd(app),
		newTasksCmd(app),
		newVideoCmd(app),
		newMCPCmd(app),
		newSkillCmd(app),
		newSelfCmd(app),
	)
	return root
}

func shouldPassiveCheck(cmd *cobra.Command) bool {
	if cmd == nil {
		return false
	}
	path := cmd.CommandPath()
	if strings.Contains(path, "self update") || strings.Contains(path, "skill read") || strings.Contains(path, "skill install") {
		return false
	}
	return true
}

func normalizeCommandName(commandPath string) string {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(commandPath)))
	if len(fields) == 0 {
		return ""
	}
	if fields[0] == "izhuopian" {
		fields = fields[1:]
	}
	return strings.Join(fields, ".")
}

func (a *App) newClient(apiKey string) *client.Client {
	c := client.New(a.eff.Server, apiKey, a.Timeout)
	c.Command = a.commandName
	return c
}

func (a *App) requireClient() (*client.Client, bool) {
	if strings.TrimSpace(a.eff.APIKey) == "" {
		a.ExitCode = a.printer.Error(
			output.ExitAuthFailed,
			"missing_api_key",
			"API Key not configured. Run `izhuopian auth login` or set IZHUOPIAN_API_KEY (get one at https://top9.cc/api-keys).",
			0,
		)
		return nil, false
	}
	return a.newClient(a.eff.APIKey), true
}

func (a *App) failAPI(err error) {
	switch {
	case client.IsAuthError(err):
		a.ExitCode = a.printer.Error(output.ExitAuthFailed, "unauthorized", err.Error(), 401)
	case client.IsInsufficientBalance(err):
		a.ExitCode = a.printer.Error(output.ExitInsufficientBalance, "insufficient_balance", err.Error(), 402)
	default:
		status := 0
		code := "error"
		if apiErr, ok := err.(*client.APIError); ok {
			status = apiErr.StatusCode
			if apiErr.Code != "" {
				code = apiErr.Code
			}
		}
		a.ExitCode = a.printer.Error(output.ExitError, code, err.Error(), status)
	}
}
