package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/client"
	"github.com/imlewc/izhuopian-cli/internal/output"
)

func newVideoCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "video",
		Short: "Download videos and fetch creator post lists",
	}

	var quality string
	var outPath string
	var urlOnly bool
	var strictQuality bool
	downloadCmd := &cobra.Command{
		Use:   "download <url_or_share_text>",
		Short: "Download a watermark-free video or print resolved download URLs",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			rawURL := strings.TrimSpace(args[0])
			if rawURL == "" {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_argument", "video URL or share text must not be empty", 0)
				return
			}

			if urlOnly {
				res, err := c.GetVideoDownloadURL(context.Background(), rawURL)
				if err != nil {
					app.failAPI(err)
					return
				}
				app.ExitCode = app.printer.Success(res, func(w io.Writer) {
					_, _ = fmt.Fprintf(w, "Primary URL: %s\n", res.DownloadURL)
					for _, g := range res.DownloadURLsByQuality {
						_, _ = fmt.Fprintf(w, "- %s: %d link(s)\n", g.Quality, len(g.DownloadURLs))
						for _, u := range g.DownloadURLs {
							_, _ = fmt.Fprintf(w, "  %s\n", u)
						}
					}
					if res.Cost > 0 {
						_, _ = fmt.Fprintf(w, "Credits used: %d\n", res.Cost)
					}
				})
				return
			}

			dlRes, _, err := c.DownloadVideo(context.Background(), rawURL, quality, outPath, strictQuality)
			if err != nil {
				app.failAPI(err)
				return
			}
			app.ExitCode = app.printer.Success(dlRes, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "Downloaded (%s, %.2f MB): %s\n",
					dlRes.Quality, float64(dlRes.Bytes)/(1024*1024), dlRes.OutputPath)
				if dlRes.Cost > 0 {
					_, _ = fmt.Fprintf(w, "Credits used: %d\n", dlRes.Cost)
				}
			})
		},
	}
	downloadCmd.Flags().StringVarP(&quality, "quality", "q", "best", "Preferred quality (e.g. best, 1080p, 720p)")
	downloadCmd.Flags().StringVarP(&outPath, "output-file", "o", "", "Output file path or directory")
	downloadCmd.Flags().BoolVar(&urlOnly, "url-only", false, "Only resolve download URLs without downloading the file")
	downloadCmd.Flags().BoolVar(&strictQuality, "strict-quality", false, "Fail if the exact requested quality is unavailable")

	var count int
	var cursor int64
	var sortMode string
	postsCmd := &cobra.Command{
		Use:   "user-posts <homepage_url_or_sec_uid>",
		Short: "List videos from a Douyin creator homepage",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			target := strings.TrimSpace(args[0])
			sortType := 0
			switch strings.ToLower(strings.TrimSpace(sortMode)) {
			case "", "latest", "0":
				sortType = 0
			case "hot", "1":
				sortType = 1
			default:
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_argument", "invalid --sort value (expected latest or hot)", 0)
				return
			}
			if count <= 0 {
				count = 20
			}
			if count > 20 {
				count = 20
			}

			req := client.DouyinUserPostsRequest{
				MaxCursor: cursor,
				Count:     count,
				SortType:  sortType,
			}
			if strings.HasPrefix(strings.ToLower(target), "http") {
				req.URL = target
			} else {
				req.SecUserID = target
			}

			res, err := c.GetDouyinUserPosts(context.Background(), req)
			if err != nil {
				app.failAPI(err)
				return
			}
			app.ExitCode = app.printer.Success(res, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "Found %d video(s) (has_more=%t, next_cursor=%d, cost=%d):\n",
					len(res.Videos), res.HasMore, res.MaxCursor, res.Cost)
				for _, v := range res.Videos {
					_, _ = fmt.Fprintf(w, "- [%s] %s (%s)\n", v.AwemeID, strings.TrimSpace(v.Desc), v.ShareURL)
				}
			})
		},
	}
	postsCmd.Flags().IntVar(&count, "count", 20, "Number of videos per page (max 20)")
	postsCmd.Flags().Int64Var(&cursor, "cursor", 0, "Pagination cursor")
	postsCmd.Flags().StringVar(&sortMode, "sort", "latest", "Sort order: latest or hot")

	cmd.AddCommand(downloadCmd, postsCmd)
	return cmd
}
