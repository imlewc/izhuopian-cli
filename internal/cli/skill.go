package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/output"
	"github.com/imlewc/izhuopian-cli/internal/skillmgr"
	"github.com/imlewc/izhuopian-cli/skills"
)

func newSkillCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Install, inspect, read, or remove the embedded AI Agent Skill",
	}

	var target, customDir string
	var syncOnly bool
	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Install or sync embedded izhuopian skill files into AI Agent directories",
		Run: func(cmd *cobra.Command, args []string) {
			res, err := skillmgr.Install(skillmgr.InstallOptions{
				Target:    target,
				CustomDir: customDir,
				SyncOnly:  syncOnly,
				ConfigDir: app.eff.ConfigDir,
			})
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitError, "skill_install_failed", err.Error(), 0)
				return
			}
			app.ExitCode = app.printer.Success(res, func(w io.Writer) {
				if res.Skipped {
					_, _ = fmt.Fprintln(w, "No existing izhuopian skill installations to sync.")
					return
				}
				for _, d := range res.Installed {
					_, _ = fmt.Fprintf(w, "Installed izhuopian skill v%s -> %s\n", res.Version, d)
				}
			})
		},
	}
	installCmd.Flags().StringVar(&target, "target", "auto", "Target: auto, all, or comma-separated agents,claude,codex,gemini")
	installCmd.Flags().StringVar(&customDir, "dir", "", "Install into a custom directory")
	installCmd.Flags().BoolVar(&syncOnly, "sync", false, "Only refresh already-installed skill directories")

	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Check installed skill directories and versions",
		Run: func(cmd *cobra.Command, args []string) {
			statuses, err := skillmgr.Status("", app.eff.ConfigDir)
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitError, "skill_status_failed", err.Error(), 0)
				return
			}
			app.ExitCode = app.printer.Success(statuses, func(w io.Writer) {
				for _, s := range statuses {
					state := "not installed"
					if s.Installed {
						state = "v" + s.InstalledVersion
						if s.Outdated {
							state += " (outdated -> v" + s.EmbeddedVersion + ")"
						}
					}
					_, _ = fmt.Fprintf(w, "- %-7s %-18s %s\n", s.Name, state, s.SkillDir)
				}
			})
		},
	}

	readCmd := &cobra.Command{
		Use:   "read [relative-path]",
		Short: "Print embedded SKILL.md (or reference file) directly",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			rel := "SKILL.md"
			if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
				rel = args[0]
			}
			data, err := skills.Read(rel)
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitError, "skill_read_failed", err.Error(), 0)
				return
			}
			if app.JSONFlag {
				app.ExitCode = app.printer.Success(map[string]any{
					"path":    rel,
					"content": string(data),
				}, nil)
				return
			}
			_, _ = app.Stdout.Write(data)
		},
	}

	var rmTarget string
	uninstallCmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove installed izhuopian skill directories",
		Run: func(cmd *cobra.Command, args []string) {
			removed, err := skillmgr.Uninstall("", app.eff.ConfigDir, rmTarget)
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitError, "skill_uninstall_failed", err.Error(), 0)
				return
			}
			app.ExitCode = app.printer.Success(map[string]any{"removed": removed}, func(w io.Writer) {
				if len(removed) == 0 {
					_, _ = fmt.Fprintln(w, "No installed izhuopian skill directories found.")
					return
				}
				for _, d := range removed {
					_, _ = fmt.Fprintf(w, "Removed %s\n", d)
				}
			})
		},
	}
	uninstallCmd.Flags().StringVar(&rmTarget, "target", "all", "Target to remove: all, or comma-separated agents,claude,codex,gemini")

	cmd.AddCommand(installCmd, statusCmd, readCmd, uninstallCmd)
	return cmd
}
