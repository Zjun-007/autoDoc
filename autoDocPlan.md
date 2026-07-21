# autoDoc 自动生成技术文章工具 — 开发计划

## 目标

- **每天自动生成 3 篇**中文技术文章（Markdown）
- **主题领域**：Go、智能合约、Solidity、Web3、区块链
- **选题策略**：从热点源抓取 → 按关键词/分类过滤 → 去重 → 选 Top 3 → LLM 成文
- **发布方式**：仅生成本地文件，**不自动发布**（人工复制到 CSDN/掘金）
- **技术栈**：Go（标准库实现，无第三方依赖）

---

## 架构

```mermaid
flowchart LR
    subgraph sources [HotTopicSources]
        GH[GitHubTrending]
        HN[HackerNews]
        RSS[TechRSS]
    end

    subgraph core [GoAutoDoc]
        Fetch[Fetcher]
        Filter[TopicFilter]
        Rank[RankDedupe]
        Pick[PickTop3]
        Gen[LLMWriter]
        Save[MarkdownStore]
    end

    Cron[CronScheduler] --> Fetch
    GH --> Fetch
    HN --> Fetch
    RSS --> Fetch
    Fetch --> Filter --> Rank --> Pick --> Gen --> Save
    Save --> Out["articles/YYYY-MM-DD/*.md"]
```

---

## 项目结构

```
autoDoc/
├── go.mod
├── cmd/autodoc/main.go           # CLI：run / dry-run / serve / status
├── config.json.example
├── internal/
│   ├── app/runner.go             # 编排
│   ├── config/config.go
│   ├── source/                   # github, hackernews, rss
│   ├── topic/                    # filter, rank, dedupe, picker
│   ├── writer/llm.go             # OpenAI 兼容 LLM
│   ├── storage/markdown.go       # Markdown + history JSON
│   └── scheduler/cron.go         # 每日定时
├── prompts/
│   ├── system.txt
│   └── article.txt
├── topics/fallback.json
└── articles/
```

---

## 热点源

| 来源 | 接口 | 覆盖主题 |
|------|------|----------|
| GitHub Trending | 抓取 trending 页 | Go、Solidity |
| Hacker News | Firebase API | 按关键词过滤到目标领域 |
| RSS | go.dev、ethereum.org、soliditylang | Go、以太坊、Solidity |

远程源不可用时自动降级到 `topics/fallback.json`。

---

## CLI

```bash
autodoc run --count 3    # 立即生成
autodoc dry-run          # 预览选题
autodoc serve            # 定时守护
autodoc status           # 历史记录
```

---

## 配置（config.json）

见 `config.json.example`。LLM API Key 可通过 `LLM_API_KEY` 环境变量注入。

---

## 验收标准

- [x] `autodoc run --count 3` 产出 3 个 `.md` 文件
- [x] 多样性选题（不同 Category）
- [x] front matter + index.json
- [x] history 去重
- [x] 无 LLM Key 时 mock 草稿

---

## 与 remoteControl 的关系

独立模块 `autoDoc/`，与 `plan.md` 远程控手机项目并列，互不耦合。
