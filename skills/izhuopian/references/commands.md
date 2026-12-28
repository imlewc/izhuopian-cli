# i琢片 CLI Command Reference

## Environment Variables

| Variable | Description | Default |
| --- | --- | --- |
| `IZHUOPIAN_API_KEY` | API Key (also checks `AI_DOUYIN_API_KEY`) | from `~/.config/izhuopian/config.json` |
| `IZHUOPIAN_SERVER` | API server base URL (also checks `AI_DOUYIN_BASE_URL`) | `https://top9.cc` |
| `IZHUOPIAN_CONFIG_DIR` | Override config & state directory | `~/.config/izhuopian` |
| `IZHUOPIAN_UPDATE_MIRROR` | Custom mirror base URL hosting `manifest.json` | GitHub Releases |

Remote `--server` URLs must use `https://`. Plain `http://` is permitted only for `localhost`, `127.0.0.1`, and `::1`.

## Global Flags

- `--output auto|json|text`: Output mode (`auto` outputs JSON when stdout is non-TTY, text when TTY).
- `--json`: Shorthand for `--output json`.
- `--server <url>`: Override API server URL.
- `--api-key <key>`: Override API Key (prefer env var or `--api-key-stdin`).
- `--timeout <duration>`: Per-request HTTP timeout (default `30s`).
- `-v, --version`: Print CLI version and exit.

## `auth`

- `izhuopian auth login [--api-key <key> | --api-key-stdin]`
  Validates the API Key against the server and saves it to `~/.config/izhuopian/config.json` (`0600`).
- `izhuopian auth status`
  Checks credential validity and displays account balance when supported by the server.
- `izhuopian auth logout`
  Removes the stored API Key from local config.

## `analyze`

```bash
izhuopian analyze "<url_or_share_text>" [flags]
```

Flags:
- `--wait`: Poll until status reaches `completed` or `failed`.
- `--poll-interval <duration>`: Polling interval (default `4s`).
- `--wait-timeout <duration>`: Max wait duration (default `10m`).
- `--force`: Force fresh analysis instead of reusing an existing result.
- `--transcript`: Include full transcript text in Markdown/text output.
- `--save <path.md>`: Write formatted Markdown report to disk (creates parent directories).

## `tasks`

- `izhuopian tasks list [--page 1] [--page-size 20] [--status pending|processing|completed|failed]`
- `izhuopian tasks get <task_id_or_numeric_id> [--transcript] [--save <path.md>]`

## `video`

- `izhuopian video download <url_or_share_text> [-q best|1080p|720p|...] [-o <file_or_dir>] [--url-only] [--strict-quality]`
  Calls `POST /api/v1/video/download-url` (consumes credits per server pricing). Downloads stream to a `.part` temporary file and rename atomically on completion.
  `X-API-Key` is only attached when downloading from the configured server origin (e.g. Bilibili merged stream `/api/video/download-file`); external CDN links are fetched without credentials.
- `izhuopian video user-posts <homepage_url_or_sec_uid> [--count 20] [--cursor 0] [--sort latest|hot]`
  Calls `POST /api/v1/douyin/user-post-videos` (consumes credits per server pricing).

## `skill`

- `izhuopian skill install [--target auto|all|agents,claude,codex,gemini] [--dir <path>] [--sync]`
  Installs embedded `SKILL.md`, `references/*.md`, and `VERSION`. `--sync` refreshes only already-installed skill directories.
- `izhuopian skill status`
  Lists known targets, installed versions, and whether any copy is outdated.
- `izhuopian skill read [relative-path]`
  Prints embedded skill file content (`SKILL.md` by default).
- `izhuopian skill uninstall [--target ...]`
  Removes managed `izhuopian` skill directories.

## `self`

- `izhuopian self update [--check] [--force] [--mirror <url>]`
  Checks `manifest.json`, verifies SHA256 checksum before replacing the binary atomically, then runs `izhuopian skill install --sync` to refresh local skills.
- `izhuopian self doctor`
  Prints binary version, OS/arch, config/state paths, server URL, auth source, and skill status.
