package cli

import (
	"context"
	"fmt"
	"io"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/config"
	"github.com/imlewc/izhuopian-cli/internal/output"
	"github.com/imlewc/izhuopian-cli/internal/skillmgr"
	"github.com/imlewc/izhuopian-cli/internal/updater"
	"github.com/imlewc/izhuopian-cli/internal/version"
)

func newSelfCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "self",
		Short: "Inspect CLI health and perform self-updates",
	}

	var checkOnly, force bool
	var mirror string
	updateCmd := &cobra.Command{
		Use:   "update",
		Short: "Check for updates or install the latest verified release and sync skills",
		Run: func(cmd *cobra.Command, args []string) {
			res, err := updater.SelfUpdate(context.Background(), updater.Options{
				CheckOnly: checkOnly,
				Force:     force,
				Mirror:    mirror,
			})
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitError, "update_failed", err.Error(), 0)
				return
			}
			app.ExitCode = app.printer.Success(res, func(w io.Writer) {
				if checkOnly {
					if res.UpdateAvailable {
						_, _ = fmt.Fprintf(w, "Update available: %s -> %s\n", res.CurrentVersion, res.LatestVersion)
						if res.ReleaseURL != "" {
							_, _ = fmt.Fprintf(w, "Release: %s\n", res.ReleaseURL)
						}
					} else {
						_, _ = fmt.Fprintf(w, "Already up to date (v%s).\n", res.CurrentVersion)
					}
					return
				}
				if !res.Updated {
					_, _ = fmt.Fprintf(w, "Already up to date (v%s).\n", res.CurrentVersion)
					return
				}
				_, _ = fmt.Fprintf(w, "Updated izhuopian: %s -> %s (%s)\n", res.CurrentVersion, res.LatestVersion, res.BinaryPath)
				if res.SkillsSynced {
					_, _ = fmt.Fprintln(w, "Synced installed izhuopian skills.")
				} else if res.SkillSyncOutput != "" {
					_, _ = fmt.Fprintf(w, "Warning: skill sync reported: %s\n", res.SkillSyncOutput)
				}
			})
		},
	}
	updateCmd.Flags().BoolVar(&checkOnly, "check", false, "Only check for updates without installing")
	updateCmd.Flags().BoolVar(&force, "force", false, "Reinstall even if already on the latest version")
	updateCmd.Flags().StringVar(&mirror, "mirror", "", "Mirror base URL hosting manifest.json (env IZHUOPIAN_UPDATE_MIRROR)")

	doctorCmd := &cobra.Command{
		Use:   "doctor",
		Short: "Print CLI diagnostics (version, paths, auth source, skill status)",
		Run: func(cmd *cobra.Command, args []string) {
			statuses, _ := skillmgr.Status("", app.eff.ConfigDir)
			data := map[string]any{
				"version":        version.Version,
				"commit":         version.Commit,
				"build_date":     version.BuildDate,
				"os":             runtime.GOOS,
				"arch":           runtime.GOARCH,
				"server":         app.eff.Server,
				"server_source":  app.eff.ServerSource,
				"config_path":    app.eff.ConfigPath,
				"state_path":     app.eff.StatePath,
				"authenticated":  app.eff.APIKey != "",
				"api_key_source": app.eff.APIKeySource,
				"api_key":        config.MaskAPIKey(app.eff.APIKey),
				"skills":         statuses,
			}
			app.ExitCode = app.printer.Success(data, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "izhuopian %s (%s/%s)\n", version.Version, runtime.GOOS, runtime.GOARCH)
				_, _ = fmt.Fprintf(w, "Server: %s (%s)\n", app.eff.Server, app.eff.ServerSource)
				_, _ = fmt.Fprintf(w, "Config: %s\n", app.eff.ConfigPath)
				if app.eff.APIKey != "" {
					_, _ = fmt.Fprintf(w, "Auth:   %s (%s)\n", config.MaskAPIKey(app.eff.APIKey), app.eff.APIKeySource)
				} else {
					_, _ = fmt.Fprintln(w, "Auth:   not configured")
				}
				_, _ = fmt.Fprintln(w, "Skills:")
				for _, s := range statuses {
					st := "not installed"
					if s.Installed {
						st = "v" + s.InstalledVersion
						if s.Outdated {
							st += " (outdated)"
						}
					}
					_, _ = fmt.Fprintf(w, "  - %-7s %-18s %s\n", s.Name, st, s.SkillDir)
				}
			})
		},
	}

	cmd.AddCommand(updateCmd, doctorCmd)
	return cmd
}
