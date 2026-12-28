package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/imlewc/izhuopian-cli/internal/client"
	"github.com/imlewc/izhuopian-cli/internal/config"
	"github.com/imlewc/izhuopian-cli/internal/output"
	"github.com/imlewc/izhuopian-cli/internal/qrterm"
)

func newAuthCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication (WeChat QR scan or API Key)",
	}

	var apiKeyStdin bool
	var wechatQR bool
	var wechatCode string
	var newKey bool
	var openBrowser bool
	var skipVerify bool

	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Sign in via WeChat QR scan (default in terminal), 6-digit code, or API Key",
		Run: func(cmd *cobra.Command, args []string) {
			key := strings.TrimSpace(app.APIKeyFlag)
			code := strings.TrimSpace(wechatCode)
			isTTY := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd()))

			switch {
			case apiKeyStdin:
				b, err := io.ReadAll(io.LimitReader(os.Stdin, 4096))
				if err != nil {
					app.ExitCode = app.printer.Error(output.ExitError, "stdin_error", err.Error(), 0)
					return
				}
				key = strings.TrimSpace(string(b))
				if key == "" {
					app.ExitCode = app.printer.Error(output.ExitUsage, "missing_api_key", "API Key cannot be empty.", 0)
					return
				}
				saveAndFinishAPIKey(app, key, skipVerify, "api_key_stdin", nil, false)

			case key != "":
				saveAndFinishAPIKey(app, key, skipVerify, "api_key_flag", nil, false)

			case code != "":
				c := client.New(app.eff.Server, "", app.Timeout)
				session, err := c.LoginWechatCode(context.Background(), code)
				if err != nil {
					app.failAPI(err)
					return
				}
				finishSessionLogin(app, c, session, newKey, skipVerify, "wechat_code")

			case wechatQR || (isTTY && !app.printer.IsJSON()):
				c := client.New(app.eff.Server, "", app.Timeout)
				qrInfo, err := c.CreateWechatQR(context.Background())
				if err != nil {
					app.failAPI(err)
					return
				}

				_, _ = fmt.Fprintln(app.Stderr, "请使用微信扫描下方二维码登录 i琢片（首次扫码会自动关注公众号并创建/复用 CLI API Key）：")
				if strings.TrimSpace(qrInfo.QRURL) != "" {
					if rendered, rErr := qrterm.Render(qrInfo.QRURL); rErr == nil {
						_, _ = fmt.Fprint(app.Stderr, "\n"+rendered+"\n")
					}
				}
				if qrInfo.ImageURL != "" {
					_, _ = fmt.Fprintf(app.Stderr, "二维码图片链接（终端显示变形时可直接打开）：%s\n", qrInfo.ImageURL)
				}
				if openBrowser || strings.TrimSpace(qrInfo.QRURL) == "" {
					if qrInfo.ImageURL != "" {
						_ = tryOpenBrowser(qrInfo.ImageURL)
					}
				}

				expireSec := qrInfo.ExpireIn
				if expireSec <= 0 {
					expireSec = 300
				}
				deadline := time.Now().Add(time.Duration(expireSec) * time.Second)
				_, _ = fmt.Fprintf(app.Stderr, "等待扫码中（有效期 %ds）...\n", expireSec)

				for {
					if time.Now().After(deadline) {
						app.ExitCode = app.printer.Error(output.ExitError, "qr_expired", "WeChat login QR code expired. Run `izhuopian auth login` again.", 0)
						return
					}
					time.Sleep(2 * time.Second)
					poll, err := c.PollWechatQR(context.Background(), qrInfo.Scene)
					if err != nil {
						continue
					}
					switch strings.ToLower(strings.TrimSpace(poll.Status)) {
					case "success":
						if poll.Auth == nil || strings.TrimSpace(poll.Auth.Token) == "" {
							app.ExitCode = app.printer.Error(output.ExitError, "login_failed", "login succeeded without session token", 0)
							return
						}
						finishSessionLogin(app, c, poll.Auth, newKey, skipVerify, "wechat_qr")
						return
					case "expired":
						app.ExitCode = app.printer.Error(output.ExitError, "qr_expired", "WeChat login QR code expired. Run `izhuopian auth login` again.", 0)
						return
					}
				}

			default:
				// If user piped something directly without --api-key-stdin, keep backwards compatibility for non-interactive key paste.
				if !isTTY {
					app.ExitCode = app.printer.Error(
						output.ExitUsage,
						"non_interactive_login",
						"Non-interactive login requires --api-key <key>, --stdin, --wechat-code <6-digit>, or --wechat.",
						0,
					)
					return
				}
				_, _ = fmt.Fprint(app.Stderr, "Enter API Key (from https://top9.cc/api-keys): ")
				line, err := bufio.NewReader(os.Stdin).ReadString('\n')
				if err != nil && err != io.EOF {
					app.ExitCode = app.printer.Error(output.ExitError, "stdin_error", err.Error(), 0)
					return
				}
				key = strings.TrimSpace(line)
				if key == "" {
					app.ExitCode = app.printer.Error(output.ExitUsage, "missing_api_key", "API Key cannot be empty.", 0)
					return
				}
				saveAndFinishAPIKey(app, key, skipVerify, "api_key_prompt", nil, false)
			}
		},
	}
	loginCmd.Flags().BoolVar(&apiKeyStdin, "stdin", false, "Read API Key from stdin")
	loginCmd.Flags().BoolVar(&apiKeyStdin, "api-key-stdin", false, "Alias for --stdin")
	loginCmd.Flags().BoolVar(&wechatQR, "wechat", false, "Sign in by scanning a WeChat Official Account QR code in the terminal")
	loginCmd.Flags().StringVar(&wechatCode, "wechat-code", "", "Sign in with a 6-digit code from the i琢片 WeChat Official Account")
	loginCmd.Flags().BoolVar(&newKey, "new-key", false, "Always create a new API Key instead of reusing an existing CLI key")
	loginCmd.Flags().BoolVar(&openBrowser, "open-browser", false, "Also open the WeChat QR image URL in the default browser")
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

func finishSessionLogin(app *App, c *client.Client, session *client.AuthSessionResponse, forceNew, skipVerify bool, method string) {
	hostname, _ := os.Hostname()
	keyName := "izhuopian-cli"
	if strings.TrimSpace(hostname) != "" {
		keyName = fmt.Sprintf("izhuopian-cli (%s)", strings.TrimSpace(hostname))
	}
	rec, reused, err := c.EnsureCLIAPIKey(context.Background(), session.Token, keyName, forceNew)
	if err != nil {
		app.failAPI(err)
		return
	}
	fallbackMe := &client.MeInfo{
		Authenticated:    true,
		ID:               session.UserID,
		Username:         session.Username,
		Email:            session.Email,
		Balance:          session.Balance,
		AvailableBalance: session.AvailableBalance,
	}
	saveAndFinishAPIKey(app, rec.Key, skipVerify, method, fallbackMe, reused)
}

func saveAndFinishAPIKey(app *App, key string, skipVerify bool, method string, fallbackMe *client.MeInfo, reusedKey bool) {
	me := fallbackMe
	if !skipVerify {
		c := client.New(app.eff.Server, key, app.Timeout)
		verified, err := c.GetMe(context.Background())
		if err != nil {
			app.failAPI(err)
			return
		}
		me = verified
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
		"method":     method,
		"reused_key": reusedKey,
		"server":     app.eff.Server,
		"config":     app.eff.ConfigPath,
		"api_key":    config.MaskAPIKey(key),
		"verified":   !skipVerify,
		"account":    me,
	}
	app.ExitCode = app.printer.Success(payload, func(w io.Writer) {
		keyAction := "Saved"
		if reusedKey {
			keyAction = "Reused & saved"
		}
		_, _ = fmt.Fprintf(w, "%s API Key (%s) to %s\n", keyAction, config.MaskAPIKey(key), app.eff.ConfigPath)
		if me != nil {
			if me.LegacyBackend {
				_, _ = fmt.Fprintln(w, "Status: authenticated (server does not expose /api/v1/me yet)")
			} else {
				_, _ = fmt.Fprintf(w, "Account: %s | Available balance: %d (total: %d)\n", displayAccount(me), me.AvailableBalance, me.Balance)
			}
		}
	})
}

func tryOpenBrowser(targetURL string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", targetURL).Start()
	case "linux":
		return exec.Command("xdg-open", targetURL).Start()
	default:
		return nil
	}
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
