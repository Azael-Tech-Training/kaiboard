package scraper

import (
	"context"
	"fmt"
	"strings"

	"github.com/gocolly/colly/v2"
	"github.com/vaayne/go-defuddle"
)

// Article — extracted + markdown (see content-pipeline.md)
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
	Image       string
}

// ScrapeURL fetches and extracts main content via Colly + go-defuddle.
// Implements Content Pipeline: Colly fetch → defuddle Parse (ticket 02).
// Falls back to raw HTML→markdown if defuddle fails (graceful degrade per ticket 10).
func ScrapeURL(ctx context.Context, url string) (*Article, error) {
	parser, err := defuddle.NewParser()
	if err != nil {
		return nil, fmt.Errorf("create parser: %w", err)
	}
	defer parser.Close()

	var rawHTML string
	var fetchErr error
	c := colly.NewCollector(
		colly.UserAgent("KaiboardBot/1.0 (learning-content-scraper)"),
	)
	c.OnResponse(func(r *colly.Response) {
		rawHTML = string(r.Body)
	})
	c.OnError(func(_ *colly.Response, e error) { fetchErr = e })
	if err := c.Visit(url); err != nil {
		return nil, fmt.Errorf("fetch %s: %w", url, err)
	}
	c.Wait()
	if fetchErr != nil {
		return nil, fmt.Errorf("fetch %s: %w", url, fetchErr)
	}
	if rawHTML == "" {
		return nil, fmt.Errorf("empty response for %s", url)
	}

	result, err := parser.Parse(rawHTML, url, &defuddle.Options{Markdown: true})
	if err != nil {
		// graceful degrade: return raw without defuddle
		return &Article{Title: url, URL: url, Content: rawHTML, WordCount: len(strings.Fields(rawHTML))}, nil
	}
	if result.Markdown == "" || len(strings.Fields(result.Markdown)) < 50 {
		return nil, fmt.Errorf("empty extraction for %s — JS-only or paywalled (unsupported in v1)", url)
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
