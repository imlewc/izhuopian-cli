# izhuopian-cli

Official open-source CLI & AI Agent Skill for **i琢片** ([top9.cc](https://top9.cc)) — analyze Douyin, Xiaohongshu, Bilibili, and X/Twitter videos into transcripts, summaries, and Markdown, download watermark-free videos, and keep your local Agent Skill automatically in sync.

## Features

- **Blocking `--wait` analysis**: Submit a link or share text and receive the finished summary/transcript in one command instead of polling in a loop.
- **Watermark-free video downloads**: Pick quality (`best`, `1080p`, `720p`, ...), stream atomically to disk, and isolate `X-API-Key` strictly to the API server origin (never sent to third-party CDNs).
- **Douyin creator post listing**: Fetch paginated posts from any Douyin user homepage URL or `sec_user_id`.
- **Embedded AI Agent Skill (`go:embed`)**: Ships `skills/izhuopian/SKILL.md` inside the binary so CLI and Skill versions never drift. Works with `izhuopian skill install` and `npx skills add imlewc/izhuopian-cli`.
- **Checksum-verified self-update**: `izhuopian self update` verifies SHA256 before replacing itself atomically and automatically refreshes installed local Skills.
- **Agent-friendly JSON envelope**: Outputs `{ok, data, error, meta}` automatically when piped or with `--json`, with clear exit codes (`0` ok, `1` error, `2` usage, `3` auth, `4` insufficient balance).

## Install

### 1. One-line install (macOS / Linux)

```bash
curl -fsSL https://raw.githubusercontent.com/imlewc/izhuopian-cli/main/scripts/install.sh | sh
```

Optional environment variables:
- `IZHUOPIAN_INSTALL_DIR` — install location (defaults to `~/.local/bin`)
- `IZHUOPIAN_MIRROR` — custom mirror hosting `manifest.json`
- `IZHUOPIAN_SKIP_SKILL=1` — skip automatic `izhuopian skill install`

### 2. Go install

```bash
go install github.com/imlewc/izhuopian-cli/cmd/izhuopian@latest
izhuopian skill install
```

### 3. Skill-only install (via `skills` CLI)

```bash
npx skills add imlewc/izhuopian-cli
```

## Quick Start

1. Get an API Key from [https://top9.cc/api-keys](https://top9.cc/api-keys).
2. Authenticate:
   ```bash
   izhuopian auth login
   # or non-interactive:
   echo "$IZHUOPIAN_API_KEY" | izhuopian auth login --api-key-stdin
   ```
3. Check status & credits:
   ```bash
   izhuopian auth status
   ```
4. Analyze a video and wait for the Markdown summary:
   ```bash
   izhuopian analyze "https://v.douyin.com/example/" --wait --transcript --save ./summary.md
   ```
5. Download a watermark-free video:
   ```bash
   izhuopian video download "https://v.douyin.com/example/" -q best -o ./video.mp4
   ```
6. List Douyin creator posts:
   ```bash
   izhuopian video user-posts "https://www.douyin.com/user/MS4wLjAB..." --count 20
   ```
7. Inspect tasks:
   ```bash
   izhuopian tasks list --page 1 --page-size 20
   izhuopian tasks get <task_id_or_id> --transcript
   ```

## Skill Management & Self-Update

```bash
izhuopian skill status          # check installed Agent directories & versions
izhuopian skill install         # auto-detect ~/.agents, ~/.claude, ~/.codex, ~/.gemini/config
izhuopian skill read            # print embedded SKILL.md directly
izhuopian skill uninstall       # remove managed skill directories

izhuopian self doctor           # version, config paths, auth source, skill status
izhuopian self update --check   # check for a newer release
izhuopian self update           # verify SHA256, replace binary, and auto-sync skills
```

## Security Notes

- Credentials are stored in `~/.config/izhuopian/config.json` with `0600` permissions (override with `IZHUOPIAN_CONFIG_DIR`).
- Remote `--server` URLs must use `https://` (`http://` is permitted only for `localhost` / `127.0.0.1` / `::1`).
- `X-API-Key` is never attached when downloading video bytes from external CDN hosts.

## License

[MIT](LICENSE)
