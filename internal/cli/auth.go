package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/client"
	"github.com/imlewc/izhuopian-cli/internal/config"
	"github.com/imlewc/izhuopian-cli/internal/output"
)

func newAuthCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage API Key authentication",
	}

	var apiKeyStdin bool
	var skipVerify bool
	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Validate and store an i琢片 API Key",
		Run: func(cmd *cobra.Command, args []string) {
			key := strings.TrimSpace(app.APIKeyFlag)
			if apiKeyStdin {
				b, err := io.ReadAll(io.LimitReader(os.Stdin, 4096))
				if err != nil {
					app.ExitCode = app.printer.Error(output.ExitError, "stdin_error", err.Error(), 0)
					return
				}
				key = strings.TrimSpace(string(b))
			} else if key == "" {
				if !app.printer.IsJSON() {
					_, _ = fmt.Fprint(app.Stderr, "Enter API Key (from https://top9.cc/api-keys): ")
				}
				line, err := bufio.NewReader(os.Stdin).ReadString('\n')
				if err != nil && err != io.EOF {
					app.ExitCode = app.printer.Error(output.ExitError, "stdin_error", err.Error(), 0)
					return
				}
				key = strings.TrimSpace(line)
			}
			if key == "" {
				app.ExitCode = app.printer.Error(output.ExitUsage, "missing_api_key", "API Key cannot be empty.", 0)
				return
			}

			var me *client.MeInfo
			if !skipVerify {
				c := client.New(app.eff.Server, key, app.Timeout)
				var err error
				me, err = c.GetMe(context.Background())
				if err != nil {
					app.failAPI(err)
					return
				}
			}

			cfg, _ := config.Load(app.eff.ConfigDir)
			cfg.APIKey = key
			if app.ServerFlag != "" {
				cfg.Server = app.eff.Server
			}
			if err := config.Save(app.eff.ConfigDir, cfg); err != nil {
				app.ExitCode = app.printer.Error(output.ExitError, "config_save_failed", err.Error(), 0)
				return
			}

			payload := map[string]any{
				"saved":      true,
				"server":     app.eff.Server,
				"config":     app.eff.ConfigPath,
				"api_key":    config.MaskAPIKey(key),
				"verified":   !skipVerify,
				"account":    me,
			}
			app.ExitCode = app.printer.Success(payload, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "Saved API Key (%s) to %s\n", config.MaskAPIKey(key), app.eff.ConfigPath)
				if me != nil {
					if me.LegacyBackend {
						_, _ = fmt.Fprintln(w, "Status: authenticated (server does not expose /api/v1/me yet)")
					} else {
						_, _ = fmt.Fprintf(w, "Account: %s | Available balance: %d (total: %d)\n", displayAccount(me), me.AvailableBalance, me.Balance)
					}
				}
			})
		},
	}
	loginCmd.Flags().BoolVar(&apiKeyStdin, "api-key-stdin", false, "Read API Key from stdin")
	loginCmd.Flags().BoolVar(&skipVerify, "no-verify", false, "Save without verifying against server")

	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Verify current API Key and display account balance",
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			me, err := c.GetMe(context.Background())
			if err != nil {
				app.failAPI(err)
				return
			}
			data := map[string]any{
				"server":         app.eff.Server,
				"api_key_source": app.eff.APIKeySource,
				"api_key":        config.MaskAPIKey(app.eff.APIKey),
				"account":        me,
			}
			app.ExitCode = app.printer.Success(data, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "Server: %s\nKey:    %s (%s)\n", app.eff.Server, config.MaskAPIKey(app.eff.APIKey), app.eff.APIKeySource)
				if me.LegacyBackend {
					_, _ = fmt.Fprintln(w, "Status: authenticated (legacy backend, balance unavailable)")
				} else {
					_, _ = fmt.Fprintf(w, "User:   %s (id=%d)\nCredits: %d available (%d total, %d reserved)\n",
						displayAccount(me), me.ID, me.AvailableBalance, me.Balance, me.ReservedBalance)
				}
			})
		},
	}

	logoutCmd := &cobra.Command{
		Use:   "logout",
		Short: "Remove the stored API Key from local config",
		Run: func(cmd *cobra.Command, args []string) {
			cfg, err := config.Load(app.eff.ConfigDir)
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitError, "config_load_failed", err.Error(), 0)
				return
			}
			cfg.APIKey = ""
			if err := config.Save(app.eff.ConfigDir, cfg); err != nil {
				app.ExitCode = app.printer.Error(output.ExitError, "config_save_failed", err.Error(), 0)
				return
			}
			app.ExitCode = app.printer.Success(map[string]any{
				"logged_out": true,
				"config":     app.eff.ConfigPath,
			}, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "Removed stored API Key from %s\n", app.eff.ConfigPath)
			})
		},
	}

	cmd.AddCommand(loginCmd, statusCmd, logoutCmd)
	return cmd
}

func displayAccount(me *client.MeInfo) string {
	if me.Username != "" {
		return me.Username
	}
	if me.Email != "" {
		return me.Email
	}
	return fmt.Sprintf("user#%d", me.ID)
}
