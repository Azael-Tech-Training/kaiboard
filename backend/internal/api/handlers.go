package api

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"kaiboard/internal/llm"
	"kaiboard/internal/model"
	"kaiboard/internal/scraper"
	"kaiboard/internal/store"
)

type Handler struct {
	pool      *pgxpool.Pool
	fs        *store.FileStore
	llm       *llm.Client
	scrapeSem chan struct{} // global semaphore: 2 concurrent scrapes (ticket 11)
	llmSem    chan struct{} // 2 concurrent LLM calls
}

func New(pool *pgxpool.Pool, fs *store.FileStore, llmClient *llm.Client) *Handler {
	return &Handler{
		pool:      pool,
		fs:        fs,
		llm:       llmClient,
		scrapeSem: make(chan struct{}, 2),
		llmSem:    make(chan struct{}, 2),
	}
}

func (h *Handler) Register(r *gin.Engine) {
	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
		v1.POST("/bookmarks", h.CreateBookmark)
		v1.GET("/bookmarks", h.ListBookmarks)
		v1.GET("/bookmarks/:id", h.GetBookmark)
		v1.GET("/bookmarks/:id/chunks", h.ListChunks)
		v1.GET("/bookmarks/:id/chunks/:chunkId", h.GetChunk)
		v1.POST("/chunks/:chunkId/answers", h.SubmitAnswer)
		v1.POST("/chunks/:chunkId/reveal", h.Reveal)
		v1.POST("/chunks/:chunkId/typing-sessions", h.CreateTypingSession)
		v1.GET("/chunks/:chunkId/typing-sessions", h.ListTypingSessions)
		v1.GET("/exports/:bookmarkId", h.ExportSnapshot)
	}
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
}

// CreateBookmark — on-demand scraping, hybrid error philosophy (ticket 10)
func (h *Handler) CreateBookmark(c *gin.Context) {
	var req struct{ URL string `json:"url" binding:"required,url"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, model.APIError{Code: "validation_error", Message: err.Error()})
		return
	}
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "demo-user" // tracer: no auth yet (ticket 05: OAuth only later)
	}

	// Duplicate URLs reuse content (ticket 10)
	if slug, ok := h.fs.FindByURL(req.URL); ok {
		fm, _ := h.fs.LoadFrontmatter(slug)
		c.JSON(200, gin.H{"id": slug, "title": fm.Title, "reused": true})
		return
	}

	// Concurrency cap (ticket 11)
	select {
	case h.scrapeSem <- struct{}{}:
		defer func() { <-h.scrapeSem }()
	default:
		c.JSON(429, model.APIError{Code: "busy", Message: "too many concurrent scrapes, retry shortly", Retryable: true})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	article, err := scraper.ScrapeURL(ctx, req.URL)
	if err != nil {
		c.JSON(502, model.APIError{Code: "scrape_error", Message: err.Error(), Retryable: true})
		return
	}

	// One auto-retry wrapper for LLM (ticket 10) — tracer stub won't fail
	validation, err := withRetry(ctx, func() (*model.APIError, any, error) {
		v, e := h.llm.ValidateContent(ctx, article.Content)
		if e != nil {
			return nil, nil, e
		}
		if !v.IsValid {
			return &model.APIError{Code: "validation_error", Message: fmt.Sprintf("rejected: %v", v.Reasons)}, nil, nil
		}
		return nil, v, nil
	})
	if err != nil {
		c.JSON(502, model.APIError{Code: "llm_error", Message: err.Error(), Retryable: true})
		return
	}
	if validation != nil {
		c.JSON(422, validation)
		return
	}

	cleaned, _ := h.llm.TransformContent(ctx, article.Content)
	cat, _ := h.llm.Categorize(ctx, article.Title, cleaned)

	meta := model.Frontmatter{
		Title:           article.Title,
		SourceURL:       article.URL,
		Site:            article.Site,
		Author:          article.Author,
		Language:        article.Language,
		Topics:          []string{cat.Primary},
		PrimaryCategory: cat.Primary,
		Difficulty:      cat.Difficulty,
		LeadImage:       article.Image,
		Status:          "active",
	}
	chunks, err := h.fs.Save(meta, cleaned)
	if err != nil {
		c.JSON(500, model.APIError{Code: "scrape_error", Message: err.Error()})
		return
	}
	// Save computes slug as ID — reload it
	savedSlug, ok := h.fs.FindByURL(article.URL)
	if !ok {
		savedSlug = chunks[0].BookmarkID
	}

	// Postgres bookmark row (best-effort for tracer)
	if h.pool != nil {
		_, _ = h.pool.Exec(ctx, `INSERT INTO bookmarks(id,user_id,source_url,title,status) VALUES($1,$2,$3,$4,'active') ON CONFLICT DO NOTHING`, savedSlug, userID, meta.SourceURL, meta.Title)
	}

	// Async similar resources (ticket 13) — non-blocking, tracer skips
	go func() { _ = chunks }()

	c.JSON(201, gin.H{"id": savedSlug, "title": article.Title, "chunks": len(chunks)})
}

func (h *Handler) ListBookmarks(c *gin.Context) {
	list, _ := h.fs.ListBookmarks()
	c.JSON(200, gin.H{"data": list})
}

func (h *Handler) GetBookmark(c *gin.Context) {
	slug := c.Param("id")
	fm, err := h.fs.LoadFrontmatter(slug)
	if err != nil {
		c.JSON(404, model.APIError{Code: "not_found", Message: "bookmark not found"})
		return
	}
	chunks, _, _ := h.fs.LoadChunks(slug)
	c.JSON(200, gin.H{"meta": fm, "chunks": len(chunks)})
}

func (h *Handler) ListChunks(c *gin.Context) {
	slug := c.Param("id")
	chunks, fm, err := h.fs.LoadChunks(slug)
	if err != nil {
		c.JSON(404, model.APIError{Code: "not_found", Message: "bookmark not found"})
		return
	}
	c.JSON(200, gin.H{"meta": fm, "chunks": chunks})
}

func (h *Handler) GetChunk(c *gin.Context) {
	slug := c.Param("id")
	chunkID := c.Param("chunkId")
	chunks, _, err := h.fs.LoadChunks(slug)
	if err != nil {
		c.JSON(404, model.APIError{Code: "not_found", Message: "bookmark not found"})
		return
	}
	for _, ch := range chunks {
		if ch.ID == chunkID || ch.ID == slug+"-"+chunkID {
			c.JSON(200, ch)
			return
		}
	}
	c.JSON(404, model.APIError{Code: "not_found", Message: "chunk not found"})
}

func (h *Handler) SubmitAnswer(c *gin.Context) {
	var req struct {
		QuestionID string `json:"question_id" binding:"required"`
		AnswerText string `json:"answer_text" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, model.APIError{Code: "validation_error", Message: err.Error()})
		return
	}
	// Rate-limited mentor feedback (ticket 04 API design: per-user)
	select {
	case h.llmSem <- struct{}{}:
		defer func() { <-h.llmSem }()
	default:
		c.JSON(429, model.APIError{Code: "busy", Message: "LLM busy, retry shortly", Retryable: true})
		return
	}
	feedback, revealed, _ := h.llm.MentorFeedback(c.Request.Context(), req.QuestionID, req.AnswerText, []string{"key point"})
	id := uuid.NewString()
	if h.pool != nil {
		_, _ = h.pool.Exec(c.Request.Context(), `INSERT INTO teach_turns(id,user_id,chunk_id,question_id,answer_text,feedback,revealed) VALUES($1,'demo-user',$2,$3,$4,$5,$6)`, id, c.Param("chunkId"), req.QuestionID, req.AnswerText, feedback, revealed)
	}
	c.JSON(200, gin.H{"feedback": feedback, "revealed": revealed, "id": id})
}

func (h *Handler) Reveal(c *gin.Context) {
	c.JSON(200, gin.H{"feedback": "Reveal: the article's core framing is … (citation). [Challenge]", "revealed": true})
}

func (h *Handler) CreateTypingSession(c *gin.Context) {
	var req struct {
		WPM      float64 `json:"wpm" binding:"required"`
		Accuracy float64 `json:"accuracy" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, model.APIError{Code: "validation_error", Message: err.Error()})
		return
	}
	chunkID := c.Param("chunkId")
	id := uuid.NewString()
	if h.pool != nil {
		_, _ = h.pool.Exec(c.Request.Context(), `INSERT INTO typing_sessions(id,user_id,chunk_id,wpm,accuracy) VALUES($1,'demo-user',$2,$3,$4)`, id, chunkID, req.WPM, req.Accuracy)
	}
	c.JSON(201, gin.H{"id": id, "wpm": req.WPM, "accuracy": req.Accuracy})
}

func (h *Handler) ListTypingSessions(c *gin.Context) {
	chunkID := c.Param("chunkId")
	if h.pool == nil {
		c.JSON(200, gin.H{"data": []any{}})
		return
	}
	rows, err := h.pool.Query(c.Request.Context(), `SELECT id,wpm,accuracy,created_at FROM typing_sessions WHERE chunk_id=$1 ORDER BY created_at DESC LIMIT 20`, chunkID)
	if err != nil {
		c.JSON(200, gin.H{"data": []any{}, "warning": "db unavailable"})
		return
	}
	defer rows.Close()
	var out []gin.H
	for rows.Next() {
		var id string
		var wpm, acc float64
		var at time.Time
		_ = rows.Scan(&id, &wpm, &acc, &at)
		out = append(out, gin.H{"id": id, "wpm": wpm, "accuracy": acc, "created_at": at})
	}
	c.JSON(200, gin.H{"data": out})
}

func (h *Handler) ExportSnapshot(c *gin.Context) {
	slug := c.Param("bookmarkId")
	slug = trimMDSuffix(slug)
	fm, err := h.fs.LoadFrontmatter(slug)
	if err != nil {
		c.JSON(404, model.APIError{Code: "not_found", Message: "bookmark not found"})
		return
	}
	chunks, _, _ := h.fs.LoadChunks(slug)
	// Derived Markdown snapshot per CONTEXT.md:Export Snapshot
	c.Header("Content-Type", "text/markdown; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s-learned.md\"", slug))
	fmt.Fprintf(c.Writer, "---\ntitle: %q\nsource_url: %q\nscraped_at: %q\ntopics: [%s]\nchunks: %d\n---\n\n# %s\n\n", fm.Title, fm.SourceURL, fm.ScrapedAt.Format(time.RFC3339), fm.PrimaryCategory, len(chunks), fm.Title)
	for _, ch := range chunks {
		fmt.Fprintf(c.Writer, "## Chunk %d\n\n%s\n\n", ch.Order, ch.Content)
	}
}

func trimMDSuffix(s string) string { return strings.TrimSuffix(s, ".md") }

var _ = sync.OnceFunc

func withRetry[T any](ctx context.Context, fn func() (*model.APIError, T, error)) (*model.APIError, error) {
	apiErr, val, err := fn()
	if err != nil {
		// one auto-retry per ticket 10 hybrid philosophy
		time.Sleep(400 * time.Millisecond)
		apiErr2, _, err2 := fn()
		if err2 != nil {
			return nil, err2
		}
		if apiErr2 != nil {
			return apiErr2, nil
		}
		_ = val
		return nil, nil
	}
	if apiErr != nil {
		return apiErr, nil
	}
	return nil, nil
}
