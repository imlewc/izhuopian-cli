# Coze（扣子）/ Dify / FastGPT / n8n / 飞书多维表格接入指南

无需本地部署、无需编写爬虫代码，只需导入公开 OpenAPI 3.0.3 Schema 即可在 10 秒内接入 **i琢片（top9.cc）** 全部短视频数据与逐字稿能力。

- **公开 OpenAPI 3.0.3 URL**：`https://top9.cc/openapi-plugin.json`
- **API Key 获取**：[https://top9.cc/api-keys](https://top9.cc/api-keys?utm_source=github&utm_medium=docs_guide&utm_campaign=izhuopian-cli)（新账号注册送 **100 积分**）
- **特点**：免登录访问、扁平 Schema（不含 `anyOf`/`oneOf`/`allOf`）、每个接口均包含完整响应字段定义，工作流节点可直接引用出参。

## 包含的 8 个工具接口

| `operationId` | 方法与路径 | 说明 | 计费（1 元 = 100 积分） |
| --- | --- | --- | --- |
| `analyzeVideo` | `POST /api/v1/analysis` | 提交视频分析；传 `mode: "transcript_only"` 命中全局缓存秒出逐字稿 | 10 分/分钟（纯逐字稿 8 分/分钟） |
| `getAnalysisResult` | `GET /api/v1/analysis/{id}` | 查询任务状态、完整逐字稿 `transcription_text`、摘要与关键词 | 免费 |
| `listMyAnalyses` | `GET /api/v1/tasks` | 分页查询当前账号的历史分析任务 | 免费 |
| `batchAnalyzeVideos` | `POST /api/v1/analysis/batch` | 批量提交最多 20 条视频链接（缓存命中 0 积分） | 按条计费 |
| `getVideoDownloadUrl` | `POST /api/v1/video/download-url` | 同步返回多画质无水印下载直链与原始元数据 | 10 分/次 |
| `listDouyinUserPosts` | `POST /api/v1/douyin/user-post-videos` | 抓取抖音博主主页作品列表（`url` 与 `sec_user_id` 二选一） | 5 分/页 |
| `listAuthorWatchlists` | `GET /api/v1/watchlists` | 查看当前账号的对标博主监控列表与配额 | 免费 |
| `createAuthorWatchlist` | `POST /api/v1/watchlists` | 新增对标抖音博主后台免费定时监控，上新推飞书 | 建基线 5 分，巡检免费 |

---

## 一、扣子 Coze（国内版 / 国际版）

1. 进入工作空间 → **资源库** → **+ 资源** → **插件**。
2. 选择 **创建插件** → **通过 URL 导入**（或下载 `https://top9.cc/openapi-plugin.json` 后上传 JSON）。
3. 填写 Schema URL：
   ```text
   https://top9.cc/openapi-plugin.json
   ```
4. **授权方式**：选择 **Service（API Key / Bearer Token）**，位置选择 **Header**，前缀保持 `Bearer `，填入你在 [top9.cc/api-keys](https://top9.cc/api-keys?utm_source=github&utm_medium=docs_coze&utm_campaign=izhuopian-cli) 创建的 API Key（不含 `Bearer ` 前缀；若使用自定义 Header 也可填 `X-API-Key: <API_KEY>`）。
5. 保存后即可看到 8 个工具节点，点击「测试」验证：
   - 工具：`analyzeVideo`
   - 入参：
     ```json
     {
       "url": "https://v.douyin.com/xxxxxx/",
       "mode": "transcript_only"
     }
     ```

### 推荐 Coze 工作流：爆款视频一键洗稿

```text
[开始：输入视频链接/分享口令]
   → [analyzeVideo (mode="transcript_only")]
   → [选择器：analysis.status == "completed" ?]
       ├─ 是（命中全局缓存秒出）→ 直接读取 analysis.transcription_text
       └─ 否（异步处理中）→ [等待 8 秒] → [getAnalysisResult(id=analysis.id)]（最多循环 5 次）
   → [LLM 节点：按黄金 3 秒钩子 + 痛点拆解 + 改写脚本输出]
   → [结束]
```

---

## 二、Dify（云端版 / 私有部署）

1. 打开 Dify → **工具（Tools）** → **自定义（Custom）** → **创建自定义工具**。
2. 点击 **从 URL 导入（Import from URL）**，填入：
   ```text
   https://top9.cc/openapi-plugin.json
   ```
3. Dify 会自动解析全部 8 个工具及其入参、出参 Schema。
4. 点击 **鉴权（Authentication）**：
   - 鉴权类型选择 **API Key**
   - Auth Type 选择 **Bearer**
   - API Key 填入 `sk_...`（不要重复加 `Bearer `）
5. 保存后即可在 **Agent / Chatflow / Workflow** 中勾选 `analyzeVideo`、`getAnalysisResult` 等工具节点。

---

## 三、FastGPT / ChatGPT Actions

- **FastGPT**：工具集 → HTTP 模块 → 从 OpenAPI 导入 `https://top9.cc/openapi-plugin.json` → Header 填入 `Authorization: Bearer <API_KEY>`。
- **ChatGPT Custom GPTs**：Configure → Actions → Create new action → Import from URL → `https://top9.cc/openapi-plugin.json` → Authentication 选择 `API Key` / `Bearer`。

---

## 四、n8n / 飞书多维表格自动化

### n8n HTTP Request 节点

```bash
curl -X POST https://top9.cc/api/v1/analysis \
  -H "Authorization: Bearer <YOUR_API_KEY>" \
  -H "Content-Type: application/json" \
  -d '{"url":"{{ $json.video_url }}","mode":"transcript_only"}'
```

- 返回体中 `analysis.status === "completed"` 时，直接取 `analysis.transcription_text` 写回表格。
- 返回体中 `analysis.status === "pending"` 时，Wait 8 秒后请求 `GET https://top9.cc/api/v1/analysis/{{ $json.analysis.id }}` 轮询直至完成。

### 飞书多维表格（无代码）

可使用「飞书捷径 / 多维表格自动化 → 发送 HTTP 请求」触发上述 `POST https://top9.cc/api/v1/analysis` 接口；或直接调用 `createAuthorWatchlist` 传入 `feishu_webhook`，实现竞品抖音号上新自动拆解并推送飞书群卡片。

---

## 常见错误码

| 状态码 | 含义 | 处理方式 |
| --- | --- | --- |
| `401` | API Key 缺失或无效 | 检查是否多写了双份 `Bearer ` 或 Key 已撤销 |
| `402` | 积分不足 | 响应体含 `recharge_url`（`https://top9.cc/recharge`），充值后重试 |
| `429` | 超过频率限制（120 req/min） | 按响应头 `Retry-After` 等待后重试 |
| `pending` | 视频正在转写中 | 间隔 5–10 秒调用 `getAnalysisResult` 查询 |
