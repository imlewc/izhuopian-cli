# izhuopian CLI (`i琢片`)

**i琢片**（[https://top9.cc](https://top9.cc)）官方开源命令行工具与 AI Agent Skill。把抖音 / 小红书 / B 站 / X 视频、对标账号批量拆解、视频追问、抖音选题文章与公众号情报直接接进终端和你的 AI Agent（Claude Code / Codex / Cursor / Gemini CLI）。

## 快速安装（15 秒跑通）

### 一键安装（国内直连镜像 + 自动回退 GitHub，无需 Python）

```bash
curl -fsSL https://top9.cc/cli/install.sh | sh
```

安装完成后会自动把内嵌的 `izhuopian` Skill 同步到本机 Agent 目录（`~/.agents/skills/izhuopian`、`~/.claude/skills/izhuopian`、`~/.codex/skills/izhuopian`、`~/.gemini/config/skills/izhuopian`）。

### Homebrew（macOS / Linux）

```bash
brew install imlewc/tap/izhuopian
izhuopian skill install
```

### 仅安装 Skill（`skills` CLI 生态）

```bash
npx skills add imlewc/izhuopian-cli
```

## 登录认证（终端微信扫码，免抄 API Key）

```bash
izhuopian auth login
```

终端会直接渲染公众号二维码；微信扫码后会自动关注并签发/复用一把 `izhuopian-cli (<hostname>)` 专属 API Key 写入 `~/.config/izhuopian/config.json`（权限 `0600`）。

其他登录方式：

```bash
izhuopian auth login --wechat-code 123456           # 公众号验证码登录
printf '%s' "$API_KEY" | izhuopian auth login --stdin
izhuopian auth status --json                        # 查看账号与可用积分
```

## 高频命令

```bash
# 1. 对标抖音博主一键扒号拆解（拉作品 -> 按点赞排 Top 10 -> 去重 -> 批量分析 -> 导出本地语料库）
izhuopian spy "https://www.douyin.com/user/..." --scan 40 --top 10 --rank likes --out-dir ./competitor

# 2. 单条或批量视频分析（支持极速纯逐字稿 --mode transcript_only）
izhuopian analyze "https://v.douyin.com/..." --wait --transcript --save ./video.md
izhuopian analyze --from-file urls.txt --mode transcript_only --wait --out-dir ./corpus

# 3. 对已分析长视频流式追问
izhuopian ask <task_id> "总结前 3 秒钩子和核心反转"

# 4. 下载无水印原片
izhuopian video download "https://v.douyin.com/..." -q best -o ./source.mp4

# 5. 抖音热点选题 -> 公众号 Markdown 文章
izhuopian topic create "AI 视频制作" --count 5 --wait -o ./article.md

# 6. 公众号文章搜索与分析
izhuopian wechat search "AI Agent" --sort hot --json
izhuopian wechat analyze "https://mp.weixin.qq.com/s/..." --wait -o ./report.md

# 7. 一键把远程 MCP Server 配进 Claude Code / Claude Desktop / Cursor
izhuopian mcp install --target all

# 8. 自检与国内镜像无感升级（自动同步 Skill）
izhuopian self doctor
izhuopian self update
```

## 内置 AI Agent 爆款配方（Playbooks）

Skill 内置了 3 套高频工作流配方，安装后直接在 Agent 中说对应需求即可自动触发：
1. **对标账号起号与爆款拆解**（`references/playbook-competitor-teardown.md`）
2. **视频与多源情报转深度公众号文章**（`references/playbook-video-to-article.md`）
3. **AI 视频拆片与无水印翻拍**（`references/playbook-video-remake.md`）

## 安全与开源说明

- 更新源默认优先走 `https://top9.cc/cli`，失败自动回退 GitHub Releases；所有下载均强制校验 SHA256 哈希。
- `video download` 仅在同源后端代理路径附加 `X-API-Key`，绝不向第三方 CDN 泄露密钥。
- API Key 仅存储在本地 `~/.config/izhuopian/config.json`（`0600`），输出与日志默认脱敏。
- MIT License。
