package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

// Client — wiring per content-pipeline.md and tickets 12/14.
// If OPENAI_API_KEY is empty it falls back to stubs so tracer works without keys.
// Models are config-driven (env overrides) per cost-business-model sibling.

type Client struct {
	oa       *openai.Client
	mini     string // validation/categorize/questions/feedback
	strong   string // transform
	hasKey   bool
}

func New() *Client {
	key := os.Getenv("OPENAI_API_KEY")
	mini := os.Getenv("OPENAI_MINI_MODEL")
	if mini == "" {
		mini = "gpt-4o-mini"
	}
	strong := os.Getenv("OPENAI_STRONG_MODEL")
	if strong == "" {
		strong = "gpt-4o"
	}
	c := &Client{mini: mini, strong: strong, hasKey: key != ""}
	if key != "" {
		cl := openai.NewClient(option.WithAPIKey(key))
		c.oa = &cl
	}
	return c
}

type ValidationResult struct {
	IsValid     bool     `json:"is_valid"`
	IsTechTopic bool     `json:"is_tech_topic"`
	Topics      []string `json:"topics"`
	Summary     string   `json:"summary"`
	Reasons     []string `json:"reasons,omitempty"`
}

const validationSystem = `You are a content validator for a tech learning platform called Kaiboard.
Analyze the article and determine:
1. IS_TECH_TOPIC: Is this about programming, software engineering, devops, databases, networking, security, AI/ML, or related tech topics? NOT tech: cooking, sports, politics, lifestyle, marketing.
2. READABILITY_OK: Is the article well-written, structured, and suitable for reading through typing practice?
3. WORD_COUNT_OK: Is the content between 300 and 5000 words?
4. TOPICS: List 2-5 specific topic tags (e.g., "golang", "docker", "kubernetes", "react", "postgresql", "rest-api").
5. SUMMARY: A 1-2 sentence summary.
Respond as JSON: {"is_valid": bool, "is_tech_topic": bool, "topics": [], "summary": "", "reasons": []}`

func (c *Client) ValidateContent(ctx context.Context, content string) (*ValidationResult, error) {
	if !c.hasKey {
		if len(content) < 300 {
			return &ValidationResult{IsValid: false, Reasons: []string{"too short"}}, nil
		}
		return &ValidationResult{IsValid: true, IsTechTopic: true, Topics: []string{"general"}, Summary: "stub validation — set OPENAI_API_KEY for LLM"}, nil
	}
	resp, err := c.oa.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.ChatModel(c.mini),
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(validationSystem),
			openai.UserMessage(fmt.Sprintf("Validate this article for Kaiboard:\n\n%s", truncate(content, 4000))),
		},
		Temperature: openai.Float(0.1),
	})
	if err != nil {
		return nil, fmt.Errorf("LLM validation: %w", err)
	}
	if len(resp.Choices) == 0 {
		return &ValidationResult{IsValid: true, IsTechTopic: true, Topics: []string{"general"}}, nil
	}
	var r ValidationResult
	if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &r); err != nil {
		// graceful degrade — accept
		return &ValidationResult{IsValid: true, IsTechTopic: true, Topics: []string{"general"}, Summary: strings.TrimSpace(resp.Choices[0].Message.Content)}, nil
	}
	return &r, nil
}

const transformSystem = `You are a content editor for Kaiboard, a typing practice platform.
Transform the article into a clean, typing-friendly format:
RULES:
1. Keep original meaning and technical accuracy intact
2. Remove: ads, newsletter signups, social sharing, author bios, related articles, cookie notices
3. Keep: code blocks (with language tags), tables, lists, headings, images
4. Fix: broken markdown, inconsistent heading levels, missing code block languages
5. Normalize: consistent line breaks, proper paragraph spacing
6. DO NOT: add commentary, change technical content, shorten code examples
Output ONLY the cleaned markdown. No preamble.`

func (c *Client) TransformContent(ctx context.Context, content string) (string, error) {
	if !c.hasKey {
		return content, nil
	}
	resp, err := c.oa.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:       openai.ChatModel(c.strong),
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(transformSystem),
			openai.UserMessage(fmt.Sprintf("Transform this article:\n\n%s", content)),
		},
		Temperature: openai.Float(0.3),
	})
	if err != nil {
		return "", fmt.Errorf("LLM transform: %w", err)
	}
	if len(resp.Choices) == 0 {
		return content, nil
	}
	return resp.Choices[0].Message.Content, nil
}

type Categorization struct {
	Primary       string   `json:"primary"`
	Subcategories []string `json:"subcategories"`
	Difficulty    string   `json:"difficulty"`
}

const categorizeSystem = `Categorize this tech article for a learning platform.
Assign exactly one primary category and 1-3 subcategories.
PRIMARY: programming | web | backend | devops | data | ai-ml | security | tools
Respond as JSON: {"primary": "...", "subcategories": ["..."], "difficulty": "beginner|intermediate|advanced"}`

func (c *Client) Categorize(ctx context.Context, title, content string) (*Categorization, error) {
	if !c.hasKey {
		return &Categorization{Primary: "programming", Subcategories: []string{"general"}, Difficulty: "intermediate"}, nil
	}
	resp, err := c.oa.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.ChatModel(c.mini),
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(categorizeSystem),
			openai.UserMessage(fmt.Sprintf("Title: %s\n\nContent:\n%s", title, truncate(content, 3000))),
		},
		Temperature: openai.Float(0.2),
	})
	if err != nil {
		return nil, fmt.Errorf("LLM categorize: %w", err)
	}
	if len(resp.Choices) == 0 {
		return &Categorization{Primary: "programming"}, nil
	}
	var cat Categorization
	if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &cat); err != nil {
		return &Categorization{Primary: "programming", Subcategories: []string{"general"}, Difficulty: "intermediate"}, nil
	}
	return &cat, nil
}

// GenerateQuestions — ticket 12, 2-3 per chunk, cached by filestore
const questionsSystem = `You are a tutor for Kaiboard. For the given chunk, generate 2-3 questions:
1 recall (what did article claim), 1 comprehension (why/how, explain in own words), 1 connect (when to use / trade-off, may reference similar resource).
Return JSON array: [{"id":"<chunk>-q1","kind":"recall|comprehension|connect","prompt":"…","expected_points":["point1","point2"]}]`

func (c *Client) GenerateQuestions(ctx context.Context, chunk string) ([]map[string]any, error) {
	if !c.hasKey {
		return []map[string]any{
			{"id": "q1", "kind": "recall", "prompt": "What is the key idea in this chunk? Summarize in 2-3 sentences."},
			{"id": "q2", "kind": "comprehension", "prompt": "Why does the article argue this approach? What would break without it?"},
		}, nil
	}
	resp, err := c.oa.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.ChatModel(c.mini),
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(questionsSystem),
			openai.UserMessage(truncate(chunk, 3500)),
		},
		Temperature: openai.Float(0.4),
	})
	if err != nil {
		return nil, err
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("empty LLM response")
	}
	var qs []map[string]any
	if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &qs); err != nil {
		// fallback
		return []map[string]any{{"kind": "recall", "prompt": strings.TrimSpace(resp.Choices[0].Message.Content)}}, nil
	}
	return qs, nil
}

// MentorFeedback — ticket 14, hint→reveal, vibe mentoring (never writes answer, explains why)
const mentorSystem = `You are Kaiboard's vibe mentor. Judge the user's free-text answer leniently against expected points.
- If missing key points: give ONE concrete hint, explain why it matters, cite the chunk. End with [Ask why] [Reveal].
- If good: affirm what was captured, add nuance, end with [Challenge].
- Never write the full answer unprompted; only reveal on explicit "reveal" or second miss. Keep to ≤3 sentences for hint, ≤6 for reveal.`

func (c *Client) MentorFeedback(ctx context.Context, question, answer string, expected []string) (string, bool, error) {
	if !c.hasKey {
		if len(answer) < 20 {
			return "Hint: try to explain in your own words — what would you tell a teammate? [Ask why]", false, nil
		}
		return "Nice — you captured " + expected[0] + ". That's the core trade-off. [Challenge]", false, nil
	}
	resp, err := c.oa.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.ChatModel(c.mini),
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(mentorSystem),
			openai.UserMessage(fmt.Sprintf("Question: %s\nExpected points: %v\nUser answer: %s", question, expected, answer)),
		},
		Temperature: openai.Float(0.4),
	})
	if err != nil {
		return "", false, err
	}
	if len(resp.Choices) == 0 {
		return "Hint: consider the key points — " + strings.Join(expected, ", "), false, nil
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content), false, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n\n[...truncated...]"
}
