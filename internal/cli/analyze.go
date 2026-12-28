package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/client"
	"github.com/imlewc/izhuopian-cli/internal/output"
)

func newAnalyzeCmd(app *App) *cobra.Command {
	var wait bool
	var pollInterval time.Duration
	var waitTimeout time.Duration
	var force bool
	var includeTranscript bool
	var savePath string

	cmd := &cobra.Command{
		Use:   "analyze <url_or_share_text>",
		Short: "Submit a video analysis task (Douyin, Xiaohongshu, Bilibili, X)",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			input := strings.TrimSpace(args[0])
			if input == "" {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_argument", "video URL or share text must not be empty", 0)
				return
			}
			if pollInterval < time.Second {
				pollInterval = time.Second
			}

			sub, err := c.SubmitAnalysis(context.Background(), input, force)
			if err != nil {
				app.failAPI(err)
				return
			}

			if !wait {
				data := map[string]any{
					"message":       sub.Message,
					"reused":        sub.Reused,
					"extracted_url": sub.ExtractedURL,
					"analysis":      sub.Analysis,
				}
				app.ExitCode = app.printer.Success(data, func(w io.Writer) {
					_, _ = fmt.Fprintf(w, "Task submitted: id=%d task_id=%s status=%s reused=%t\n",
						sub.Analysis.ID, sub.Analysis.TaskID, sub.Analysis.Status, sub.Reused)
					if sub.Analysis.TaskID != "" {
						_, _ = fmt.Fprintf(w, "Check result:   izhuopian tasks get %s\n", sub.Analysis.TaskID)
					}
				})
				return
			}

			detail := &sub.Analysis
			if !isTerminalStatus(detail.Status) {
				deadline := time.Now().Add(waitTimeout)
				lastStage := ""
				for {
					if time.Now().After(deadline) {
						app.ExitCode = app.printer.Error(output.ExitError, "wait_timeout",
							fmt.Sprintf("timed out waiting for task %s (last status: %s)", detail.TaskID, detail.Status), 0)
						return
					}
					if !app.printer.IsJSON() {
						stage := detail.Status
						if detail.ProgressStage != "" {
							stage = detail.ProgressStage
						}
						if stage != lastStage {
							_, _ = fmt.Fprintf(app.Stderr, "[%s] %d%% %s\n", stage, detail.ProgressPercent, detail.ProgressMessage)
							lastStage = stage
						}
					}
					time.Sleep(pollInterval)
					polled, err := c.GetTaskDetail(context.Background(), detail.TaskID, detail.ID)
					if err != nil {
						if client.IsAuthError(err) || client.IsInsufficientBalance(err) {
							app.failAPI(err)
							return
						}
						// Transient poll error; continue until waitTimeout.
						continue
					}
					detail = polled
					if isTerminalStatus(detail.Status) {
						break
					}
				}
			}

			if detail.Status == "failed" {
				msg := strings.TrimSpace(detail.ErrorMessage)
				if msg == "" {
					msg = fmt.Sprintf("analysis task %s failed", detail.TaskID)
				}
				app.ExitCode = app.printer.Error(output.ExitError, "analysis_failed", msg, 0)
				return
			}

			if strings.TrimSpace(savePath) != "" {
				if err := writeMarkdownFile(savePath, formatAnalysisMarkdown(detail, includeTranscript)); err != nil {
					app.ExitCode = app.printer.Error(output.ExitError, "save_failed", err.Error(), 0)
					return
				}
			}

			payload := map[string]any{
				"reused":        sub.Reused,
				"extracted_url": sub.ExtractedURL,
				"analysis":      detail,
			}
			if strings.TrimSpace(savePath) != "" {
				payload["saved_to"] = savePath
			}
			app.ExitCode = app.printer.Success(payload, func(w io.Writer) {
				_, _ = io.WriteString(w, formatAnalysisMarkdown(detail, includeTranscript))
				if strings.TrimSpace(savePath) != "" {
					_, _ = fmt.Fprintf(app.Stderr, "\nSaved to %s\n", savePath)
				}
			})
		},
	}

	cmd.Flags().BoolVar(&wait, "wait", false, "Wait until the analysis completes or fails")
	cmd.Flags().DurationVar(&pollInterval, "poll-interval", 4*time.Second, "Polling interval when --wait is set")
	cmd.Flags().DurationVar(&waitTimeout, "wait-timeout", 10*time.Minute, "Maximum wait duration when --wait is set")
	cmd.Flags().BoolVar(&force, "force", false, "Force fresh analysis instead of reusing an existing result")
	cmd.Flags().BoolVar(&includeTranscript, "transcript", false, "Include full transcript in text/Markdown output")
	cmd.Flags().StringVar(&savePath, "save", "", "Save Markdown output to file path")
	return cmd
}

func isTerminalStatus(status string) bool {
	s := strings.ToLower(strings.TrimSpace(status))
	return s == "completed" || s == "failed"
}

func formatAnalysisMarkdown(d *client.AnalysisDetail, includeTranscript bool) string {
	var b strings.Builder
	title := strings.TrimSpace(d.Title)
	if title == "" {
		title = fmt.Sprintf("Video Analysis %s", d.TaskID)
	}
	b.WriteString("# " + title + "\n\n")
	if d.URL != "" {
		b.WriteString("- **URL**: " + d.URL + "\n")
	}
	if d.Author != "" {
		b.WriteString("- **Author**: " + d.Author + "\n")
	}
	if d.TaskID != "" {
		b.WriteString("- **Task ID**: `" + d.TaskID + "`\n")
	}
	b.WriteString("- **Status**: " + d.Status + "\n")
	if len(d.Tags) > 0 {
		b.WriteString("- **Tags**: " + strings.Join(d.Tags, ", ") + "\n")
	}
	if d.ProcessedAt != "" {
		b.WriteString("- **Processed At**: " + d.ProcessedAt + "\n")
	}
	b.WriteString("\n")

	if strings.TrimSpace(d.Summary) != "" {
		b.WriteString("## Summary\n\n" + strings.TrimSpace(d.Summary) + "\n\n")
	} else if strings.TrimSpace(d.AIResponse) != "" {
		b.WriteString("## AI Response\n\n" + strings.TrimSpace(d.AIResponse) + "\n\n")
	}
	if includeTranscript && strings.TrimSpace(d.TranscriptionText) != "" {
		b.WriteString("## Transcript\n\n" + strings.TrimSpace(d.TranscriptionText) + "\n\n")
	} else if strings.TrimSpace(d.Summary) == "" && strings.TrimSpace(d.AIResponse) == "" && strings.TrimSpace(d.TranscriptionText) != "" {
		b.WriteString("## Transcript\n\n" + strings.TrimSpace(d.TranscriptionText) + "\n\n")
	}
	return b.String()
}

func writeMarkdownFile(targetPath, content string) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}
	if err := os.WriteFile(targetPath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", targetPath, err)
	}
	return nil
}
