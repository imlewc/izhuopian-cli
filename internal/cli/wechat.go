package cli

import (
	"context"
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/client"
	"github.com/imlewc/izhuopian-cli/internal/output"
)

func newWechatCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wechat",
		Short: "Search and analyze WeChat Official Account articles",
	}

	var sortMode string
	var offset int
	searchCmd := &cobra.Command{
		Use:   "search <keyword>",
		Short: "Search WeChat Official Account articles",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			sortCode := "_0"
			switch strings.ToLower(strings.TrimSpace(sortMode)) {
			case "", "default", "_0":
				sortCode = "_0"
			case "latest", "_2":
				sortCode = "_2"
			case "hot", "_4":
				sortCode = "_4"
			default:
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_sort", "invalid --sort (default, latest, hot)", 0)
				return
			}
			res, err := c.SearchWechatArticles(context.Background(), args[0], offset, sortCode)
			if err != nil {
				app.failAPI(err)
				return
			}
			app.ExitCode = app.printer.Success(res, func(w io.Writer) {
				b, _ := json.MarshalIndent(res, "", "  ")
				_, _ = w.Write(append(b, '\n'))
			})
		},
	}
	searchCmd.Flags().StringVar(&sortMode, "sort", "default", "Sort mode: default, latest, or hot")
	searchCmd.Flags().IntVar(&offset, "offset", 0, "Pagination offset")

	var templateID uint64
	var customPrompt string
	var wait bool
	var savePath string
	analyzeCmd := &cobra.Command{
		Use:   "analyze <article_url...>",
		Short: "Analyze 1 to 5 WeChat Official Account articles",
		Args:  cobra.RangeArgs(1, 5),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			var tidPtr *uint64
			if templateID > 0 {
				tidPtr = &templateID
			}
			res, err := c.CreateWechatAnalysis(context.Background(), args, tidPtr, customPrompt)
			if err != nil {
				app.failAPI(err)
				return
			}
			idVal := uint64FromAny(res["id"])
			statusVal := strFromAny(res["status"])
			if wait && idVal > 0 && !isTerminalStatus(statusVal) {
				deadline := time.Now().Add(10 * time.Minute)
				for time.Now().Before(deadline) {
					time.Sleep(4 * time.Second)
					polled, pErr := c.GetWechatAnalysis(context.Background(), idVal)
					if pErr == nil {
						res = polled
						if isTerminalStatus(strFromAny(res["status"])) {
							break
						}
					} else if client.IsAuthError(pErr) || client.IsInsufficientBalance(pErr) {
						app.failAPI(pErr)
						return
					}
				}
			}
			if strings.TrimSpace(savePath) != "" {
				content := firstStr(strFromAny(res["reportMd"]), strFromAny(res["summary"]), strFromAny(res["result"]))
				if content != "" {
					_ = writeMarkdownFile(savePath, content)
				}
			}
			app.ExitCode = app.printer.Success(res, func(w io.Writer) {
				b, _ := json.MarshalIndent(res, "", "  ")
				_, _ = w.Write(append(b, '\n'))
			})
		},
	}
	analyzeCmd.Flags().Uint64Var(&templateID, "template-id", 0, "Prompt template ID")
	analyzeCmd.Flags().StringVar(&customPrompt, "prompt", "", "Custom analysis prompt")
	analyzeCmd.Flags().BoolVar(&wait, "wait", false, "Wait until analysis finishes")
	analyzeCmd.Flags().StringVarP(&savePath, "save", "o", "", "Save Markdown report to file")

	getCmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get status and result of a WeChat article analysis",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_argument", "analysis id must be a positive integer", 0)
				return
			}
			res, err := c.GetWechatAnalysis(context.Background(), id)
			if err != nil {
				app.failAPI(err)
				return
			}
			app.ExitCode = app.printer.Success(res, func(w io.Writer) {
				b, _ := json.MarshalIndent(res, "", "  ")
				_, _ = w.Write(append(b, '\n'))
			})
		},
	}

	var page, pageSize int
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List recent WeChat article analyses",
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			res, err := c.ListWechatAnalyses(context.Background(), page, pageSize)
			if err != nil {
				app.failAPI(err)
				return
			}
			app.ExitCode = app.printer.Success(res, func(w io.Writer) {
				b, _ := json.MarshalIndent(res, "", "  ")
				_, _ = w.Write(append(b, '\n'))
			})
		},
	}
	listCmd.Flags().IntVar(&page, "page", 1, "Page number")
	listCmd.Flags().IntVar(&pageSize, "page-size", 10, "Items per page")

	askCmd := &cobra.Command{
		Use:   "ask <analysis_id> <question>",
		Short: "Ask a follow-up question on a WeChat article analysis",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_argument", "analysis id must be a positive integer", 0)
				return
			}
			var onToken func(string)
			if !app.printer.IsJSON() {
				onToken = func(chunk string) {
					_, _ = io.WriteString(app.Stdout, chunk)
				}
			}
			res, err := c.AskWechatAnalysisStream(context.Background(), id, args[1], onToken)
			if err != nil {
				app.failAPI(err)
				return
			}
			if !app.printer.IsJSON() {
				_, _ = io.WriteString(app.Stdout, "\n")
				app.ExitCode = output.ExitOK
				return
			}
			app.ExitCode = app.printer.Success(res, nil)
		},
	}

	cmd.AddCommand(searchCmd, analyzeCmd, getCmd, listCmd, askCmd)
	return cmd
}

func uint64FromAny(v any) uint64 {
	switch n := v.(type) {
	case float64:
		if n > 0 {
			return uint64(n)
		}
	case int64:
		if n > 0 {
			return uint64(n)
		}
	case uint64:
		return n
	}
	return 0
}

func strFromAny(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
