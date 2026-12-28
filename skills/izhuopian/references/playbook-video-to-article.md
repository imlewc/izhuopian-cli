# 配方：视频与多源情报转深度公众号文章（Video to Article）

适用意图：「把这个视频改写成公众号文章」「汇总这几个视频写一篇干货长文」「搜索抖音热点+公众号文章出选题稿」。

## 路径 A：单条 / 多条指定视频转深度长文

1. **提取完整逐字稿与摘要**（落盘便于引用原话）：
   ```bash
   # 单条视频
   izhuopian analyze "<视频链接>" --wait --transcript --save ./source.md

   # 多条视频批量合并
   izhuopian analyze "<链接1>" "<链接2>" "<链接3>" --wait --transcript --out-dir ./sources
   ```
2. **基于真实原话二创**：
   - 保留核心论点、真实数据与金句原话（去除口水词、重复语气词）。
   - 重组为适合图文阅读的逻辑章节：吸睛标题（3 个备选）→ 痛点开场 → 分点拆解（配金句引用块）→ 落地清单 → 结尾互动问题。
   - 不凭空编造视频中未出现的数据或案例。

## 路径 B：全网主题一键成稿（抖音热点 + 公众号情报）

1. **一键生成抖音选题公众号初稿**：
   ```bash
   izhuopian topic create "<核心主题>" --count 5 --wait -o ./draft.md
   ```
2. **补充公众号同类高热角度查重**：
   ```bash
   izhuopian wechat search "<核心关键词>" --sort hot --json
   ```
3. **可选：深度拆解竞品公众号文章**：
   ```bash
   izhuopian wechat analyze "<文章URL1>" "<文章URL2>" --wait -o ./wechat_ref.md
   ```
4. **融合润色**：结合 `draft.md` 的视频鲜活案例与 `wechat_ref.md` 的图文结构，输出差异化终稿。
