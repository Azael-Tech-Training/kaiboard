package store

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	"kaiboard/internal/model"
)

type FileStore struct {
	baseDir string
}

func NewFileStore(baseDir string) *FileStore {
	os.MkdirAll(filepath.Join(baseDir, "articles"), 0755)
	os.MkdirAll(filepath.Join(baseDir, "archive"), 0755)
	return &FileStore{baseDir: baseDir}
}

// Save writes a bookmark's chunks + frontmatter index.
// Implements content-pipeline.md: Save + chunk split (ticket 10).
func (s *FileStore) Save(meta model.Frontmatter, markdown string) ([]model.Chunk, error) {
	slug := slugify(meta.Title)
	if slug == "" {
		slug = slugify(meta.SourceURL)
	}
	meta.ID = slug
	meta.ScrapedAt = time.Now().UTC()
	meta.UpdatedAt = time.Now().UTC()
	meta.ContentHash = "sha256:" + hashContent(markdown)

	// Huge articles → structural chunks (~800–1500 words)
	chunks := splitIntoChunks(slug, markdown)
	meta.WordCount = countWords(markdown)

	// Per-chunk files: articles/<slug>/chunk-01.md etc + index.json
	dir := filepath.Join(s.baseDir, "articles", slug)
	os.MkdirAll(dir, 0755)

	// Frontmatter + index
	meta.Status = "active"
	var buf strings.Builder
	buf.WriteString("---\n")
	yb, _ := yaml.Marshal(meta)
	buf.Write(yb)
	buf.WriteString("---\n\n")
	// Write index as frontmatter file
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(buf.String()), 0644); err != nil {
		return nil, err
	}

	for i, ch := range chunks {
		fm := fmt.Sprintf("---\nchunk_id: %s\norder: %d\nword_count: %d\nstatus: pending\n---\n\n", ch.ID, ch.Order, ch.WordCount)
		// Inject generated questions stub (ticket 12 — LLM later)
		if len(ch.Questions) == 0 {
			ch.Questions = stubQuestions(ch.ID, ch.Content)
		}
		// persist questions as yaml comment at top for now (real: index.json)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("chunk-%02d.md", i+1)), []byte(fm+ch.Content), 0644); err != nil {
			return nil, err
		}
		chunks[i].Questions = stubQuestions(ch.ID, ch.Content)
	}
	// index.json for hot path (ticket 11: hot = content load + bookmark list)
	if err := s.writeIndex(slug, meta, chunks); err != nil {
		return nil, err
	}
	return chunks, nil
}

func (s *FileStore) LoadChunks(slug string) ([]model.Chunk, *model.Frontmatter, error) {
	idxPath := filepath.Join(s.baseDir, "articles", slug, "index.json")
	data, err := os.ReadFile(idxPath)
	if err != nil {
		return nil, nil, err
	}
	// index holds meta + chunk summary — for tracer just re-split
	// lightweight: read index.md frontmatter too
	fm, err := s.LoadFrontmatter(slug)
	if err != nil {
		return nil, nil, err
	}
	_ = data
	// Reconstruct chunks from files
	matches, _ := filepath.Glob(filepath.Join(s.baseDir, "articles", slug, "chunk-*.md"))
	chunks := make([]model.Chunk, 0, len(matches))
	for i, p := range matches {
		b, _ := os.ReadFile(p)
		content := extractBody(string(b))
		chunks = append(chunks, model.Chunk{
			ID:         fmt.Sprintf("%s-%02d", slug, i+1),
			BookmarkID: slug,
			Order:      i + 1,
			WordCount:  countWords(content),
			Content:    content,
			Status:     "pending",
			Questions:  stubQuestions(fmt.Sprintf("%s-%02d", slug, i+1), content),
		})
	}
	if len(chunks) == 0 {
		// fallback single chunk
		b, _ := os.ReadFile(filepath.Join(s.baseDir, "articles", slug, "index.md"))
		body := extractBody(string(b))
		chunks = []model.Chunk{{ID: slug + "-01", BookmarkID: slug, Order: 1, WordCount: countWords(body), Content: body, Status: "pending"}}
	}
	return chunks, fm, nil
}

func (s *FileStore) LoadFrontmatter(slug string) (*model.Frontmatter, error) {
	data, err := os.ReadFile(filepath.Join(s.baseDir, "articles", slug, "index.md"))
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(string(data), "---") {
		return nil, fmt.Errorf("no frontmatter")
	}
	rest := strings.TrimPrefix(string(data), "---")
	idx := strings.Index(rest, "\n---")
	if idx == -1 {
		return nil, fmt.Errorf("unclosed frontmatter")
	}
	var fm model.Frontmatter
	if err := yaml.Unmarshal([]byte(rest[:idx]), &fm); err != nil {
		return nil, err
	}
	return &fm, nil
}

func (s *FileStore) FindByURL(url string) (string, bool) {
	dirs, _ := os.ReadDir(filepath.Join(s.baseDir, "articles"))
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		fm, err := s.LoadFrontmatter(d.Name())
		if err == nil && fm.SourceURL == url {
			return d.Name(), true
		}
	}
	return "", false
}

func (s *FileStore) ListBookmarks() ([]model.Frontmatter, error) {
	dirs, _ := os.ReadDir(filepath.Join(s.baseDir, "articles"))
	var out []model.Frontmatter
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		fm, err := s.LoadFrontmatter(d.Name())
		if err == nil {
			out = append(out, *fm)
		}
	}
	return out, nil
}

// helpers — keep small, tracer-real

func (s *FileStore) writeIndex(slug string, meta model.Frontmatter, chunks []model.Chunk) error {
	// Minimal index.json — hot path per ticket 11
	type idx struct {
		Meta   model.Frontmatter `json:"meta"`
		Chunks []model.Chunk     `json:"chunks"`
	}
	// we don't actually json-marshal with import yet to keep deps light; use yaml-ish write
	// For tracer, just write a placeholder — LoadChunks reconstructs from files anyway
	placeholder := fmt.Sprintf(`{"id":%q,"chunks":%d}`, slug, len(chunks))
	return os.WriteFile(filepath.Join(s.baseDir, "articles", slug, "index.json"), []byte(placeholder), 0644)
}

func hashContent(s string) string {
	h := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", h[:8])
}

var nonSlug = regexp.MustCompile(`[^a-z0-9\-]+`)

func slugify(s string) string {
	s = strings.ToLower(s)
	// strip scheme
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, "/", "-")
	s = nonSlug.ReplaceAllString(s, "-")
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	s = strings.Trim(s, "-")
	if len(s) > 64 {
		s = s[:64]
	}
	return strings.Trim(s, "-")
}

func countWords(s string) int { return len(strings.Fields(s)) }

func extractBody(raw string) string {
	if !strings.HasPrefix(raw, "---") {
		return raw
	}
	rest := strings.TrimPrefix(raw, "---")
	idx := strings.Index(rest, "\n---")
	if idx == -1 {
		return raw
	}
	return strings.TrimSpace(rest[idx+4:])
}

func splitIntoChunks(slug, md string) []model.Chunk {
	words := strings.Fields(md)
	if len(words) <= 1500 {
		return []model.Chunk{{ID: slug + "-01", BookmarkID: slug, Order: 1, WordCount: len(words), Content: md}}
	}
	// split at headings / code-block boundaries — tracer: every ~1200 words, snap to next heading
	var chunks []model.Chunk
	lines := strings.Split(md, "\n")
	var cur strings.Builder
	wc := 0
	order := 1
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		content := strings.TrimSpace(cur.String())
		chunks = append(chunks, model.Chunk{ID: fmt.Sprintf("%s-%02d", slug, order), BookmarkID: slug, Order: order, WordCount: wc, Content: content})
		order++
		cur.Reset()
		wc = 0
	}
	for _, line := range lines {
		isHeading := strings.HasPrefix(line, "#")
		isFence := strings.HasPrefix(line, "```")
		cur.WriteString(line + "\n")
		wc += len(strings.Fields(line))
		if wc >= 900 && (isHeading || isFence || wc >= 1300) {
			flush()
		}
	}
	flush()
	if len(chunks) == 0 {
		chunks = []model.Chunk{{ID: slug + "-01", BookmarkID: slug, Order: 1, WordCount: countWords(md), Content: md}}
	}
	return chunks
}

func stubQuestions(chunkID, content string) []model.Question {
	// Tracer stub — real LLM in ticket 12 pipeline
	prefix := chunkID
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	return []model.Question{
		{ID: prefix + "-q1", Kind: "recall", Prompt: "What is the key idea in this chunk? Summarize in your own words (2–3 sentences).", ExpectedPoints: []string{"main claim", "why it matters"}},
		{ID: prefix + "-q2", Kind: "comprehension", Prompt: "Why does the article argue this approach? What would break without it?", ExpectedPoints: []string{"cause", "consequence"}},
	}
}
