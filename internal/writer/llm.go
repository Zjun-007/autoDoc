package writer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/webnode/autodoc/internal/config"
	"github.com/webnode/autodoc/internal/source"
)

type Article struct {
	Title       string       `json:"title"`
	Slug        string       `json:"slug"`
	Tags        []string     `json:"tags"`
	Summary     string       `json:"summary"`
	Body        string       `json:"body"`
	SourceTopic source.Topic `json:"-"`
}

type LLMWriter struct {
	cfg        config.LLMConfig
	promptsDir string
	client     *http.Client
}

func NewLLMWriter(cfg config.LLMConfig, promptsDir string) *LLMWriter {
	return &LLMWriter{
		cfg:        cfg,
		promptsDir: promptsDir,
		client:     &http.Client{Timeout: 120 * time.Second},
	}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []chatMessage `json:"messages"`
	MaxTokens      int           `json:"max_tokens"`
	ResponseFormat *struct {
		Type string `json:"type"`
	} `json:"response_format,omitempty"`
	Temperature float64 `json:"temperature"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (w *LLMWriter) Generate(topic source.Topic) (*Article, error) {
	if w.cfg.APIKey == "" {
		return w.generateMock(topic)
	}

	system, err := os.ReadFile(filepath.Join(w.promptsDir, "system.txt"))
	if err != nil {
		return nil, fmt.Errorf("read system prompt: %w", err)
	}
	articleTpl, err := os.ReadFile(filepath.Join(w.promptsDir, "article.txt"))
	if err != nil {
		return nil, fmt.Errorf("read article prompt: %w", err)
	}

	userPrompt := strings.ReplaceAll(string(articleTpl), "{{TITLE}}", topic.Title)
	userPrompt = strings.ReplaceAll(userPrompt, "{{URL}}", topic.URL)
	userPrompt = strings.ReplaceAll(userPrompt, "{{SUMMARY}}", topic.Summary)
	userPrompt = strings.ReplaceAll(userPrompt, "{{CATEGORY}}", topic.Category)
	userPrompt = strings.ReplaceAll(userPrompt, "{{SOURCE}}", topic.Source)

	reqBody := chatRequest{
		Model: w.cfg.Model,
		Messages: []chatMessage{
			{Role: "system", Content: string(system)},
			{Role: "user", Content: userPrompt},
		},
		MaxTokens:   w.cfg.MaxTokens,
		Temperature: 0.7,
		ResponseFormat: &struct {
			Type string `json:"type"`
		}{Type: "json_object"},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := strings.TrimSuffix(w.cfg.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+w.cfg.APIKey)

	resp, err := w.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llm request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("llm status %d: %s", resp.StatusCode, string(respBody))
	}

	var chatResp chatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, err
	}
	if chatResp.Error != nil {
		return nil, fmt.Errorf("llm error: %s", chatResp.Error.Message)
	}
	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("llm: empty response")
	}

	content := chatResp.Choices[0].Message.Content
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var article Article
	if err := json.Unmarshal([]byte(content), &article); err != nil {
		return nil, fmt.Errorf("parse llm json: %w (content: %.200s...)", err, content)
	}

	if article.Title == "" {
		article.Title = topic.Title
	}
	if article.Slug == "" {
		article.Slug = Slugify(article.Title)
	}
	if len(article.Tags) == 0 {
		article.Tags = []string{topic.Category}
	}
	article.SourceTopic = topic
	return &article, nil
}

func (w *LLMWriter) generateMock(topic source.Topic) (*Article, error) {
	title := fmt.Sprintf("%s：实战解读与最佳实践", topic.Title)
	summary := mockContentSummary(topic)
	body := fmt.Sprintf(`## 背景

%s 是近期在 %s 领域受到关注的话题。本文基于公开信息做技术梳理，供读者参考。

## 核心要点

- 话题来源：[%s](%s)
- 分类：%s

## 实践建议

1. 阅读官方文档与源码，验证关键细节。
2. 在测试环境先行验证，再推广到生产。
3. 关注社区后续讨论与版本更新。

## 参考来源

- %s

> 本文由 autoDoc 自动生成（未配置 LLM API Key 时的占位草稿），发布前请人工审核润色。
`, topic.Title, topic.Category, topic.Title, topic.URL, topic.Category, topic.URL)

	return &Article{
		Title:       title,
		Slug:        Slugify(title),
		Tags:        []string{topic.Category, "autodoc"},
		Summary:     summary,
		Body:        body,
		SourceTopic: topic,
	}, nil
}

func mockContentSummary(topic source.Topic) string {
	sourceHint := topic.Summary
	if sourceHint == "" {
		sourceHint = "结合社区讨论与官方资料进行梳理"
	}
	return fmt.Sprintf(
		"本文围绕「%s」展开技术解读，所属分类为 %s。%s。文章从背景与核心概念入手，梳理关键技术要点与常见实践场景，并给出可落地的操作建议与延伸阅读方向，帮助读者快速把握话题价值并在实际工作中参考应用。",
		topic.Title, topic.Category, sourceHint,
	)
}

func Slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 60 {
		out = out[:60]
		out = strings.Trim(out, "-")
	}
	if out == "" {
		out = "article"
	}
	return out
}
