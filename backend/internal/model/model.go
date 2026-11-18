package model

import "time"

// Bookmark — PostgreSQL row (users/bookmarks/progress per Decisions so far)
type Bookmark struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	SourceURL string    `json:"source_url"`
	Title     string    `json:"title"`
	Status    string    `json:"status"` // active | archived | error
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Frontmatter — YAML frontmatter per content-pipeline.md:5
type Frontmatter struct {
	ID              string    `yaml:"id" json:"id"`
	Title           string    `yaml:"title" json:"title"`
	SourceURL       string    `yaml:"source_url" json:"source_url"`
	Site            string    `yaml:"site" json:"site"`
	Author          string    `yaml:"author" json:"author"`
	Language        string    `yaml:"language" json:"language"`
	ScrapedAt       time.Time `yaml:"scraped_at" json:"scraped_at"`
	UpdatedAt       time.Time `yaml:"updated_at" json:"updated_at"`
	ContentHash     string    `yaml:"content_hash" json:"content_hash"`
	Topics          []string  `yaml:"topics" json:"topics"`
	PrimaryCategory string    `yaml:"primary_category" json:"primary_category"`
	Difficulty      string    `yaml:"difficulty" json:"difficulty"`
	WordCount       int       `yaml:"word_count" json:"word_count"`
	LeadImage       string    `yaml:"lead_image,omitempty" json:"lead_image,omitempty"`
	Status          string    `yaml:"status" json:"status"`
	SupersededBy    string    `yaml:"superseded_by,omitempty" json:"superseded_by,omitempty"`
}

// Chunk — structural segment per CONTEXT.md:Chunk (~800-1500 words)
type Chunk struct {
	ID        string     `json:"id"`
	BookmarkID string    `json:"bookmark_id"`
	Order     int        `json:"order"`
	WordCount int        `json:"word_count"`
	Content   string     `json:"content"` // markdown for this chunk
	Status    string     `json:"status"`  // pending | typed | attempted | mastered
	Questions []Question `json:"questions,omitempty"`
}

// Question — per chunk, generated once, cached (ticket 12)
type Question struct {
	ID             string   `json:"id"`
	Kind           string   `json:"kind"` // recall | comprehension | connect
	Prompt         string   `json:"prompt"`
	ExpectedPoints []string `json:"expected_points,omitempty"`
	ResourceHint   *string  `json:"resource_hint,omitempty"`
}

// SimilarResource — per chunk, async "Go deeper" (ticket 12+13)
type SimilarResource struct {
	URL    string `json:"url"`
	Title  string `json:"title"`
	Source string `json:"source"`
	Reason string `json:"reason"`
}

// TeachTurn — answer + mentor feedback (ticket 12, Postgres per Decisions)
type TeachTurn struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	ChunkID    string    `json:"chunk_id"`
	QuestionID string    `json:"question_id"`
	AnswerText string    `json:"answer_text"`
	Feedback   string    `json:"feedback"`
	Revealed   bool      `json:"revealed"`
	CreatedAt  time.Time `json:"created_at"`
}

// TypingSession — per CONTEXT.md:Typing Session, checkpointed every 30s
type TypingSession struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	ChunkID   string    `json:"chunk_id"`
	WPM       float64   `json:"wpm"`
	Accuracy  float64   `json:"accuracy"`
	CreatedAt time.Time `json:"created_at"`
}

// APIError — typed error for hybrid error philosophy (ticket 10)
type APIError struct {
	Code    string `json:"code"`    // validation_error | scrape_error | llm_error | busy | not_found
	Message string `json:"message"`
	Retryable bool `json:"retryable"`
}
