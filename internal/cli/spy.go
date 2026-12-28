package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/client"
	"github.com/imlewc/izhuopian-cli/internal/output"
)

type spyIndexEntry struct {
	AwemeID      string                 `json:"aweme_id"`
	Desc         string                 `json:"desc"`
	ShareURL     string                 `json:"share_url"`
	CreateTime   int64                  `json:"create_time"`
	Stats        client.DouyinPostStats `json:"stats"`
	TaskID       string                 `json:"task_id,omitempty"`
	Status       string                 `json:"status"`
	File         string                 `json:"file,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
	Analysis     *client.AnalysisDetail `json:"analysis,omitempty"`
}

type spyIndexFile struct {
	Target   string          `json:"target"`
	Author   string          `json:"author"`
	Rank     string          `json:"rank"`
	Mode     string          `json:"mode"`
	Updated  string          `json:"updated_at"`
	Entries  []spyIndexEntry `json:"entries"`
}

func newSpyCmd(app *App) *cobra.Command {
	var scan int
	var top int
	var rank string
	var mode string
	var wait bool
	var pollInterval time.Duration
	var waitTimeout time.Duration
	var outDir string
	var force bool

	cmd := &cobra.Command{
		Use:   "spy <douyin_homepage_url_or_sec_uid>",
		Short: "Tear down a Douyin creator: scan posts, rank viral videos, batch analyze, export Markdown corpus",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			c, ok := app.requireClient()
			if !ok {
				return
			}
			target := strings.TrimSpace(args[0])
			if scan <= 0 {
				scan = 20
			}
			if scan > 100 {
				scan = 100
			}
			if top <= 0 {
				top = 5
			}
			if top > 20 {
				top = 20
			}
			rank = strings.ToLower(strings.TrimSpace(rank))
			switch rank {
			case "", "likes":
				rank = "likes"
			case "comments", "shares", "plays", "latest":
			default:
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_rank", "invalid --rank (likes, comments, shares, plays, latest)", 0)
				return
			}
			mode = strings.ToLower(strings.TrimSpace(mode))
			if mode == "" {
				mode = "full"
			}
			if mode != "full" && mode != "transcript_only" {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_mode", "invalid --mode (full or transcript_only)", 0)
				return
			}
			if pollInterval < time.Second {
				pollInterval = time.Second
			}

			// 1. Scan creator posts across pages.
			var posts []client.DouyinUserPostVideo
			var cursor int64
			sortType := 0
			if rank == "likes" || rank == "comments" || rank == "shares" || rank == "plays" {
				sortType = 1
			}
			for len(posts) < scan {
				pageCount := scan - len(posts)
				if pageCount > 20 {
					pageCount = 20
				}
				req := client.DouyinUserPostsRequest{
					MaxCursor: cursor,
					Count:     pageCount,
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
				posts = append(posts, res.Videos...)
				if !res.HasMore || res.MaxCursor == 0 || res.MaxCursor == cursor || len(res.Videos) == 0 {
					break
				}
				cursor = res.MaxCursor
			}
			if len(posts) == 0 {
				app.ExitCode = app.printer.Error(output.ExitError, "no_posts", "no posts found for this creator", 0)
				return
			}

			// 2. Deduplicate by aweme_id and rank.
			seen := make(map[string]bool)
			unique := make([]client.DouyinUserPostVideo, 0, len(posts))
			authorName := ""
			for _, p := range posts {
				if p.AwemeID != "" {
					if seen[p.AwemeID] {
						continue
					}
					seen[p.AwemeID] = true
				}
				if authorName == "" && p.Author.Nickname != "" {
					authorName = p.Author.Nickname
				}
				unique = append(unique, p)
			}
			sort.SliceStable(unique, func(i, j int) bool {
				switch rank {
				case "likes":
					return unique[i].Stats.DiggCount > unique[j].Stats.DiggCount
				case "comments":
					return unique[i].Stats.CommentCount > unique[j].Stats.CommentCount
				case "shares":
					return unique[i].Stats.ShareCount > unique[j].Stats.ShareCount
				case "plays":
					return unique[i].Stats.PlayCount > unique[j].Stats.PlayCount
				default:
					return unique[i].CreateTime > unique[j].CreateTime
				}
			})
			if len(unique) > top {
				unique = unique[:top]
			}

			// 3. Load existing index.json for incremental dedup.
			cachedByAweme := make(map[string]spyIndexEntry)
			if strings.TrimSpace(outDir) != "" && !force {
				if raw, err := os.ReadFile(filepath.Join(outDir, "index.json")); err == nil {
					var existing spyIndexFile
					if json.Unmarshal(raw, &existing) == nil {
						for _, e := range existing.Entries {
							if e.Status == "completed" && e.AwemeID != "" && e.Analysis != nil {
								cachedByAweme[e.AwemeID] = e
							}
						}
					}
				}
			}

			entries := make([]spyIndexEntry, len(unique))
			var toSubmitURLs []string
			var toSubmitIdx []int
			for i, p := range unique {
				shareURL := strings.TrimSpace(p.ShareURL)
				if shareURL == "" && p.AwemeID != "" {
					shareURL = "https://www.douyin.com/video/" + p.AwemeID
				}
				if cached, hit := cachedByAweme[p.AwemeID]; hit {
					cached.Stats = p.Stats
					entries[i] = cached
					continue
				}
				entries[i] = spyIndexEntry{
					AwemeID:    p.AwemeID,
					Desc:       strings.TrimSpace(p.Desc),
					ShareURL:   shareURL,
					CreateTime: p.CreateTime,
					Stats:      p.Stats,
					Status:     "pending",
				}
				if shareURL != "" {
					toSubmitURLs = append(toSubmitURLs, shareURL)
					toSubmitIdx = append(toSubmitIdx, i)
				} else {
					entries[i].Status = "failed"
					entries[i].ErrorMessage = "missing video URL"
				}
			}

			if !app.printer.IsJSON() {
				_, _ = fmt.Fprintf(app.Stderr, "Scanned %d post(s) from %s; selected top %d by %s (%d cached, %d to analyze)\n",
					len(posts), firstStr(authorName, target), len(unique), rank, len(unique)-len(toSubmitURLs), len(toSubmitURLs))
			}

			// 4. Batch submit & poll.
			var taskIDs []string
			taskToEntry := make(map[string]int)
			if len(toSubmitURLs) > 0 {
				bRes, err := c.BatchSubmitAnalyses(context.Background(), toSubmitURLs, mode, force)
				if err != nil {
					app.failAPI(err)
					return
				}
				for j, item := range bRes.Items {
					if j >= len(toSubmitIdx) {
						break
					}
					idx := toSubmitIdx[j]
					if item.Error != "" {
						entries[idx].Status = "failed"
						entries[idx].ErrorMessage = item.Error
						continue
					}
					cp := item.Analysis
					entries[idx].TaskID = cp.TaskID
					entries[idx].Status = cp.Status
					entries[idx].Analysis = &cp
					if cp.TaskID != "" {
						taskIDs = append(taskIDs, cp.TaskID)
						taskToEntry[cp.TaskID] = idx
					}
				}
			}

			if wait && len(taskIDs) > 0 {
				deadline := time.Now().Add(waitTimeout)
				for {
					pending := 0
					for _, tid := range taskIDs {
						if !isTerminalStatus(entries[taskToEntry[tid]].Status) {
							pending++
						}
					}
					if pending == 0 || time.Now().After(deadline) {
						break
					}
					qRes, err := c.BatchQueryAnalyses(context.Background(), nil, taskIDs)
					if err != nil {
						if client.IsAuthError(err) || client.IsInsufficientBalance(err) {
							app.failAPI(err)
							return
						}
					} else {
						for _, d := range qRes.Items {
							if idx, ok := taskToEntry[d.TaskID]; ok {
								cp := d
								entries[idx].Status = cp.Status
								entries[idx].ErrorMessage = cp.ErrorMessage
								entries[idx].Analysis = &cp
							}
						}
					}
					done := len(taskIDs)
					for _, tid := range taskIDs {
						if !isTerminalStatus(entries[taskToEntry[tid]].Status) {
							done--
						}
					}
					if !app.printer.IsJSON() {
						_, _ = fmt.Fprintf(app.Stderr, "[spy] %d/%d completed\n", done, len(taskIDs))
					}
					if done == len(taskIDs) {
						break
					}
					time.Sleep(pollInterval)
				}
			}

			// 5. Export corpus to outDir if requested.
			if strings.TrimSpace(outDir) != "" {
				if err := os.MkdirAll(outDir, 0o755); err != nil {
					app.ExitCode = app.printer.Error(output.ExitError, "save_failed", err.Error(), 0)
					return
				}
				var overview strings.Builder
				overview.WriteString(fmt.Sprintf("# %s — 对标账号爆款拆解语料库\n\n", firstStr(authorName, target)))
				overview.WriteString(fmt.Sprintf("- **主页**: %s\n- **排序**: %s\n- **模式**: %s\n- **样本数**: %d\n\n", target, rank, mode, len(entries)))
				overview.WriteString("| # | 状态 | 点赞 | 评论 | 转发 | 标题 | 文件 |\n")
				overview.WriteString("|---|------|------|------|------|------|------|\n")

				for i := range entries {
					e := &entries[i]
					fileName := ""
					if e.Analysis != nil && e.Status == "completed" {
						fileName = fmt.Sprintf("%02d_%s.md", i+1, firstStr(e.AwemeID, e.TaskID))
						e.File = fileName
						var doc strings.Builder
						doc.WriteString(formatAnalysisMarkdown(e.Analysis, true))
						doc.WriteString(fmt.Sprintf("\n## Engagement\n\n- Likes: %d\n- Comments: %d\n- Shares: %d\n- Plays: %d\n",
							e.Stats.DiggCount, e.Stats.CommentCount, e.Stats.ShareCount, e.Stats.PlayCount))
						_ = writeMarkdownFile(filepath.Join(outDir, fileName), doc.String())
					}
					title := strings.ReplaceAll(firstStr(e.Desc, e.AwemeID), "|", "/")
					if len([]rune(title)) > 36 {
						title = string([]rune(title)[:36]) + "…"
					}
					fileCell := "-"
					if fileName != "" {
						fileCell = fmt.Sprintf("[%s](./%s)", fileName, fileName)
					}
					overview.WriteString(fmt.Sprintf("| %d | %s | %d | %d | %d | %s | %s |\n",
						i+1, e.Status, e.Stats.DiggCount, e.Stats.CommentCount, e.Stats.ShareCount, title, fileCell))
				}
				_ = writeMarkdownFile(filepath.Join(outDir, "OVERVIEW.md"), overview.String())
				idxFile := spyIndexFile{
					Target:  target,
					Author:  authorName,
					Rank:    rank,
					Mode:    mode,
					Updated: time.Now().UTC().Format(time.RFC3339),
					Entries: entries,
				}
				idxBytes, _ := json.MarshalIndent(idxFile, "", "  ")
				_ = os.WriteFile(filepath.Join(outDir, "index.json"), idxBytes, 0o644)
			}

			payload := map[string]any{
				"target":  target,
				"author":  authorName,
				"scanned": len(posts),
				"rank":    rank,
				"mode":    mode,
				"out_dir": outDir,
				"entries": entries,
			}
			app.ExitCode = app.printer.Success(payload, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "Creator: %s (scanned=%d, selected=%d, rank=%s)\n",
					firstStr(authorName, target), len(posts), len(entries), rank)
				for i, e := range entries {
					_, _ = fmt.Fprintf(w, "%d. [%s] ❤️ %d  💬 %d  %s (%s)\n",
						i+1, e.Status, e.Stats.DiggCount, e.Stats.CommentCount, e.Desc, e.TaskID)
				}
				if strings.TrimSpace(outDir) != "" {
					_, _ = fmt.Fprintf(w, "\nCorpus saved to %s/ (OVERVIEW.md, index.json, *.md)\n", outDir)
				}
			})
		},
	}

	cmd.Flags().IntVar(&scan, "scan", 20, "Number of creator posts to scan (max 100)")
	cmd.Flags().IntVar(&top, "top", 5, "Number of top-ranked posts to analyze (max 20)")
	cmd.Flags().StringVar(&rank, "rank", "likes", "Ranking metric: likes, comments, shares, plays, latest")
	cmd.Flags().StringVar(&mode, "mode", "full", "Analysis mode: full or transcript_only")
	cmd.Flags().BoolVar(&wait, "wait", true, "Wait until all submitted analyses finish")
	cmd.Flags().DurationVar(&pollInterval, "poll-interval", 4*time.Second, "Polling interval when --wait is set")
	cmd.Flags().DurationVar(&waitTimeout, "wait-timeout", 15*time.Minute, "Maximum wait duration when --wait is set")
	cmd.Flags().StringVar(&outDir, "out-dir", "", "Output directory for OVERVIEW.md, index.json, and per-video Markdown")
	cmd.Flags().BoolVar(&force, "force", false, "Ignore cached completed entries in --out-dir/index.json")
	return cmd
}

func firstStr(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
