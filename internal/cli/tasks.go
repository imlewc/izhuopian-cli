package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/output"
)

func newTasksCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tasks",
		Short: "List and inspect analysis tasks",
	}

	var page, pageSize int
	var status string
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List your video analysis tasks",
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			res, err := c.ListTasks(context.Background(), page, pageSize, status)
			if err != nil {
				app.failAPI(err)
				return
			}
			app.ExitCode = app.printer.Success(res, func(w io.Writer) {
				if len(res.Tasks) == 0 {
					_, _ = fmt.Fprintln(w, "No tasks found.")
					return
				}
				_, _ = fmt.Fprintf(w, "Tasks (%d total, page %d/%d):\n", res.Total, res.Page, res.TotalPages)
				for _, t := range res.Tasks {
					title := strings.TrimSpace(t.Title)
					if title == "" {
						title = t.URL
					}
					_, _ = fmt.Fprintf(w, "- [%s] id=%d task_id=%s %s\n", t.Status, t.ID, t.TaskID, title)
				}
			})
		},
	}
	listCmd.Flags().IntVar(&page, "page", 1, "Page number")
	listCmd.Flags().IntVar(&pageSize, "page-size", 20, "Items per page")
	listCmd.Flags().StringVar(&status, "status", "", "Filter by status: pending, processing, completed, failed")

	var includeTranscript bool
	var savePath string
	getCmd := &cobra.Command{
		Use:   "get <task_id_or_id>",
		Short: "Get task detail by task_id or numeric analysis ID",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			raw := strings.TrimSpace(args[0])
			var taskID string
			var analysisID uint64
			if id, err := strconv.ParseUint(raw, 10, 64); err == nil {
				analysisID = id
			} else {
				taskID = raw
			}

			detail, err := c.GetTaskDetail(context.Background(), taskID, analysisID)
			if err != nil {
				app.failAPI(err)
				return
			}
			if strings.TrimSpace(savePath) != "" {
				if err := writeMarkdownFile(savePath, formatAnalysisMarkdown(detail, includeTranscript)); err != nil {
					app.ExitCode = app.printer.Error(output.ExitError, "save_failed", err.Error(), 0)
					return
				}
			}
			app.ExitCode = app.printer.Success(detail, func(w io.Writer) {
				_, _ = io.WriteString(w, formatAnalysisMarkdown(detail, includeTranscript))
				if strings.TrimSpace(savePath) != "" {
					_, _ = fmt.Fprintf(app.Stderr, "\nSaved to %s\n", savePath)
				}
			})
		},
	}
	getCmd.Flags().BoolVar(&includeTranscript, "transcript", false, "Include full transcript in text/Markdown output")
	getCmd.Flags().StringVar(&savePath, "save", "", "Save Markdown output to file path")

	cmd.AddCommand(listCmd, getCmd)
	return cmd
}
