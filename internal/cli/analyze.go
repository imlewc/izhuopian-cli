package cli

import (
	"bufio"
	"context"
	"encoding/json"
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
	var mode string
	var includeTranscript bool
	var savePath string
	var fromFile string
	var outDir string

	cmd := &cobra.Command{
		Use:   "analyze [url_or_share_text...]",
		Short: "Submit one or more video analysis tasks (Douyin, Xiaohongshu, Bilibili, X)",
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			mode = strings.ToLower(strings.TrimSpace(mode))
			if mode == "" {
				mode = "full"
			}
			if mode != "full" && mode != "transcript_only" {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_mode", "invalid --mode (expected full or transcript_only)", 0)
				return
			}
			if pollInterval < time.Second {
				pollInterval = time.Second
			}

			var inputs []string
			for _, a := range args {
				if trimmed := strings.TrimSpace(a); trimmed != "" {
					inputs = append(inputs, trimmed)
				}
			}
			if strings.TrimSpace(fromFile) != "" {
				fileInputs, err := readURLsFromFile(fromFile)
				if err != nil {
					app.ExitCode = app.printer.Error(output.ExitUsage, "read_file_failed", err.Error(), 0)
					return
				}
				inputs = append(inputs, fileInputs...)
			}
			if len(inputs) == 0 {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_argument", "provide at least one video URL/share text or --from-file", 0)
				return
			}

			if len(inputs) > 1 || strings.TrimSpace(fromFile) != "" {
				runBatchAnalyze(app, c, inputs, mode, force, wait, pollInterval, waitTimeout, includeTranscript, outDir)
				return
			}

			sub, err := c.SubmitAnalysisWithOptions(context.Background(), inputs[0], client.SubmitOptions{
				Mode:           mode,
				ForceReanalyze: force,
			})
			if err != nil {
				app.failAPI(err)
				return
			}

			if !wait {
				data := map[string]any{
					"message":       sub.Message,
					"reused":        sub.Reused,
					"extracted_url": sub.ExtractedURL,
					"mode":          mode,
					"analysis":      sub.Analysis,
				}
				app.ExitCode = app.printer.Success(data, func(w io.Writer) {
					_, _ = fmt.Fprintf(w, "Task submitted: id=%d task_id=%s status=%s reused=%t mode=%s\n",
						sub.Analysis.ID, sub.Analysis.TaskID, sub.Analysis.Status, sub.Reused, mode)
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

			savedTo := strings.TrimSpace(savePath)
			if savedTo == "" && strings.TrimSpace(outDir) != "" {
				name := detail.TaskID
				if name == "" {
					name = fmt.Sprintf("analysis_%d", detail.ID)
				}
				savedTo = filepath.Join(outDir, name+".md")
			}
			if savedTo != "" {
				if err := writeMarkdownFile(savedTo, formatAnalysisMarkdown(detail, includeTranscript)); err != nil {
					app.ExitCode = app.printer.Error(output.ExitError, "save_failed", err.Error(), 0)
					return
				}
			}

			payload := map[string]any{
				"reused":        sub.Reused,
				"extracted_url": sub.ExtractedURL,
				"mode":          mode,
				"analysis":      detail,
			}
			if savedTo != "" {
				payload["saved_to"] = savedTo
			}
			app.ExitCode = app.printer.Success(payload, func(w io.Writer) {
				_, _ = io.WriteString(w, formatAnalysisMarkdown(detail, includeTranscript))
				if savedTo != "" {
					_, _ = fmt.Fprintf(app.Stderr, "\nSaved to %s\n", savedTo)
				}
			})
		},
	}

	cmd.Flags().BoolVar(&wait, "wait", false, "Wait until the analysis completes or fails")
	cmd.Flags().DurationVar(&pollInterval, "poll-interval", 4*time.Second, "Polling interval when --wait is set")
	cmd.Flags().DurationVar(&waitTimeout, "wait-timeout", 10*time.Minute, "Maximum wait duration when --wait is set")
	cmd.Flags().BoolVar(&force, "force", false, "Force fresh analysis instead of reusing an existing result")
	cmd.Flags().StringVar(&mode, "mode", "full", "Analysis mode: full or transcript_only")
	cmd.Flags().BoolVar(&includeTranscript, "transcript", false, "Include full transcript in text/Markdown output")
	cmd.Flags().StringVar(&savePath, "save", "", "Save Markdown output to file path (single URL)")
	cmd.Flags().StringVar(&fromFile, "from-file", "", "Read video URLs/share texts from file (one per line)")
	cmd.Flags().StringVar(&outDir, "out-dir", "", "Save Markdown files and index.json into directory")
	return cmd
}

func runBatchAnalyze(app *App, c *client.Client, inputs []string, mode string, force, wait bool, pollInterval, waitTimeout time.Duration, includeTranscript bool, outDir string) {
	var allItems []client.BatchSubmitItem
	totalReused := 0
	totalFailed := 0

	for i := 0; i < len(inputs); i += 20 {
		end := i + 20
		if end > len(inputs) {
			end = len(inputs)
		}
		res, err := c.BatchSubmitAnalyses(context.Background(), inputs[i:end], mode, force)
		if err != nil {
			app.failAPI(err)
			return
		}
		totalReused += res.Reused
		totalFailed += res.Failed
		allItems = append(allItems, res.Items...)
	}

	var taskIDs []string
	var analysisIDs []uint64
	details := make(map[string]*client.AnalysisDetail)
	for i := range allItems {
		item := &allItems[i]
		if item.Error != "" {
			continue
		}
		if item.Analysis.TaskID != "" {
			tid := item.Analysis.TaskID
			taskIDs = append(taskIDs, tid)
			cp := item.Analysis
			details[tid] = &cp
		} else if item.Analysis.ID > 0 {
			analysisIDs = append(analysisIDs, item.Analysis.ID)
		}
	}

	if wait && (len(taskIDs) > 0 || len(analysisIDs) > 0) {
		deadline := time.Now().Add(waitTimeout)
		for {
			pending := false
			for _, tid := range taskIDs {
				d := details[tid]
				if d == nil || !isTerminalStatus(d.Status) {
					pending = true
					break
				}
			}
			if !pending && len(analysisIDs) == 0 {
				break
			}
			if time.Now().After(deadline) {
				break
			}
			for i := 0; i < len(taskIDs); i += 50 {
				end := i + 50
				if end > len(taskIDs) {
					end = len(taskIDs)
				}
				qRes, err := c.BatchQueryAnalyses(context.Background(), nil, taskIDs[i:end])
				if err != nil {
					if client.IsAuthError(err) || client.IsInsufficientBalance(err) {
						app.failAPI(err)
						return
					}
					continue
				}
				for j := range qRes.Items {
					d := qRes.Items[j]
					if d.TaskID != "" {
						cp := d
						details[d.TaskID] = &cp
					}
				}
			}
			if len(analysisIDs) > 0 {
				qRes, err := c.BatchQueryAnalyses(context.Background(), analysisIDs, nil)
				if err == nil {
					for j := range qRes.Items {
						d := qRes.Items[j]
						if d.TaskID != "" {
							cp := d
							details[d.TaskID] = &cp
							taskIDs = append(taskIDs, d.TaskID)
						}
					}
					analysisIDs = nil
				}
			}
			if !app.printer.IsJSON() {
				done := 0
				for _, tid := range taskIDs {
					if d := details[tid]; d != nil && isTerminalStatus(d.Status) {
						done++
					}
				}
				_, _ = fmt.Fprintf(app.Stderr, "[batch] %d/%d completed\n", done, len(taskIDs))
			}
			allDone := true
			for _, tid := range taskIDs {
				if d := details[tid]; d == nil || !isTerminalStatus(d.Status) {
					allDone = false
					break
				}
			}
			if allDone {
				break
			}
			time.Sleep(pollInterval)
		}
	}

	var results []*client.AnalysisDetail
	for _, tid := range taskIDs {
		if d := details[tid]; d != nil {
			results = append(results, d)
		}
	}

	if strings.TrimSpace(outDir) != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			app.ExitCode = app.printer.Error(output.ExitError, "save_failed", err.Error(), 0)
			return
		}
		for i, d := range results {
			if d.Status != "completed" {
				continue
			}
			fileName := fmt.Sprintf("%02d_%s.md", i+1, d.TaskID)
			_ = writeMarkdownFile(filepath.Join(outDir, fileName), formatAnalysisMarkdown(d, includeTranscript || mode == "transcript_only"))
		}
		idxBytes, _ := json.MarshalIndent(map[string]any{
			"mode":    mode,
			"total":   len(inputs),
			"reused":  totalReused,
			"failed":  totalFailed,
			"results": results,
		}, "", "  ")
		_ = os.WriteFile(filepath.Join(outDir, "index.json"), idxBytes, 0o644)
	}

	payload := map[string]any{
		"mode":    mode,
		"total":   len(inputs),
		"reused":  totalReused,
		"failed":  totalFailed,
		"items":   allItems,
		"results": results,
	}
	if strings.TrimSpace(outDir) != "" {
		payload["out_dir"] = outDir
	}
	app.ExitCode = app.printer.Success(payload, func(w io.Writer) {
		_, _ = fmt.Fprintf(w, "Batch processed %d video(s) (reused=%d, submit_failed=%d):\n", len(inputs), totalReused, totalFailed)
		for i, d := range results {
			title := strings.TrimSpace(d.Title)
			if title == "" {
				title = d.URL
			}
			_, _ = fmt.Fprintf(w, "%d. [%s] %s (%s)\n", i+1, d.Status, title, d.TaskID)
		}
		if strings.TrimSpace(outDir) != "" {
			_, _ = fmt.Fprintf(w, "\nSaved corpus to %s\n", outDir)
		}
	})
}

func readURLsFromFile(p string) ([]string, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var urls []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	return urls, sc.Err()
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
		b.WriteString("- **Task ID**: " + d.TaskID + "\n")
	}
	if d.Status != "" {
		b.WriteString("- **Status**: " + d.Status + "\n")
	}
	if d.Keywords != "" {
		b.WriteString("- **Keywords**: " + d.Keywords + "\n")
	}
	if d.Summary != "" {
		b.WriteString("\n## Summary\n\n" + strings.TrimSpace(d.Summary) + "\n")
	} else if d.AIResponse != "" {
		b.WriteString("\n## AI Response\n\n" + strings.TrimSpace(d.AIResponse) + "\n")
	}
	if includeTranscript && strings.TrimSpace(d.TranscriptionText) != "" {
		b.WriteString("\n## Transcript\n\n" + strings.TrimSpace(d.TranscriptionText) + "\n")
	}
	return b.String()
}

func writeMarkdownFile(targetPath, content string) error {
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return fmt.Errorf("create parent dir: %w", err)
	}
	return os.WriteFile(targetPath, []byte(content), 0o644)
}
