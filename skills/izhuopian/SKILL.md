---
name: izhuopian
description: Use the izhuopian CLI (https://top9.cc) to analyze Douyin, Xiaohongshu, Bilibili, and X/Twitter videos (transcripts, summaries, keywords, follow-up Q&A), run batch creator teardown (`spy`), download watermark-free videos, generate Douyin topic articles, search/analyze WeChat MP articles, configure remote MCP, check credits, and keep the CLI & skill up to date.
---

# izhuopian (i琢片) CLI

Official AI Agent Skill for **i琢片** (`https://top9.cc`) — local multimodal media pipeline for Douyin, Xiaohongshu, Bilibili, X/Twitter, and WeChat Official Account intelligence.

## 0. Auto-bootstrap (when CLI is missing)

Always check whether `izhuopian` is installed first:

```bash
command -v izhuopian || curl -fsSL https://top9.cc/cli/install.sh | sh
```

Alternative installers:
- Homebrew (macOS / Linux): `brew install imlewc/tap/izhuopian`
- GitHub Releases fallback: `IZHUOPIAN_MIRROR="" curl -fsSL https://raw.githubusercontent.com/imlewc/izhuopian-cli/main/scripts/install.sh | sh`

## 1. Zero-copy-paste Authentication

- **Terminal WeChat QR scan (recommended)**: `izhuopian auth login` (renders QR in terminal, auto-issues/reuses a CLI API Key after scanning)
- **WeChat 6-digit code**: `izhuopian auth login --wechat-code <code>`
- **API Key**: `IZHUOPIAN_API_KEY=<key>` or `printf '%s' "$KEY" | izhuopian auth login --stdin`
- **Check account & credits**: `izhuopian auth status --json`
- Never print or echo full API Keys in chat or logs.

## 2. Quick Command Routing

| Task | Command |
|---|---|
| Tear down a Douyin creator (top viral posts -> Markdown corpus) | `izhuopian spy "<homepage_url>" --scan 40 --top 10 --rank likes --out-dir ./corpus` |
| Single video analysis (summary + transcript) | `izhuopian analyze "<url>" --wait --transcript --save ./video.md` |
| Fast transcript-only batch analysis | `izhuopian analyze "<url1>" "<url2>" --mode transcript_only --wait --out-dir ./out` |
| Follow-up Q&A on an analyzed video | `izhuopian ask <task_id> "<question>"` |
| Download watermark-free video | `izhuopian video download "<url>" -q best -o ./video.mp4` |
| List Douyin creator posts | `izhuopian video user-posts "<homepage_url>" --count 20 --sort hot --json` |
| Douyin topic -> WeChat Markdown article | `izhuopian topic create "<topic>" --count 5 --wait -o ./article.md` |
| Search WeChat MP articles | `izhuopian wechat search "<keyword>" --sort hot --json` |
| Analyze 1-5 WeChat MP articles | `izhuopian wechat analyze "<url1>" --wait -o ./report.md` |
| Configure remote MCP (Claude Code / Desktop / Cursor) | `izhuopian mcp install --target all` |
| Check / update CLI & synced skills | `izhuopian self update --json` |

For exact flags, JSON envelopes, and exit codes, read `references/commands.md`.

## 3. Scenario Playbooks (SOPs)

When the user asks for a complete workflow rather than a raw command, read the matching reference file first:

- **对标账号起号与爆款拆解**（「扒博主」「拆套路」「起号分析」）→ `references/playbook-competitor-teardown.md`
- **视频与多源情报转深度公众号文章**（「视频改写文章」「主题成稿」「结合公众号查重」）→ `references/playbook-video-to-article.md`
- **AI 视频拆片与无水印翻拍**（「下载原片+拆台词」「Remotion/Seedance/Kling 翻拍分镜」）→ `references/playbook-video-remake.md`

## 4. Exit Codes & Errors

- `0`: success (`ok: true` in `--json` mode)
- `1`: general/API/task error
- `2`: invalid CLI usage or arguments
- `3`: authentication missing/invalid (`401`) → prompt user to run `izhuopian auth login`
- `4`: insufficient credits (`402`) → share `https://top9.cc/recharge`
