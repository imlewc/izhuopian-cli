package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/output"
)

func newAskCmd(app *App) *cobra.Command {
	var history bool

	cmd := &cobra.Command{
		Use:   "ask <task_id_or_id> [question]",
		Short: "Ask follow-up questions about an analyzed video (or view conversation history)",
		Args:  cobra.RangeArgs(1, 2),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			taskID := strings.TrimSpace(args[0])
			if history || len(args) == 1 {
				res, err := c.GetTaskConversations(context.Background(), taskID)
				if err != nil {
					app.failAPI(err)
					return
				}
				app.ExitCode = app.printer.Success(res, func(w io.Writer) {
					if len(res.Messages) == 0 {
						_, _ = fmt.Fprintf(w, "No conversation history for task %s.\n", res.TaskID)
						return
					}
					for _, m := range res.Messages {
						_, _ = fmt.Fprintf(w, "[%s] %s\n\n", m.Role, strings.TrimSpace(m.Content))
					}
				})
				return
			}

			question := strings.TrimSpace(args[1])
			if question == "" {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_argument", "question must not be empty", 0)
				return
			}

			var onToken func(string)
			if !app.printer.IsJSON() {
				onToken = func(chunk string) {
					_, _ = io.WriteString(app.Stdout, chunk)
				}
			}
			res, err := c.AskTaskStream(context.Background(), taskID, question, onToken)
			if err != nil {
				app.failAPI(err)
				return
			}
			if !app.printer.IsJSON() {
				_, _ = io.WriteString(app.Stdout, "\n")
				app.ExitCode = output.ExitOK
				return
			}
			app.ExitCode = app.printer.Success(map[string]any{
				"task_id":    taskID,
				"question":   question,
				"answer":     res.Answer,
				"message_id": res.MessageID,
			}, nil)
		},
	}
	cmd.Flags().BoolVar(&history, "history", false, "Show conversation history without asking a new question")
	return cmd
}
