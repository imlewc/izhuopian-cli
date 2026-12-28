# izhuopian Command Reference (v0.2.0)

Global flags: `--json` / `--output auto|json|text`, `--server <url>` (default `https://top9.cc`), `--api-key <key>`, `--timeout <duration>`.

## `auth`
- `izhuopian auth login` — Interactive WeChat QR scan in terminal (auto-mints/reuses `izhuopian-cli (<hostname>)` API Key and verifies account).
- `izhuopian auth login --wechat` — Force WeChat QR scan flow (`--open-browser` also opens the image URL; `--new-key` forces a fresh key).
- `izhuopian auth login --wechat-code <code>` — Exchange a 6-digit Official Account login code.
- `izhuopian auth login --stdin` (alias `--api-key-stdin`) — Read API Key from stdin.
- `izhuopian auth status` — Verify key and show account credits.
- `izhuopian auth logout` — Clear stored API Key from `~/.config/izhuopian/config.json`.

## `analyze`
- `izhuopian analyze <url_or_share_text...>` — Submit 1 or more video tasks.
- Flags:
  - `--wait` — Poll until completion (`--poll-interval 4s`, `--wait-timeout 10m`).
  - `--mode full|transcript_only` — Full AI summary (default) or fast transcript-only extraction.
  - `--force` — Ignore existing cache.
  - `--transcript` — Include full transcript in Markdown output.
  - `--save <path>` — Write single result Markdown.
  - `--from-file <path>` — Read URLs/share texts from file (one per line).
  - `--out-dir <dir>` — Write Markdown corpus files and `index.json`.

## `spy`
- `izhuopian spy <douyin_homepage_url_or_sec_uid>` — Scan creator posts, rank top viral videos, deduplicate against local `index.json`, batch analyze, export `OVERVIEW.md`, `index.json`, and per-video `.md` files.
- Flags: `--scan 20` (max 100), `--top 5` (max 20), `--rank likes|comments|shares|plays|latest`, `--mode full|transcript_only`, `--wait=true`, `--out-dir <dir>`, `--force`.

## `ask`
- `izhuopian ask <task_id_or_id> "<question>"` — Stream follow-up Q&A grounded in the analyzed video transcript & summary.
- `izhuopian ask <task_id_or_id> --history` — Show saved Q&A conversation history.

## `video`
- `izhuopian video download <url_or_share_text>` (`-q best`, `-o <path>`, `--url-only`, `--strict-quality`) — Download watermark-free video or print resolved URLs. (`X-API-Key` is only sent on same-origin backend proxy downloads, never to external CDNs.)
- `izhuopian video user-posts <homepage_url_or_sec_uid>` (`--count 20`, `--cursor 0`, `--sort latest|hot`) — List creator posts.

## `topic`
- `izhuopian topic create <topic>` (`--count 5`, `--sort`, `--publish-time`, `--duration`, `--wait=true`, `-o <article.md>`)
- `izhuopian topic get <id>` (`-o <article.md>`)
- `izhuopian topic list` (`--page 1`, `--page-size 10`)

## `wechat`
- `izhuopian wechat search <keyword>` (`--sort default|latest|hot`, `--offset 0`)
- `izhuopian wechat analyze <article_url...>` (1–5 URLs, `--template-id`, `--prompt`, `--wait`, `-o <report.md>`)
- `izhuopian wechat get <id>`
- `izhuopian wechat list` (`--page 1`, `--page-size 10`)
- `izhuopian wechat ask <analysis_id> "<question>"`

## `tasks`
- `izhuopian tasks list` (`--page`, `--page-size`, `--status`)
- `izhuopian tasks get <task_id_or_id>` (`--transcript`, `--save`)

## `mcp`
- `izhuopian mcp install` (`--target all|claude-code|claude-desktop|cursor`, `--endpoint`, `--name izhuopian`)
- `izhuopian mcp status` (`--target`, `--name`)
- `izhuopian mcp uninstall` (`--target`, `--name`)

## `skill`
- `izhuopian skill install` (`--target all|agents|claude|codex|gemini`, `--sync`)
- `izhuopian skill status`
- `izhuopian skill read`
- `izhuopian skill uninstall`

## `self`
- `izhuopian self update` (`--check`, `--force`, `--mirror`, `--skip-sync`) — Defaults to `https://top9.cc/cli` with automatic fallback to GitHub Releases; always enforces SHA256 verification and syncs installed skills.
- `izhuopian self doctor` — Diagnose config, auth, connectivity, and skill sync status.

## JSON Envelope
```json
{
  "ok": true,
  "data": { ... },
  "error": null,
  "meta": { "version": "0.2.0", "update_available": "" }
}
```
