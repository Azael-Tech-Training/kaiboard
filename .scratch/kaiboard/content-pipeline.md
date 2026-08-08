# Content Pipeline Architecture for Kaiboard

## Decision Summary

| Area | Recommendation | Why |
|------|---------------|-----|
| Content extraction | `go-defuddle` (Defuddle Go) | Best accuracy (F-score 0.91+), pure Go, handles JS via QuickJS WASM, outputs Markdown directly |
| HTML→Markdown | `JohannesKaufmann/html-to-markdown` (bundled in defuddle) | Goldmark-based, preserves code blocks/tables/images, CommonMark compliant |
| LLM integration | `openai/openai-go` (official SDK) | Typed, streaming, retries, supports Responses + Chat Completions APIs |
| Storage | Markdown files + YAML frontmatter on filesystem | Git-friendly, human-readable, no DB needed at this scale |
| Versioning | Content hash + `superseded_by` field in frontmatter | Keep old versions when URL content changes |

---

## 1. Scraping: Colly + Content Extraction

### Architecture

```
Colly (fetch, rate-limit, crawl)
  └─> OnHTML callback
       └─> go-defuddle.Parse(html, url, opts)  // extract + convert to Markdown
            └─> StoreResult(article)
```

### Colly Setup

```go
package scraper

import (
    "time"
    "github.com/gocolly/colly/v2"
)

func NewCollector() *colly.Collector {
    c := colly.NewCollector(
        colly.AllowedDomains("blog.example.com", "dev.to", "medium.com"),
        colly.Async(true),
        colly.UserAgent("KaiboardBot/1.0 (learning-content-scraper)"),
    )

    c.Limit(&colly.LimitRule{
        DomainGlob:  "*",
        Parallelism: 4,
        RandomDelay: 1 * time.Second,
    })

    return c
}
```

### Extracting Main Content

**Recommended library: `go-defuddle`** (github.com/vaayne/go-defuddle)

Defuddle uses Mozilla Readability-style scoring under the hood — it identifies the main content node, strips nav/footer/ads/sidebar, and normalizes code blocks, tables, images. It handles JS-rendered pages via QuickJS WASM (no Chrome dependency).

```go
package scraper

import (
    "context"
    "fmt"
    "log"

    "github.com/gocolly/colly/v2"
    "github.com/vaayne/go-defuddle"
)

type Article struct {
    Title       string
    URL         string
    Author      string
    Description string
    Language    string
    Published   string
    Site        string
    Content     string // Markdown
    WordCount   int
    Image       string // Lead image
}

func ScrapeURL(ctx context.Context, url string) (*Article, error) {
    parser, err := defuddle.NewParser()
    if err != nil {
        return nil, fmt.Errorf("create parser: %w", err)
    }
    defer parser.Close()

    // Colly fetches the page
    var rawHTML string
    c := colly.NewCollector()
    c.OnResponse(func(r *colly.Response) {
        rawHTML = string(r.Body)
    })

    if err := c.Visit(url); err != nil {
        return nil, fmt.Errorf("fetch %s: %w", url, err)
    }

    // Defuddle extracts content + converts to Markdown
    result, err := parser.Parse(rawHTML, url, &defuddle.Options{
        Markdown: true,
    })
    if err != nil {
        return nil, fmt.Errorf("parse content: %w", err)
    }

    return &Article{
        Title:       result.Title,
        URL:         url,
        Author:      result.Author,
        Description: result.Description,
        Language:    result.Language,
        Published:   result.Published,
        Site:        result.Site,
        Content:     result.Markdown,
        WordCount:   result.WordCount,
        Image:       result.Image,
    }, nil
}
```

### Handling Different Site Structures

Defuddle has site-specific extractors built in. For sites not covered, use `ContentSelector` to override:

```go
result, err := parser.Parse(rawHTML, url, &defuddle.Options{
    Markdown:        true,
    ContentSelector: "article.post-content", // CSS selector override
})
```

**Fallback strategy** (from Defuddle's own pipeline):
1. Try site-specific extractor first
2. Fall back to Readability scoring
3. If < 50 words extracted, progressively relax removal filters
4. If all fails, return full page with warning

### Preserving Formatting

Defuddle's pipeline (via html-to-markdown) preserves:

| HTML Element | Markdown Output |
|-------------|-----------------|
| `<pre><code>` | ` ```language code block ``` ` |
| `<table>` | Markdown table with headers |
| `<img>` | `![alt](src)` |
| `<a>` | `[text](url)` (resolves relative URLs) |
| `<blockquote>` | `>` blockquote |
| `<video>` | Video shortcode with poster |

---

## 2. LLM Integration

### SDK Choice: `openai/openai-go`

```go
import "github.com/openai/openai-go"
```

Use Responses API (newer, supports structured output) or Chat Completions (broader compatibility).

### Content Validation Prompt

```go
package llm

import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/openai/openai-go"
    "github.com/openai/openai-go/option"
)

type ValidationResult struct {
    IsValid       bool     `json:"is_valid"`
    IsTechTopic   bool     `json:"is_tech_topic"`
    ReadabilityOK bool     `json:"readability_ok"`
    WordCountOK   bool     `json:"word_count_ok"`
    Topics        []string `json:"topics"`
    Summary       string   `json:"summary"`
    Reasons       []string `json:"reasons,omitempty"`
}

const validationSystem = `You are a content validator for a tech learning platform called Kaiboard.
Analyze the article and determine:

1. IS_TECH_TOPIC: Is this about programming, software engineering, devops, databases, 
   networking, security, AI/ML, or related tech topics? NOT tech: cooking, sports, 
   politics, lifestyle, marketing.

2. READABILITY_OK: Is the article well-written, structured, and suitable for reading 
   through typing practice? Check for: proper headings, clear paragraphs, not too 
   dense.

3. WORD_COUNT_OK: Is the content between 300 and 5000 words? Too short is not worth 
   it, too long is overwhelming for typing practice.

4. TOPICS: List 2-5 specific topic tags (e.g., "golang", "docker", "kubernetes", 
   "react", "postgresql", "rest-api").

5. SUMMARY: A 1-2 sentence summary of the article.

Respond as JSON matching the schema.`

func ValidateContent(ctx context.Context, client *openai.Client, content string) (*ValidationResult, error) {
    resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
        Model: openai.ChatModelGPT4o,
        Messages: []openai.ChatCompletionMessageParamUnion{
            openai.SystemMessage(validationSystem),
            openai.UserMessage(fmt.Sprintf(
                "Validate this article for Kaiboard:\n\n%s", 
                truncate(content, 4000),
            )),
        },
        ResponseFormat: openai.ChatCompletionNewParamsResponseFormat{
            Type: openai.ChatCompletionNewParamsResponseFormatTypeJSONSchema,
            JSONSchema: openai.ChatCompletionNewParamsResponseFormatJSONSchema{
                Name:        "validation_result",
                Strict:      openai.Bool(true),
                Schema:      mustBuildSchema[ValidationResult](),
            },
        },
        Temperature: openai.Float(0.1), // Low temp for consistent validation
    })
    if err != nil {
        return nil, fmt.Errorf("LLM validation: %w", err)
    }

    var result ValidationResult
    if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &result); err != nil {
        return nil, fmt.Errorf("parse validation: %w", err)
    }
    return &result, nil
}

func truncate(s string, max int) string {
    if len(s) <= max {
        return s
    }
    return s[:max] + "\n\n[...truncated...]"
}
```

### Content Transformation Prompt

```go
const transformSystem = `You are a content editor for Kaiboard, a typing practice platform.
Transform the article into a clean, typing-friendly format:

RULES:
1. Keep the original meaning and technical accuracy intact
2. Remove: ads, newsletter signups, social sharing buttons, author bios, 
   related articles sections, cookie notices
3. Keep: code blocks (with language tags), tables, lists, headings, images
4. Fix: broken markdown, inconsistent heading levels, missing code block languages
5. Normalize: consistent line breaks, proper paragraph spacing
6. Add: brief section summaries at the top if article has 3+ sections
7. DO NOT: add your own commentary, change technical content, shorten code examples

Output ONLY the cleaned markdown. No preamble, no explanation.`

func TransformContent(ctx context.Context, client *openai.Client, content string) (string, error) {
    resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
        Model: openai.ChatModelGPT4o,
        Messages: []openai.ChatCompletionMessageParamUnion{
            openai.SystemMessage(transformSystem),
            openai.UserMessage(fmt.Sprintf(
                "Transform this article:\n\n%s", content,
            )),
        },
        Temperature: openai.Float(0.3),
    })
    if err != nil {
        return "", fmt.Errorf("LLM transform: %w", err)
    }
    return resp.Choices[0].Message.Content, nil
}
```

### Topic Categorization

```go
const categorizeSystem = `Categorize this tech article for a learning platform.
Assign exactly one primary category and 1-3 subcategories.

PRIMARY CATEGORIES:
- programming: Languages, syntax, algorithms, data structures
- web: Frontend, CSS, HTML, browser APIs, web standards
- backend: APIs, servers, microservices, architecture
- devops: Docker, k8s, CI/CD, cloud, infrastructure
- data: Databases, SQL, NoSQL, data engineering
- ai-ml: Machine learning, LLMs, computer vision, NLP
- security: Auth, encryption, vulnerabilities, best practices
- tools: Editors, git, CLI tools, developer experience

Respond as JSON: {"primary": "...", "subcategories": ["..."], "difficulty": "beginner|intermediate|advanced"}`

type Categorization struct {
    Primary       string   `json:"primary"`
    Subcategories []string `json:"subcategories"`
    Difficulty    string   `json:"difficulty"`
}

func Categorize(ctx context.Context, client *openai.Client, title, content string) (*Categorization, error) {
    resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
        Model: openai.ChatModelGPT4oMini, // Use cheaper model for categorization
        Messages: []openai.ChatCompletionMessageParamUnion{
            openai.SystemMessage(categorizeSystem),
            openai.UserMessage(fmt.Sprintf("Title: %s\n\nContent:\n%s", title, truncate(content, 3000))),
        },
        ResponseFormat: openai.ChatCompletionNewParamsResponseFormat{
            Type: openai.ChatCompletionNewParamsResponseFormatTypeJSONSchema,
            JSONSchema: openai.ChatCompletionNewParamsResponseFormatJSONSchema{
                Name:   "categorization",
                Strict: openai.Bool(true),
                Schema: mustBuildSchema[Categorization](),
            },
        },
        Temperature: openai.Float(0.2),
    })
    if err != nil {
        return nil, fmt.Errorf("LLM categorize: %w", err)
    }

    var cat Categorization
    if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &cat); err != nil {
        return nil, fmt.Errorf("parse categorization: %w", err)
    }
    return &cat, nil
}
```

### Cost Optimization Tips

- Use `gpt-4o-mini` for validation and categorization (cheap, fast)
- Use `gpt-4o` only for transformation (quality matters)
- Batch requests when processing multiple articles
- Set `max_tokens` explicitly to avoid runaway costs
- Cache validation results by content hash

---

## 3. Storage Format

### Recommendation: Markdown Files + YAML Frontmatter

**Why filesystem over database:**
- Git-friendly: `git diff` is your changelog, `cp` is your backup
- Human-readable: open any file in any editor
- No DB setup: simpler deployment, especially for a personal learning tool
- Searchable: `grep`, `ripgrep`, or lightweight indexing later

### File Structure

```
content/
├── articles/
│   ├── golang-concurrency-patterns.md
│   ├── docker-multi-stage-builds.md
│   └── react-hooks-deep-dive.md
├── index.json          # Fast lookup index (title, URL, topics)
└── archive/            # Superseded versions
    ├── golang-concurrency-patterns-v1.md
    └── ...
```

### Markdown File Format

```markdown
---
id: golang-concurrency-patterns
title: "Go Concurrency Patterns: Beyond WaitGroups"
source_url: "https://blog.example.com/go-concurrency-patterns"
site: "Example Blog"
author: "Jane Smith"
language: en
scraped_at: 2026-07-22T10:30:00Z
updated_at: 2026-07-22T10:30:00Z
content_hash: "sha256:a1b2c3d4..."
topics:
  - golang
  - concurrency
  - goroutines
primary_category: programming
difficulty: intermediate
word_count: 1847
lead_image: "https://example.com/image.jpg"
status: active          # active | archived | draft
superseded_by: ""       # filename of replacement version
---

## Quick Summary

This article covers Go concurrency patterns including fan-out/fan-in,
pipeline, and worker pool patterns with practical code examples.

---

# Go Concurrency Patterns: Beyond WaitGroups

[article content as clean markdown...]
```

### Go Code for Storage

```go
package store

import (
    "crypto/sha256"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "time"

    "gopkg.in/yaml.v3"
)

type Frontmatter struct {
    ID             string    `yaml:"id"`
    Title          string    `yaml:"title"`
    SourceURL      string    `yaml:"source_url"`
    Site           string    `yaml:"site"`
    Author         string    `yaml:"author"`
    Language       string    `yaml:"language"`
    ScrapedAt      time.Time `yaml:"scraped_at"`
    UpdatedAt      time.Time `yaml:"updated_at"`
    ContentHash    string    `yaml:"content_hash"`
    Topics         []string  `yaml:"topics"`
    PrimaryCategory string  `yaml:"primary_category"`
    Difficulty     string    `yaml:"difficulty"`
    WordCount      int       `yaml:"word_count"`
    LeadImage      string    `yaml:"lead_image,omitempty"`
    Status         string    `yaml:"status"`
    SupersededBy   string    `yaml:"superseded_by,omitempty"`
}

type ArticleStore struct {
    baseDir string
}

func NewArticleStore(baseDir string) *ArticleStore {
    os.MkdirAll(filepath.Join(baseDir, "articles"), 0755)
    os.MkdirAll(filepath.Join(baseDir, "archive"), 0755)
    return &ArticleStore{baseDir: baseDir}
}

func (s *ArticleStore) Save(article *Article, content string, meta Frontmatter) error {
    slug := slugify(meta.Title)
    path := filepath.Join(s.baseDir, "articles", slug+".md")

    // Check if file exists and content changed — archive old version
    if existing, err := os.ReadFile(path); err == nil {
        existingHash := extractHash(string(existing))
        newHash := hashContent(content)
        if existingHash != newHash {
            archivePath := filepath.Join(s.baseDir, "archive", slug+"-v1.md")
            os.Rename(path, archivePath)
            meta.SupersededBy = archivePath
        }
    }

    meta.ID = slug
    meta.ScrapedAt = time.Now().UTC()
    meta.UpdatedAt = time.Now().UTC()
    meta.ContentHash = "sha256:" + hashContent(content)

    // Render frontmatter + content
    var buf strings.Builder
    buf.WriteString("---\n")
    yamlBytes, _ := yaml.Marshal(meta)
    buf.Write(yamlBytes)
    buf.WriteString("---\n\n")
    buf.WriteString(content)

    return os.WriteFile(path, []byte(buf.String()), 0644)
}

func (s *ArticleStore) FindByURL(url string) (*Frontmatter, bool) {
    articlesDir := filepath.Join(s.baseDir, "articles")
    files, _ := filepath.Glob(filepath.Join(articlesDir, "*.md"))

    for _, f := range files {
        data, _ := os.ReadFile(f)
        fm, _ := parseFrontmatter(string(data))
        if fm != nil && fm.SourceURL == url {
            return fm, true
        }
    }
    return nil, false
}

func hashContent(content string) string {
    h := sha256.Sum256([]byte(content))
    return fmt.Sprintf("%x", h[:8])
}

func slugify(title string) string {
    // Lowercase, replace spaces with hyphens, remove special chars
    slug := strings.ToLower(title)
    slug = strings.Map(func(r rune) rune {
        if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
            return r
        }
        if r == ' ' || r == '_' {
            return '-'
        }
        return -1
    }, slug)
    // Collapse multiple hyphens
    for strings.Contains(slug, "--") {
        slug = strings.ReplaceAll(slug, "--", "-")
    }
    return strings.Trim(slug, "-")
}

func extractHash(content string) string {
    if idx := strings.Index(content, "content_hash:"); idx != -1 {
        line := content[idx:]
        if end := strings.IndexByte(line, '\n'); end != -1 {
            line = line[:end]
        }
        return strings.TrimSpace(strings.TrimPrefix(line, "content_hash:"))
    }
    return ""
}

func parseFrontmatter(content string) (*Frontmatter, error) {
    if !strings.HasPrefix(content, "---") {
        return nil, fmt.Errorf("no frontmatter")
    }
    rest := strings.TrimPrefix(content, "---")
    idx := strings.Index(rest, "\n---")
    if idx == -1 {
        return nil, fmt.Errorf("unclosed frontmatter")
    }
    yamlText := rest[:idx]

    var fm Frontmatter
    if err := yaml.Unmarshal([]byte(yamlText), &fm); err != nil {
        return nil, err
    }
    return &fm, nil
}
```

### Pipeline Orchestration

```go
package pipeline

func ProcessURL(ctx context.Context, url string, store *ArticleStore, llmClient *openai.Client) error {
    // 1. Check if already scraped
    if _, exists := store.FindByURL(url); exists {
        log.Printf("already scraped: %s", url)
        return nil
    }

    // 2. Scrape
    article, err := scraper.ScrapeURL(ctx, url)
    if err != nil {
        return fmt.Errorf("scrape: %w", err)
    }

    // 3. Validate with LLM
    validation, err := llm.ValidateContent(ctx, llmClient, article.Content)
    if err != nil {
        return fmt.Errorf("validate: %w", err)
    }
    if !validation.IsValid {
        log.Printf("rejected %s: %v", url, validation.Reasons)
        return nil
    }

    // 4. Transform with LLM
    cleaned, err := llm.TransformContent(ctx, llmClient, article.Content)
    if err != nil {
        return fmt.Errorf("transform: %w", err)
    }

    // 5. Categorize
    cat, err := llm.Categorize(ctx, llmClient, article.Title, cleaned)
    if err != nil {
        return fmt.Errorf("categorize: %w", err)
    }

    // 6. Store
    meta := Frontmatter{
        Title:           article.Title,
        SourceURL:       article.URL,
        Site:            article.Site,
        Author:          article.Author,
        Language:        article.Language,
        Topics:          validation.Topics,
        PrimaryCategory: cat.Primary,
        Difficulty:      cat.Difficulty,
        WordCount:       article.WordCount,
        LeadImage:       article.Image,
        Status:          "active",
    }

    return store.Save(article, cleaned, meta)
}
```

---

## Key Decisions & Trade-offs

| Decision | Rationale |
|----------|-----------|
| go-defuddle over raw Colly extraction | Defuddle has proven content scoring (F-score 0.91+), handles edge cases, outputs Markdown directly. Colly alone would require reimplementing Readability. |
| Filesystem over SQLite/Postgres | For a personal learning tool with <10K articles, filesystem + grep is simpler and more portable. Can migrate to SQLite later if needed. |
| YAML frontmatter over JSON sidecar | Single file per article, human-readable, Obsidian-compatible (user could browse content in Obsidian). |
| Content hash for versioning | Detect changes without re-scraping. Archive old versions with `superseded_by` link. |
| GPT-4o-mini for validation/categorize | 95% cheaper than GPT-4o, quality is sufficient for boolean decisions and topic tagging. |

## Dependencies

```
go get github.com/gocolly/colly/v2
go get github.com/vaayne/go-defuddle
go get github.com/openai/openai-go
go get gopkg.in/yaml.v3
```

## Source References

- Defuddle Go: https://github.com/vaayne/go-defuddle
- go-trafilatura (alternative, F-score 0.90): https://pkg.go.dev/github.com/goto-opensource/go-trafilatura
- semantic-markdown (alternative): https://pkg.go.dev/github.com/thorstenpfister/semantic-markdown
- openai-go SDK: https://github.com/openai/openai-go
- Colly docs: https://go-colly.org/docs/
- Prompt engineering: https://developers.openai.com/api/docs/guides/prompt-engineering
