---
name: izhuopian
description: Use the izhuopian CLI to analyze Douyin, Xiaohongshu, Bilibili, and X/Twitter videos (generate transcripts, summaries, keywords, and export Markdown), download watermark-free videos, list Douyin creator posts, inspect analysis tasks, check account credits, and keep the izhuopian CLI and skill up to date via https://top9.cc.
---

# i琢片 CLI (`izhuopian`)

`izhuopian` is the official command-line client for **i琢片** (`https://top9.cc`). It wraps the public API with blocking `--wait` polling, local watermark-free video downloads, structured JSON output, and built-in Skill syncing.

Always check `izhuopian --help` or `izhuopian <cmd> --help` if unsure about flags.

## Quick Start & Auth

1. Verify CLI and auth status:
   ```bash
   izhuopian self doctor --json
   izhuopian auth status --json
   ```
2. If not authenticated, ask the user to get an API Key from `https://top9.cc/api-keys` and run:
   ```bash
   izhuopian auth login --api-key-stdin   # preferred (avoids shell history)
   # or set env IZHUOPIAN_API_KEY
   ```
   Never ask the user to paste secrets into public logs, and never echo full API Keys back.

## Core Commands

| Task | Command |
| --- | --- |
| Submit & wait for video summary | `izhuopian analyze "<url_or_share_text>" --wait --json` |
| Include transcript & save Markdown | `izhuopian analyze "<url>" --wait --transcript --save ./summary.md` |
| Submit without waiting | `izhuopian analyze "<url>" --json` |
| Force fresh re-analysis | `izhuopian analyze "<url>" --wait --force --json` |
| List my analysis tasks | `izhuopian tasks list --page 1 --page-size 20 --json` |
| Fetch task detail by ID or task_id | `izhuopian tasks get <task_id_or_id> --transcript --json` |
| Download watermark-free video | `izhuopian video download "<url>" -q best -o ./video.mp4` |
| Get download URLs only | `izhuopian video download "<url>" --url-only --json` |
| List Douyin creator posts | `izhuopian video user-posts "<homepage_url_or_sec_uid>" --count 20 --json` |
| Check / install embedded skill | `izhuopian skill status --json` / `izhuopian skill install` |
| Check for CLI + skill updates | `izhuopian self update --check --json` |
| Upgrade CLI and auto-sync skills | `izhuopian self update` |

See [Command Reference](references/commands.md) for all flags, output schemas, and troubleshooting.

## Output & Exit Codes

When stdout is piped (non-TTY) or `--json` / `--output json` is passed, every command emits a single JSON envelope:

```json
{
  "ok": true,
  "data": {},
  "error": null,
  "meta": {
    "version": "0.1.0",
    "update_available": "0.2.0"
  }
}
```

| Exit Code | Meaning | Agent Action |
| --- | --- | --- |
| `0` | Success | Present summary/result cleanly in natural language. |
| `1` | Runtime or analysis task failure | Report `error.message` (do not silently bypass). |
| `2` | Invalid arguments or usage | Check `--help` and fix flags. |
| `3` | Authentication failed (`401`) | Ask the user to verify/renew their API Key at `https://top9.cc/api-keys`. |
| `4` | Insufficient credits (`402`) | Stop and tell the user to recharge at `https://top9.cc/recharge`. |

## Agent Guidelines

- Prefer `izhuopian analyze "<url>" --wait --json` instead of manually polling in a loop.
- When `meta.update_available` is present, mention the available update briefly and suggest `izhuopian self update` only when appropriate (do not auto-upgrade mid-task without user approval).
- On `video download`, never pass user API Keys to external CDN hosts manually; `izhuopian` isolates `X-API-Key` strictly to the configured API server origin.
- If a task fails or balance is insufficient, report the reason directly. Do not attempt to scrape or bypass billing.
