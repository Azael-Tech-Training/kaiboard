package scraper

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"
)

// SourceType constants identify where a bookmark was scraped from.
const (
	SourceWeb = "web"
	SourceX   = "x"
	SourcePDF = "pdf"
)

// ImageArtifact represents an image/diagram found inside a checkpoint that can be
// visually inspected and claimed for gameology XP and badges.
type ImageArtifact struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Alt       string `json:"alt"`
	Caption   string `json:"caption,omitempty"`
	Inspected bool   `json:"inspected"`
	Note      string `json:"note,omitempty"`
}

// RabbitHole represents a source link embedded in a checkpoint's text that can
// be discovered while typing and dived into as a side-quest bookmark.
type RabbitHole struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	URL         string `json:"url"`
	Host        string `json:"host"`
	AnchorStart int    `json:"anchorStart"`
	AnchorEnd   int    `json:"anchorEnd"`
	Discovered  bool   `json:"discovered"`
	Visited     bool   `json:"visited"`
}

// ContentBlock represents a formatted typable block inside a Checkpoint
// (paragraph, indented list-item, ordered-item, blockquote, or subheading)
// whose Start..End offsets map directly into Checkpoint.Text.
type ContentBlock struct {
	Type  string `json:"type"`            // "paragraph" | "list-item" | "ordered-item" | "blockquote" | "subheading"
	Depth int    `json:"depth,omitempty"` // list nesting depth (1, 2, 3...)
	Order int    `json:"order,omitempty"` // 1-based index for ordered-item
	Text  string `json:"text"`            // exact typable ASCII text for this block
	Start int    `json:"start"`           // inclusive byte/char offset in Checkpoint.Text
	End   int    `json:"end"`             // exclusive byte/char offset in Checkpoint.Text
}

// Checkpoint represents a subtitle/section-based playable typing stage.
type Checkpoint struct {
	ID          string          `json:"id"`
	Index       int             `json:"index"`
	Title       string          `json:"title"`
	Section     string          `json:"section"`
	Text        string          `json:"text"`
	Blocks      []ContentBlock  `json:"blocks,omitempty"`
	WordCount   int             `json:"wordCount"`
	XPReward    int             `json:"xpReward"`
	Completed   bool            `json:"completed"`
	BestWPM     float64         `json:"bestWpm"`
	BestAcc     float64         `json:"bestAccuracy"`
	Stars       int             `json:"stars"` // 0..3 gamelogy star rating
	RabbitHoles []RabbitHole    `json:"rabbitHoles"`
	Images      []ImageArtifact `json:"images"`
}

// ScrapedArticle is the structured, typable result of scraping a web page, X post, or PDF.
type ScrapedArticle struct {
	URL         string       `json:"url"`
	Host        string       `json:"host"`
	SourceType  string       `json:"sourceType"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Checkpoints []Checkpoint `json:"checkpoints"`
	TotalWords  int          `json:"totalWords"`
	TotalLinks  int          `json:"totalLinks"`
	TotalImages int          `json:"totalImages"`
}

// Scraper fetches and parses web pages, X posts/articles, and PDFs into typable checkpoints.
type Scraper struct {
	client *http.Client
}

// New creates a Scraper with sensible HTTP defaults.
func New() *Scraper {
	return &Scraper{
		client: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

// DetectSourceType classifies a URL as "x", "pdf", or "web".
func DetectSourceType(rawURL string) string {
	u, err := normalizeInputURL(rawURL)
	if err != nil {
		return SourceWeb
	}
	if IsXURL(u) {
		return SourceX
	}
	if IsPDFURL(u) {
		return SourcePDF
	}
	return SourceWeb
}

// FetchAndParse fetches a URL (Web HTML, X Post/Article, or PDF) and transforms it into a ScrapedArticle.
func (s *Scraper) FetchAndParse(ctx context.Context, rawURL string) (*ScrapedArticle, error) {
	parsedURL, err := normalizeInputURL(rawURL)
	if err != nil {
		return nil, err
	}

	// 1. Route X / Twitter URLs through the dedicated X scraper
	if IsXURL(parsedURL) {
		return s.fetchAndParseX(ctx, parsedURL)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "Kaiboard/1.0 (+https://github.com/historietoon-corp/kaiboard)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/pdf;q=0.9,*/*;q=0.8")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch url: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected HTTP status %d from %s", resp.StatusCode, parsedURL.Host)
	}

	// Cap body read (12 MB for PDFs, 3 MB for HTML)
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	isPDF := strings.Contains(ct, "application/pdf") || IsPDFURL(parsedURL)
	limit := int64(3 << 20)
	if isPDF {
		limit = 12 << 20
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	// Use final URL after redirects if available
	finalURL := parsedURL.String()
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}

	// Detect PDF by magic header "%PDF-" as well
	if isPDF || (len(bodyBytes) >= 5 && string(bodyBytes[:5]) == "%PDF-") {
		return ParsePDF(finalURL, bodyBytes)
	}

	return ParseHTML(finalURL, string(bodyBytes))
}

func normalizeInputURL(rawURL string) (*url.URL, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil, errors.New("url is required")
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid url: %q", rawURL)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("unsupported url scheme %q", u.Scheme)
	}
	return u, nil
}

// rawLink captures an inline link relative to its paragraph's typable text.
type rawLink struct {
	label string
	url   string
	host  string
	start int
	end   int
}

// rawImage captures an image embedded in a post/article.
type rawImage struct {
	url     string
	alt     string
	caption string
}

// rawBlock represents a parsed block (heading, divider, image, or formatted text block).
type rawBlock struct {
	kind       string // "heading", "divider", "image", "paragraph"
	blockType  string // "paragraph", "list-item", "ordered-item", "blockquote", "subheading"
	depth      int    // list nesting depth (1..n)
	order      int    // 1-based item index for ordered-item
	text       string
	boldLeadIn string
	links      []rawLink
	extraLinks []rawLink // links harvested from sidenotes
	images     []rawImage
}

// ParseHTML parses HTML content into structured, typable Checkpoints, RabbitHoles, and ImageArtifacts.
func ParseHTML(rawURL string, htmlContent string) (*ScrapedArticle, error) {
	baseURL, err := normalizeInputURL(rawURL)
	if err != nil {
		return nil, err
	}

	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	title := extractTitle(doc)
	description := extractMetaDescription(doc)
	contentRoot := findContentRoot(doc)

	blocks := extractBlocks(contentRoot, baseURL)
	sections := groupIntoSections(title, blocks)
	checkpoints := buildCheckpoints(sections, 560)

	if len(checkpoints) == 0 {
		return nil, errors.New("no typable article content found on page")
	}

	totalWords := 0
	totalLinks := 0
	totalImages := 0
	for _, cp := range checkpoints {
		totalWords += cp.WordCount
		totalLinks += len(cp.RabbitHoles)
		totalImages += len(cp.Images)
	}

	sourceType := DetectSourceType(baseURL.String())
	if sourceType == "" {
		sourceType = SourceWeb
	}

	return &ScrapedArticle{
		URL:         baseURL.String(),
		Host:        baseURL.Host,
		SourceType:  sourceType,
		Title:       title,
		Description: description,
		Checkpoints: checkpoints,
		TotalWords:  totalWords,
		TotalLinks:  totalLinks,
		TotalImages: totalImages,
	}, nil
}

func extractTitle(doc *html.Node) string {
	// 1. Prefer h1 inside <article> or <main>
	if article := findFirstTag(doc, "article"); article != nil {
		if h1 := findFirstTag(article, "h1"); h1 != nil {
			if t := NormalizeTypable(nodePlainText(h1)); t != "" {
				return t
			}
		}
	}
	// 2. Try og:title meta tag
	var ogTitle string
	walkNodes(doc, func(n *html.Node) bool {
		if ogTitle != "" {
			return false
		}
		if n.Type == html.ElementNode && n.Data == "meta" {
			prop := getAttr(n, "property")
			if prop == "og:title" {
				ogTitle = NormalizeTypable(getAttr(n, "content"))
				return false
			}
		}
		return true
	})
	if ogTitle != "" {
		return ogTitle
	}
	// 3. Fallback to first h1 anywhere
	if h1 := findFirstTag(doc, "h1"); h1 != nil {
		if t := NormalizeTypable(nodePlainText(h1)); t != "" {
			return t
		}
	}
	// 4. Fallback to <title>
	if titleNode := findFirstTag(doc, "title"); titleNode != nil {
		t := NormalizeTypable(nodePlainText(titleNode))
		// Trim common site suffix after " - " or " | "
		for _, sep := range []string{" - ", " | "} {
			if idx := strings.Index(t, sep); idx > 3 {
				t = strings.TrimSpace(t[:idx])
				break
			}
		}
		if t != "" {
			return t
		}
	}
	return "Untitled Article"
}

func extractMetaDescription(doc *html.Node) string {
	var desc string
	walkNodes(doc, func(n *html.Node) bool {
		if desc != "" {
			return false
		}
		if n.Type == html.ElementNode && n.Data == "meta" {
			name := strings.ToLower(getAttr(n, "name"))
			prop := strings.ToLower(getAttr(n, "property"))
			if name == "description" || prop == "og:description" {
				if val := NormalizeTypable(getAttr(n, "content")); val != "" {
					desc = val
					return false
				}
			}
		}
		return true
	})
	return desc
}

func findContentRoot(doc *html.Node) *html.Node {
	// 1. Prefer dedicated article body wrappers with substantive content (e.g. Cloudflare blog's .article-content)
	var bestContentDiv *html.Node
	bestContentScore := 0
	walkNodes(doc, func(n *html.Node) bool {
		if n.Type == html.ElementNode && (n.Data == "div" || n.Data == "section") {
			cls := strings.ToLower(getAttr(n, "class"))
			itemprop := strings.ToLower(getAttr(n, "itemprop"))
			if itemprop == "articlebody" ||
				strings.Contains(cls, "article-content") ||
				strings.Contains(cls, "post-content") ||
				strings.Contains(cls, "entry-content") ||
				cls == "content" {
				score := measureParagraphTextLen(n)
				if score > bestContentScore {
					bestContentScore = score
					bestContentDiv = n
				}
			}
		}
		return true
	})
	if bestContentDiv != nil && bestContentScore >= 120 {
		return bestContentDiv
	}

	// 2. Otherwise pick the <article> with the most paragraph text (avoids empty skeleton <article> cards)
	var bestArticle *html.Node
	bestArticleScore := 0
	walkNodes(doc, func(n *html.Node) bool {
		if n.Type == html.ElementNode && n.Data == "article" {
			score := measureParagraphTextLen(n)
			if score > bestArticleScore {
				bestArticleScore = score
				bestArticle = n
			}
			return false
		}
		return true
	})
	if bestArticle != nil && bestArticleScore > 0 {
		return bestArticle
	}

	// 3. Fallback to <main>, role="main", or <body>
	if n := findFirstTag(doc, "main"); n != nil {
		return n
	}
	var roleMain *html.Node
	walkNodes(doc, func(n *html.Node) bool {
		if roleMain != nil {
			return false
		}
		if n.Type == html.ElementNode && strings.EqualFold(getAttr(n, "role"), "main") {
			roleMain = n
			return false
		}
		return true
	})
	if roleMain != nil {
		return roleMain
	}
	if body := findFirstTag(doc, "body"); body != nil {
		return body
	}
	return doc
}

func measureParagraphTextLen(root *html.Node) int {
	total := 0
	walkNodes(root, func(n *html.Node) bool {
		if isIgnoredContainer(n) {
			return false
		}
		if n.Type == html.ElementNode && (n.Data == "p" || n.Data == "li" || n.Data == "blockquote") {
			total += len(strings.TrimSpace(nodePlainText(n)))
			return false
		}
		return true
	})
	return total
}

func isIgnoredContainer(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	switch n.Data {
	case "script", "style", "noscript", "nav", "footer", "aside", "form", "svg", "iframe", "button", "figcaption":
		return true
	case "header":
		// Ignore page header; article header only contains h1/time which we already extracted
		return true
	}
	cls := strings.ToLower(getAttr(n, "class"))
	for _, skip := range []string{"navi", "sidebar", "comments", "comment-list", "share-buttons", "footer"} {
		if strings.Contains(cls, skip) {
			return true
		}
	}
	return false
}

func isSidenoteNode(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	cls := strings.ToLower(getAttr(n, "class"))
	return strings.Contains(cls, "sidenote") || strings.Contains(cls, "footnote")
}

func extractBlocks(root *html.Node, baseURL *url.URL) []rawBlock {
	var blocks []rawBlock

	type walkCtx struct {
		listDepth int
		ordered   bool
		inQuote   bool
	}

	var walk func(n *html.Node, ctx walkCtx)
	walk = func(n *html.Node, ctx walkCtx) {
		if n == nil || isIgnoredContainer(n) {
			return
		}
		if n.Type == html.ElementNode {
			switch n.Data {
			case "h2", "h3", "h4", "h5":
				txt := NormalizeTypable(nodePlainText(n))
				if txt != "" {
					blocks = append(blocks, rawBlock{kind: "heading", blockType: "subheading", text: txt})
				}
				return
			case "hr":
				blocks = append(blocks, rawBlock{kind: "divider"})
				return
			case "figure":
				imgs := extractImagesFromNode(n, baseURL)
				if len(imgs) > 0 {
					var capText string
					if fc := findFirstTag(n, "figcaption"); fc != nil {
						capText = NormalizeTypable(nodePlainText(fc))
					}
					if capText != "" {
						for i := range imgs {
							if imgs[i].caption == "" {
								imgs[i].caption = capText
							}
						}
					}
					blocks = append(blocks, rawBlock{kind: "image", images: imgs})
				}
				return
			case "img":
				if img, ok := parseImgNode(n, baseURL); ok {
					blocks = append(blocks, rawBlock{kind: "image", images: []rawImage{img}})
				}
				return
			case "ul", "ol":
				nextCtx := ctx
				nextCtx.listDepth++
				nextCtx.ordered = (n.Data == "ol")
				itemOrder := 0
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.ElementNode && c.Data == "li" {
						itemOrder++
						extractListItem(c, baseURL, nextCtx, itemOrder, &blocks, walk)
					} else {
						walk(c, nextCtx)
					}
				}
				return
			case "blockquote":
				// If blockquote contains child block elements (p, ul, ol, li), walk them with inQuote=true.
				hasBlockChildren := false
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.ElementNode && (c.Data == "p" || c.Data == "ul" || c.Data == "ol" || c.Data == "blockquote") {
						hasBlockChildren = true
						break
					}
				}
				if hasBlockChildren {
					qCtx := ctx
					qCtx.inQuote = true
					for c := n.FirstChild; c != nil; c = c.NextSibling {
						walk(c, qCtx)
					}
					return
				}
				imgs := extractImagesFromNode(n, baseURL)
				txt, links, extraLinks, boldLead := extractParagraphContent(n, baseURL)
				if txt != "" {
					blocks = append(blocks, rawBlock{
						kind:       "paragraph",
						blockType:  "blockquote",
						text:       txt,
						boldLeadIn: boldLead,
						links:      links,
						extraLinks: extraLinks,
						images:     imgs,
					})
				} else if len(imgs) > 0 {
					blocks = append(blocks, rawBlock{kind: "image", images: imgs})
				}
				return
			case "li":
				// Fallback for stray <li> outside ul/ol
				liCtx := ctx
				if liCtx.listDepth == 0 {
					liCtx.listDepth = 1
				}
				extractListItem(n, baseURL, liCtx, 1, &blocks, walk)
				return
			case "p":
				// Check for ornamental divider paragraphs (e.g. <p>❦</p>, <p>***</p>, <p>---</p>)
				rawText := strings.TrimSpace(nodePlainText(n))
				if isOrnamentalDivider(rawText) {
					blocks = append(blocks, rawBlock{kind: "divider"})
					return
				}

				imgs := extractImagesFromNode(n, baseURL)
				txt, links, extraLinks, boldLead := extractParagraphContent(n, baseURL)
				if txt == "" {
					if len(imgs) > 0 {
						blocks = append(blocks, rawBlock{kind: "image", images: imgs})
					}
					return
				}
				// If a short standalone bold paragraph (like a pseudo-subheading)
				if !ctx.inQuote && boldLead != "" && boldLead == txt && len(txt) <= 80 && !strings.HasSuffix(txt, ".") {
					blocks = append(blocks, rawBlock{kind: "heading", blockType: "subheading", text: strings.TrimRight(txt, ":")})
					if len(imgs) > 0 {
						blocks = append(blocks, rawBlock{kind: "image", images: imgs})
					}
					return
				}
				bType := "paragraph"
				if ctx.inQuote {
					bType = "blockquote"
				}
				blocks = append(blocks, rawBlock{
					kind:       "paragraph",
					blockType:  bType,
					text:       txt,
					boldLeadIn: boldLead,
					links:      links,
					extraLinks: extraLinks,
					images:     imgs,
				})
				return
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, ctx)
		}
	}

	walk(root, walkCtx{})
	return blocks
}

// extractListItem extracts an <li>'s own inline text (excluding nested ul/ol sublists)
// and then walks any nested ul/ol sublists at depth+1 so indented list hierarchy is preserved.
func extractListItem[C interface{ ~struct{ listDepth int; ordered bool; inQuote bool } }](
	li *html.Node,
	baseURL *url.URL,
	ctx C,
	order int,
	blocks *[]rawBlock,
	walk func(*html.Node, C),
) {
	depth := struct {
		listDepth int
		ordered   bool
		inQuote   bool
	}(ctx).listDepth
	ordered := struct {
		listDepth int
		ordered   bool
		inQuote   bool
	}(ctx).ordered
	if depth < 1 {
		depth = 1
	}

	bType := "list-item"
	itemOrder := 0
	if ordered {
		bType = "ordered-item"
		itemOrder = order
	}

	txt, links, extraLinks, boldLead := extractParagraphContent(li, baseURL)
	var directImgs []rawImage
	for c := li.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (c.Data == "ul" || c.Data == "ol") {
			continue
		}
		directImgs = append(directImgs, extractImagesFromNode(c, baseURL)...)
	}

	if txt != "" {
		*blocks = append(*blocks, rawBlock{
			kind:       "paragraph",
			blockType:  bType,
			depth:      depth,
			order:      itemOrder,
			text:       txt,
			boldLeadIn: boldLead,
			links:      links,
			extraLinks: extraLinks,
			images:     directImgs,
		})
	} else if len(directImgs) > 0 {
		*blocks = append(*blocks, rawBlock{kind: "image", images: directImgs})
	}

	// Walk any nested sublists inside this <li>
	for c := li.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (c.Data == "ul" || c.Data == "ol") {
			walk(c, ctx)
		}
	}
}

func extractImagesFromNode(root *html.Node, baseURL *url.URL) []rawImage {
	var imgs []rawImage
	seen := make(map[string]bool)
	walkNodes(root, func(n *html.Node) bool {
		if n.Type == html.ElementNode && n.Data == "img" {
			if img, ok := parseImgNode(n, baseURL); ok && !seen[img.url] {
				seen[img.url] = true
				imgs = append(imgs, img)
			}
		}
		return true
	})
	return imgs
}

func parseImgNode(n *html.Node, baseURL *url.URL) (rawImage, bool) {
	src := strings.TrimSpace(getAttr(n, "src"))
	if src == "" {
		src = strings.TrimSpace(getAttr(n, "data-src"))
	}
	if src == "" || strings.HasPrefix(strings.ToLower(src), "data:") {
		return rawImage{}, false
	}
	parsed, err := url.Parse(src)
	if err != nil {
		return rawImage{}, false
	}
	resolved := baseURL.ResolveReference(parsed)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return rawImage{}, false
	}
	alt := NormalizeTypable(getAttr(n, "alt"))
	caption := NormalizeTypable(getAttr(n, "title"))
	if alt == "" {
		// Derive readable label from filename
		parts := strings.Split(strings.TrimRight(resolved.Path, "/"), "/")
		if len(parts) > 0 && parts[len(parts)-1] != "" {
			alt = NormalizeTypable(parts[len(parts)-1])
		} else {
			alt = "Article Image"
		}
	}
	return rawImage{
		url:     resolved.String(),
		alt:     alt,
		caption: caption,
	}, true
}

var ornamentRegex = regexp.MustCompile(`^[\s*\-—–~•·§❦❧❖◆◇✦✧#=]+$`)

func isOrnamentalDivider(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	if len([]rune(trimmed)) > 12 {
		return false
	}
	return ornamentRegex.MatchString(trimmed)
}

// extractParagraphContent builds normalized typable text while recording exact
// character offsets of inline links and harvesting sidenote links separately.
func extractParagraphContent(p *html.Node, baseURL *url.URL) (string, []rawLink, []rawLink, string) {
	var buf strings.Builder
	var links []rawLink
	var extraLinks []rawLink
	var boldLeadIn string
	checkedFirstElement := false

	appendText := func(raw string) {
		norm := normalizeFragment(raw)
		if norm == "" {
			return
		}
		// Prevent double spaces across inline tag boundaries
		if buf.Len() > 0 {
			existing := buf.String()
			last := existing[len(existing)-1]
			first := norm[0]
			if last == ' ' && first == ' ' {
				norm = norm[1:]
			}
		}
		buf.WriteString(norm)
	}

	var walkInline func(n *html.Node, inSidenote bool)
	walkInline = func(n *html.Node, inSidenote bool) {
		if n == nil {
			return
		}
		if n.Type == html.ElementNode {
			if n.Data == "script" || n.Data == "style" || n.Data == "img" || n.Data == "svg" || n.Data == "ul" || n.Data == "ol" {
				return
			}
			if isSidenoteNode(n) {
				// Harvest links inside sidenotes as rabbit holes without polluting sentence flow
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walkInline(c, true)
				}
				return
			}
			if !inSidenote && !checkedFirstElement && (n.Data == "strong" || n.Data == "b") && buf.Len() == 0 {
				checkedFirstElement = true
				candidate := NormalizeTypable(nodePlainText(n))
				if len(candidate) >= 4 && len(candidate) <= 80 {
					boldLeadIn = strings.TrimRight(candidate, ":")
				}
			}
			if n.Data == "a" {
				href := strings.TrimSpace(getAttr(n, "href"))
				resolved, host, ok := resolveRabbitHoleURL(baseURL, href)
				start := buf.Len()
				var linkTextBuf strings.Builder
				var collectLinkText func(*html.Node)
				collectLinkText = func(cn *html.Node) {
					if cn == nil {
						return
					}
					if cn.Type == html.TextNode {
						linkTextBuf.WriteString(cn.Data)
					}
					for ch := cn.FirstChild; ch != nil; ch = ch.NextSibling {
						collectLinkText(ch)
					}
				}
				collectLinkText(n)
				linkLabel := NormalizeTypable(linkTextBuf.String())

				if inSidenote {
					if ok && linkLabel != "" {
						extraLinks = append(extraLinks, rawLink{
							label: linkLabel,
							url:   resolved,
							host:  host,
							start: -1,
							end:   -1,
						})
					}
					return
				}

				if linkLabel != "" {
					// Keep leading/trailing spacing cleanly
					rawFrag := linkTextBuf.String()
					if strings.HasPrefix(rawFrag, " ") || strings.HasPrefix(rawFrag, "\n") || strings.HasPrefix(rawFrag, "\t") {
						appendText(" ")
						start = buf.Len()
					}
					buf.WriteString(linkLabel)
					end := buf.Len()
					if strings.HasSuffix(rawFrag, " ") || strings.HasSuffix(rawFrag, "\n") || strings.HasSuffix(rawFrag, "\t") {
						appendText(" ")
					}
					if ok {
						links = append(links, rawLink{
							label: linkLabel,
							url:   resolved,
							host:  host,
							start: start,
							end:   end,
						})
					}
				}
				return
			}
		}

		if n.Type == html.TextNode {
			if inSidenote {
				return
			}
			if !checkedFirstElement && strings.TrimSpace(n.Data) != "" {
				checkedFirstElement = true
			}
			appendText(n.Data)
			return
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walkInline(c, inSidenote)
		}
	}

	for c := p.FirstChild; c != nil; c = c.NextSibling {
		walkInline(c, false)
	}

	// Trim leading/trailing spaces and adjust offsets
	rawBuilt := buf.String()
	trimmedLeft := strings.TrimLeft(rawBuilt, " ")
	leftShift := len(rawBuilt) - len(trimmedLeft)
	finalText := strings.TrimRight(trimmedLeft, " ")

	if leftShift > 0 {
		for i := range links {
			links[i].start -= leftShift
			links[i].end -= leftShift
			if links[i].start < 0 {
				links[i].start = 0
			}
			if links[i].end > len(finalText) {
				links[i].end = len(finalText)
			}
		}
	}

	return finalText, links, extraLinks, boldLeadIn
}

func resolveRabbitHoleURL(baseURL *url.URL, href string) (string, string, bool) {
	if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(strings.ToLower(href), "javascript:") || strings.HasPrefix(strings.ToLower(href), "mailto:") {
		return "", "", false
	}
	parsed, err := url.Parse(href)
	if err != nil {
		return "", "", false
	}
	resolved := baseURL.ResolveReference(parsed)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return "", "", false
	}
	resolved.Fragment = ""
	// Skip links pointing right back to the current article itself
	baseNoFrag := *baseURL
	baseNoFrag.Fragment = ""
	if strings.TrimRight(resolved.String(), "/") == strings.TrimRight(baseNoFrag.String(), "/") {
		return "", "", false
	}
	return resolved.String(), resolved.Host, true
}

type rawSection struct {
	title  string
	blocks []rawBlock
}

func groupIntoSections(articleTitle string, blocks []rawBlock) []rawSection {
	var sections []rawSection
	current := rawSection{title: articleTitle}

	flush := func() {
		if len(current.blocks) > 0 {
			if current.title == "" {
				current.title = deriveSectionSubtitle(current.blocks, len(sections)+1)
			}
			sections = append(sections, current)
		}
	}

	for _, b := range blocks {
		switch b.kind {
		case "heading":
			flush()
			current = rawSection{title: b.text}
		case "divider":
			flush()
			current = rawSection{title: ""}
		case "image":
			current.blocks = append(current.blocks, b)
		case "paragraph":
			// If a bold lead-in starts a paragraph inside an untitled post-divider section, adopt it!
			if current.title == "" && b.boldLeadIn != "" {
				current.title = b.boldLeadIn
			}
			current.blocks = append(current.blocks, b)
		}
	}
	flush()
	return sections
}

func deriveSectionSubtitle(blocks []rawBlock, sectionNum int) string {
	for _, b := range blocks {
		if b.boldLeadIn != "" {
			return b.boldLeadIn
		}
	}
	for _, b := range blocks {
		if b.kind != "paragraph" || b.text == "" {
			continue
		}
		words := strings.Fields(b.text)
		if len(words) > 6 {
			words = words[:6]
			return strings.TrimRight(strings.Join(words, " "), ",;:") + "..."
		}
		if len(words) > 0 {
			return strings.TrimRight(strings.Join(words, " "), ".,;:")
		}
	}
	return fmt.Sprintf("Section %d", sectionNum)
}

func buildCheckpoints(sections []rawSection, maxChars int) []Checkpoint {
	var checkpoints []Checkpoint

	for _, sec := range sections {
		var subChunks []struct {
			text   string
			blocks []ContentBlock
			links  []RabbitHole
			images []ImageArtifact
		}

		var curText strings.Builder
		var curBlocks []ContentBlock
		var curLinks []RabbitHole
		var curImages []ImageArtifact
		seenURLs := make(map[string]bool)
		seenImages := make(map[string]bool)

		addImages := func(imgs []rawImage) {
			for _, im := range imgs {
				if im.url == "" || seenImages[im.url] {
					continue
				}
				seenImages[im.url] = true
				curImages = append(curImages, ImageArtifact{
					ID:      "img-" + shortHash(im.url),
					URL:     im.url,
					Alt:     im.alt,
					Caption: im.caption,
				})
			}
		}

		addParagraph := func(b rawBlock) {
			offset := curText.Len()
			if offset > 0 {
				curText.WriteString(" ")
				offset++
			}
			curText.WriteString(b.text)

			bType := b.blockType
			if bType == "" {
				bType = "paragraph"
			}
			curBlocks = append(curBlocks, ContentBlock{
				Type:  bType,
				Depth: b.depth,
				Order: b.order,
				Text:  b.text,
				Start: offset,
				End:   offset + len(b.text),
			})

			for _, l := range b.links {
				if seenURLs[l.url] {
					continue
				}
				seenURLs[l.url] = true
				curLinks = append(curLinks, RabbitHole{
					ID:          shortHash(l.url),
					Label:       l.label,
					URL:         l.url,
					Host:        l.host,
					AnchorStart: offset + l.start,
					AnchorEnd:   offset + l.end,
				})
			}
			for _, l := range b.extraLinks {
				if seenURLs[l.url] {
					continue
				}
				seenURLs[l.url] = true
				curLinks = append(curLinks, RabbitHole{
					ID:          shortHash(l.url),
					Label:       l.label,
					URL:         l.url,
					Host:        l.host,
					AnchorStart: offset,
					AnchorEnd:   offset + len(b.text),
				})
			}
			addImages(b.images)
		}

		flushChunk := func() {
			if curText.Len() == 0 {
				return
			}
			subChunks = append(subChunks, struct {
				text   string
				blocks []ContentBlock
				links  []RabbitHole
				images []ImageArtifact
			}{
				text:   curText.String(),
				blocks: curBlocks,
				links:  curLinks,
				images: curImages,
			})
			curText.Reset()
			curBlocks = nil
			curLinks = nil
			curImages = nil
			seenURLs = make(map[string]bool)
			seenImages = make(map[string]bool)
		}

		for _, b := range sec.blocks {
			if b.kind == "image" {
				addImages(b.images)
				continue
			}
			// If adding this paragraph pushes us meaningfully past maxChars and we already have content, flush first
			if curText.Len() > 0 && curText.Len()+1+len(b.text) > maxChars {
				flushChunk()
			}
			addParagraph(b)
			if curText.Len() >= maxChars {
				flushChunk()
			}
		}
		flushChunk()

		// Attach any trailing image-only blocks to the last chunk in this section
		if len(curImages) > 0 && len(subChunks) > 0 {
			last := &subChunks[len(subChunks)-1]
			last.images = append(last.images, curImages...)
		}

		for i, chunk := range subChunks {
			cpTitle := sec.title
			if len(subChunks) > 1 {
				cpTitle = fmt.Sprintf("%s (%d/%d)", sec.title, i+1, len(subChunks))
			}
			idx := len(checkpoints)
			wc := len(strings.Fields(chunk.text))
			xp := wc * 2
			if xp < 25 {
				xp = 25
			}
			rholes := chunk.links
			if rholes == nil {
				rholes = make([]RabbitHole, 0)
			}
			imgs := chunk.images
			if imgs == nil {
				imgs = make([]ImageArtifact, 0)
			}
			blks := chunk.blocks
			if blks == nil {
				blks = make([]ContentBlock, 0)
			}
			checkpoints = append(checkpoints, Checkpoint{
				ID:          fmt.Sprintf("cp-%d", idx+1),
				Index:       idx,
				Title:       cpTitle,
				Section:     sec.title,
				Text:        chunk.text,
				Blocks:      blks,
				WordCount:   wc,
				XPReward:    xp,
				RabbitHoles: rholes,
				Images:      imgs,
			})
		}
	}

	return checkpoints
}

// NormalizeTypable converts arbitrary Unicode prose into clean, 100% typable ASCII.
func NormalizeTypable(input string) string {
	return strings.TrimSpace(normalizeFragment(input))
}

func normalizeFragment(input string) string {
	var sb strings.Builder
	sb.Grow(len(input))
	prevSpace := false

	for _, r := range input {
		var mapped string
		switch r {
		case '’', '‘', '‚', '‛', '´':
			mapped = "'"
		case '“', '”', '„', '‟', '«', '»':
			mapped = `"`
		case '—':
			mapped = " - "
		case '–', '−':
			mapped = "-"
		case '…':
			mapped = "..."
		case '\u00a0', '\u2009', '\u200a', '\u202f', '\t', '\n', '\r':
			mapped = " "
		default:
			if r >= 0x20 && r <= 0x7e {
				mapped = string(r)
			} else if unicode.IsSpace(r) {
				mapped = " "
			} else {
				// Skip non-typable glyphs (e.g. fleurons, emoji, zero-width)
				continue
			}
		}

		for _, mr := range mapped {
			if mr == ' ' {
				if !prevSpace {
					sb.WriteRune(' ')
					prevSpace = true
				}
			} else {
				sb.WriteRune(mr)
				prevSpace = false
			}
		}
	}

	return sb.String()
}

func shortHash(s string) string {
	sum := sha1.Sum([]byte(s))
	return hex.EncodeToString(sum[:5])
}

func findFirstTag(root *html.Node, tag string) *html.Node {
	var found *html.Node
	walkNodes(root, func(n *html.Node) bool {
		if found != nil {
			return false
		}
		if n.Type == html.ElementNode && n.Data == tag {
			found = n
			return false
		}
		return true
	})
	return found
}

func walkNodes(n *html.Node, visit func(*html.Node) bool) {
	if n == nil {
		return
	}
	if !visit(n) {
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walkNodes(c, visit)
	}
}

func nodePlainText(n *html.Node) string {
	var sb strings.Builder
	walkNodes(n, func(curr *html.Node) bool {
		if curr.Type == html.ElementNode && (curr.Data == "script" || curr.Data == "style") {
			return false
		}
		if curr.Type == html.TextNode {
			sb.WriteString(curr.Data)
		}
		return true
	})
	return sb.String()
}

func getAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}
