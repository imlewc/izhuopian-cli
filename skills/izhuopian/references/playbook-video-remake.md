# 配方：AI 视频拆片与无水印翻拍（Video Remake）

适用意图：「下载这个无水印视频并拆出分镜」「复刻这条爆款视频」「提取原片和台词方便我用 Remotion / Seedance / Kling 翻拍」。

## 标准执行步骤

1. **同步拉取无水印原片 + 台词与结构分析**：
   ```bash
   # 1. 下载无水印原片（默认最佳画质）
   izhuopian video download "<视频链接>" -o ./remake/source.mp4

   # 2. 提取完整逐字稿与内容摘要
   izhuopian analyze "<视频链接>" --wait --transcript --save ./remake/analysis.md
   ```
   - 如只需获取多画质直链预览，可先执行 `izhuopian video download "<视频链接>" --url-only --json`。

2. **精准拆解节奏与关键节点**：
   - 如需核对细节或台词逻辑，直接追问：
     ```bash
     izhuopian ask <task_id> "列出视频里所有核心论点、转场节点和画面提示词要点"
     ```

3. **输出可直接投喂下游 AI 视频工具的翻拍包**：
   - 保存 `./remake/storyboard.md`，包含：
     - 镜号 | 预计时长 | 景别/运镜建议 | 画面描述（适配 Seedance / Kling 提示词） | 复刻口播台词
   - 若用户本机已安装 `remotion` / `seedance` / `kling-ai` 等 Skill，直接把 `./remake/storyboard.md` 与素材路径交给对应 Skill 执行生成。
   - **版权提醒**：翻拍只复刻结构、节奏与表达方式，改写原创文案与画面素材，避免直接搬运原片。
