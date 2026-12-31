# izhuopian CLI (`i琢片`)

[![Indexed on TensorBlock MCP Index](https://mcp-index.tensorblock.co/v1/servers/github-imlewc-izhuopian-cli-eb770ce3/badge.svg)](https://www.tensorblock.co/mcp/servers/github-imlewc-izhuopian-cli-eb770ce3)

**i琢片**（[https://top9.cc](https://top9.cc/?utm_source=github&utm_medium=readme&utm_campaign=izhuopian-cli)）官方开源命令行工具、远程 MCP Server 清单与 AI Agent Skill。把抖音 / 小红书 / B 站 / X 视频、对标账号批量拆解、视频追问、抖音选题文章与公众号情报直接接进终端、Coze / Dify / n8n 和你的 AI Agent（Claude Code / Codex / Cursor / Gemini CLI）。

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

## 远程 MCP Server（v2.1 · 10 大工具）

除本地 CLI 外，i琢片同时提供免本地部署的远程 Streamable HTTP MCP Server（[接入文档](https://top9.cc/developers/mcp?utm_source=github&utm_medium=readme_mcp&utm_campaign=izhuopian-cli) · [标准 `server.json`](./server.json)）：

- **Endpoint**：`https://top9.cc/api/mcp`（支持匿名 `initialize` / `tools/list` 发现；工具调用需 API Key）
- **鉴权**：`Authorization: Bearer <API_KEY>`（兼容 `X-API-Key`）
- **获取 Key**：`izhuopian auth status` 或前往 [top9.cc/api-keys](https://top9.cc/api-keys?utm_source=github&utm_medium=readme_mcp&utm_campaign=izhuopian-cli)

```bash
# 方式 1：CLI 一键注入 Claude Code / Claude Desktop / Cursor
izhuopian mcp install --target all

# 方式 2：Claude Code 原生命令
claude mcp add --transport http ai-douyin https://top9.cc/api/mcp \
  --header "Authorization: Bearer $AI_DOUYIN_API_KEY"
```

Cursor / Windsurf 手动配置示例（Windsurf 将 `url` 改为 `serverUrl`）：

```json
{
  "mcpServers": {
    "ai-douyin": {
      "url": "https://top9.cc/api/mcp",
      "headers": {
        "Authorization": "Bearer <YOUR_API_KEY>"
      }
    }
  }
}
```

| 工具 | 说明 | 计费（1 元 = 100 积分） |
| --- | --- | --- |
| `analyze_video` | 提交抖音/小红书/B站/X 视频分析；`mode="transcript_only"` 命中全局缓存单次直出逐字稿 | 10 分/分钟（纯逐字稿 8 分/分钟） |
| `batch_analyze_videos` | 批量提交最多 20 条视频链接，缓存复用免重复扣费 | 按条计费（命中缓存 0 分） |
| `get_analysis_result` | 查询任务进度、完整逐字稿 `transcript`、摘要与关键词 | 免费 |
| `list_my_analyses` | 分页查看当前账号的历史分析任务 | 免费 |
| `parse_video_info` | 同步返回多画质无水印下载直链与原始元数据 | 10 分/次 |
| `list_douyin_user_posts` | 游标分页抓取抖音博主主页作品列表 | 5 分/页 |
| `get_video_comment_insight` | 抖音热门评论痛点、高频问题与舆情洞察 | 10 分/次 |
| `search_douyin_topic` | 按关键词搜索抖音近期热门视频及互动数据 | 5 分/次 |
| `manage_author_watchlist` | 管理对标抖音博主自动监控与飞书群提醒 | 建基线 5 分，巡检免费 |
| `get_account_balance` | 查询可用积分、套餐余额与到期时间 | 免费 |

## Coze（扣子）/ Dify / FastGPT / n8n 零代码导入

直接通过 URL 导入公开 OpenAPI 3.0.3 Schema（免登录、无 `anyOf` 扁平兼容、含完整出参定义）：

```text
https://top9.cc/openapi-plugin.json
```

详细配置步骤、Bearer 鉴权填法与「爆款视频一键洗稿」工作流模板见 [docs/coze-dify-n8n-guide.md](./docs/coze-dify-n8n-guide.md)。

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
