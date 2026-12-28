package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/client"
	"github.com/imlewc/izhuopian-cli/internal/output"
)

func newTopicCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "topic",
		Short: "Generate WeChat Markdown articles from trending Douyin topic videos",
	}

	var count int
	var sortType string
	var publishTime string
	var duration string
	var wait bool
	var pollInterval time.Duration
	var waitTimeout time.Duration
	var savePath string

	createCmd := &cobra.Command{
		Use:   "create <topic>",
		Short: "Create a Douyin topic-to-article job",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			job, err := c.CreateTopicArticle(context.Background(), client.TopicArticleCreateRequest{
				Topic:          strings.TrimSpace(args[0]),
				Count:          count,
				SortType:       sortType,
				PublishTime:    publishTime,
				FilterDuration: duration,
			})
			if err != nil {
				app.failAPI(err)
				return
			}
			if wait && !isTerminalStatus(job.Status) {
				deadline := time.Now().Add(waitTimeout)
				if pollInterval < time.Second {
					pollInterval = time.Second
				}
				for !isTerminalStatus(job.Status) && time.Now().Before(deadline) {
					if !app.printer.IsJSON() {
						_, _ = fmt.Fprintf(app.Stderr, "[%s] %d%% %s\n", job.Stage, job.ProgressPercent, job.ProgressMessage)
					}
					time.Sleep(pollInterval)
					polled, pErr := c.GetTopicArticle(context.Background(), job.ID)
					if pErr == nil {
						job = polled
					} else if client.IsAuthError(pErr) || client.IsInsufficientBalance(pErr) {
						app.failAPI(pErr)
						return
					}
				}
			}
			if strings.TrimSpace(savePath) != "" && strings.TrimSpace(job.ArticleMD) != "" {
				if err := writeMarkdownFile(savePath, job.ArticleMD); err != nil {
					app.ExitCode = app.printer.Error(output.ExitError, "save_failed", err.Error(), 0)
					return
				}
			}
			app.ExitCode = app.printer.Success(job, func(w io.Writer) {
				if job.ArticleMD != "" {
					_, _ = io.WriteString(w, job.ArticleMD)
					if !strings.HasSuffix(job.ArticleMD, "\n") {
						_, _ = io.WriteString(w, "\n")
					}
					if strings.TrimSpace(savePath) != "" {
						_, _ = fmt.Fprintf(app.Stderr, "\nSaved article to %s\n", savePath)
					}
				} else {
					_, _ = fmt.Fprintf(w, "Topic job #%d status=%s progress=%d%% %s\n", job.ID, job.Status, job.ProgressPercent, job.ProgressMessage)
				}
			})
		},
	}
	createCmd.Flags().IntVar(&count, "count", 5, "Number of Douyin videos to research")
	createCmd.Flags().StringVar(&sortType, "sort", "", "Douyin search sort_type")
	createCmd.Flags().StringVar(&publishTime, "publish-time", "", "Douyin search publish_time filter")
	createCmd.Flags().StringVar(&duration, "duration", "", "Douyin search filter_duration")
	createCmd.Flags().BoolVar(&wait, "wait", true, "Wait until the article job finishes")
	createCmd.Flags().DurationVar(&pollInterval, "poll-interval", 5*time.Second, "Polling interval")
	createCmd.Flags().DurationVar(&waitTimeout, "wait-timeout", 15*time.Minute, "Max wait duration")
	createCmd.Flags().StringVarP(&savePath, "save", "o", "", "Save generated article Markdown to path")

	var getSave string
	getCmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get status or Markdown result of a topic article job",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_argument", "job id must be a positive integer", 0)
				return
			}
			job, err := c.GetTopicArticle(context.Background(), id)
			if err != nil {
				app.failAPI(err)
				return
			}
			if strings.TrimSpace(getSave) != "" && strings.TrimSpace(job.ArticleMD) != "" {
				_ = writeMarkdownFile(getSave, job.ArticleMD)
			}
			app.ExitCode = app.printer.Success(job, func(w io.Writer) {
				if job.ArticleMD != "" {
					_, _ = io.WriteString(w, job.ArticleMD+"\n")
				} else {
					_, _ = fmt.Fprintf(w, "Topic job #%d (%s): %s %d%% %s\n", job.ID, job.Topic, job.Status, job.ProgressPercent, job.ProgressMessage)
				}
			})
		},
	}
	getCmd.Flags().StringVarP(&getSave, "save", "o", "", "Save generated article Markdown to path")

	var page, pageSize int
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List recent topic article jobs",
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			res, err := c.ListTopicArticles(context.Background(), page, pageSize)
			if err != nil {
				app.failAPI(err)
				return
			}
			app.ExitCode = app.printer.Success(res, func(w io.Writer) {
				for _, j := range res.Jobs {
					_, _ = fmt.Fprintf(w, "#%d [%s] %s (%d%%)\n", j.ID, j.Status, j.Topic, j.ProgressPercent)
				}
			})
		},
	}
	listCmd.Flags().IntVar(&page, "page", 1, "Page number")
	listCmd.Flags().IntVar(&pageSize, "page-size", 10, "Items per page")

	cmd.AddCommand(createCmd, getCmd, listCmd)
	return cmd
}
