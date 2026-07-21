# autoDoc

自动生成中文技术文章（Markdown）的 Go 命令行工具。从 GitHub Trending、Hacker News、RSS 抓取热点，经分类/去重/多样性选题后调用 OpenAI 兼容 LLM 成文，保存到本地 `articles/` 目录，供人工发布到 CSDN/掘金。

## 功能

- 每日生成 3 篇技术文章（可配置）
- 主题：Go、智能合约、Solidity、Web3、区块链
- 热点源：Hacker News、GitHub Trending（Go/Solidity）、RSS（go.dev / ethereum / solidity）
- 去重：30 天内已写话题不再重复
- 多样性：优先选择不同分类
- 无 API Key 时生成占位草稿（便于离线调试）

## 快速开始

```bash
cd autoDoc
cp config.json.example config.json
# 可选：export LLM_API_KEY=sk-...

go build -o autodoc ./cmd/autodoc/

# 预览选题
./autodoc dry-run

# 立即生成 3 篇
./autodoc run --count 3

# 查看历史
./autodoc status

# 每天定时生成（默认 08:00）
./autodoc serve
```

## 配置

编辑 `config.json`（参考 `config.json.example`）：

| 字段 | 说明 |
|------|------|
| `schedule` | cron 表达式（`分 时 * * *`） |
| `articles_per_day` | 每日文章数 |
| `llm.api_key` | LLM API Key，或环境变量 `LLM_API_KEY` |
| `llm.provider` | `deepseek` / `openai` / `qwen` |
| `output_dir` | 输出目录 |
| `fallback_topics` | 热点不足时的本地选题库 |

## 输出结构

```
articles/2026-06-25/
├── 01-go-xxx.md
├── 02-solidity-xxx.md
├── 03-web3-xxx.md
└── index.json
```

每篇 Markdown 含 YAML front matter（title、tags、summary、source_url），便于复制到博客平台。

## 项目结构

```
autoDoc/
├── cmd/autodoc/          # CLI 入口
├── internal/
│   ├── app/              # 编排逻辑
│   ├── config/
│   ├── source/           # HN、GitHub、RSS
│   ├── topic/            # 过滤、评分、去重、选题
│   ├── writer/           # LLM 成文
│   ├── storage/          # Markdown + history
│   └── scheduler/        # 定时任务
├── prompts/              # LLM 提示词
└── topics/fallback.json  # 备用选题
```

## 费用（自用）

- LLM API：约 ¥10～40/月（3 篇/天）
- 热点源：免费
- 可本地 cron 运行，无需云服务器

## 人工发布流程

1. `./autodoc run` 生成草稿
2. 打开 `articles/YYYY-MM-DD/*.md` 人工审核润色
3. 复制 title、summary、正文到 CSDN/掘金
4. 发布前检查技术细节与来源链接

## License

MIT
