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

// Checkpoint represents a subtitle/section-based playable typing stage.
type Checkpoint struct {
	ID          string       `json:"id"`
	Index       int          `json:"index"`
	Title       string       `json:"title"`
	Section     string       `json:"section"`
	Text        string       `json:"text"`
	WordCount   int          `json:"wordCount"`
	XPReward    int          `json:"xpReward"`
	Completed   bool         `json:"completed"`
	BestWPM     float64      `json:"bestWpm"`
	BestAcc     float64      `json:"bestAccuracy"`
	Stars       int          `json:"stars"` // 0..3 gamelogy star rating
	RabbitHoles []RabbitHole `json:"rabbitHoles"`
}

// ScrapedArticle is the structured, typable result of scraping a web page.
type ScrapedArticle struct {
	URL         string       `json:"url"`
	Host        string       `json:"host"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Checkpoints []Checkpoint `json:"checkpoints"`
	TotalWords  int          `json:"totalWords"`
	TotalLinks  int          `json:"totalLinks"`
}

// Scraper fetches and parses web pages into typable checkpoints and rabbit holes.
type Scraper struct {
	client *http.Client
}

// New creates a Scraper with sensible HTTP defaults.
func New() *Scraper {
	return &Scraper{
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// FetchAndParse fetches a URL over HTTP and transforms its HTML into a ScrapedArticle.
func (s *Scraper) FetchAndParse(ctx context.Context, rawURL string) (*ScrapedArticle, error) {
	parsedURL, err := normalizeInputURL(rawURL)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "Kaiboard/1.0 (+https://github.com/historietoon-corp/kaiboard)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch url: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected HTTP status %d from %s", resp.StatusCode, parsedURL.Host)
	}

	// Cap body read to 3 MB to avoid runaway pages
	limited := io.LimitReader(resp.Body, 3<<20)
	bodyBytes, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	// Use final URL after redirects if available
	finalURL := parsedURL.String()
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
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

// rawBlock represents a parsed block (heading, divider, or paragraph).
type rawBlock struct {
	kind       string // "heading", "divider", "paragraph"
	text       string
	boldLeadIn string
	links      []rawLink
	extraLinks []rawLink // links harvested from sidenotes
}

// ParseHTML parses HTML content into structured, typable Checkpoints and RabbitHoles.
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
	for _, cp := range checkpoints {
		totalWords += cp.WordCount
		totalLinks += len(cp.RabbitHoles)
	}

	return &ScrapedArticle{
		URL:         baseURL.String(),
		Host:        baseURL.Host,
		Title:       title,
		Description: description,
		Checkpoints: checkpoints,
		TotalWords:  totalWords,
		TotalLinks:  totalLinks,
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
	if n := findFirstTag(doc, "article"); n != nil {
		return n
	}
	if n := findFirstTag(doc, "main"); n != nil {
		return n
	}
	// Look for role="main" or common content classes
	var best *html.Node
	walkNodes(doc, func(n *html.Node) bool {
		if n.Type == html.ElementNode && (n.Data == "div" || n.Data == "section") {
			role := strings.ToLower(getAttr(n, "role"))
			cls := strings.ToLower(getAttr(n, "class"))
			if role == "main" || strings.Contains(cls, "post-content") || strings.Contains(cls, "entry-content") || cls == "content" {
				best = n
				return false
			}
		}
		return true
	})
	if best != nil {
		return best
	}
	if body := findFirstTag(doc, "body"); body != nil {
		return body
	}
	return doc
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

	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n == nil || isIgnoredContainer(n) {
			return
		}
		if n.Type == html.ElementNode {
			switch n.Data {
			case "h2", "h3", "h4", "h5":
				txt := NormalizeTypable(nodePlainText(n))
				if txt != "" {
					blocks = append(blocks, rawBlock{kind: "heading", text: txt})
				}
				return
			case "hr":
				blocks = append(blocks, rawBlock{kind: "divider"})
				return
			case "p", "blockquote", "li":
				// Check for ornamental divider paragraphs (e.g. <p>❦</p>, <p>***</p>, <p>---</p>)
				rawText := strings.TrimSpace(nodePlainText(n))
				if isOrnamentalDivider(rawText) {
					blocks = append(blocks, rawBlock{kind: "divider"})
					return
				}

				txt, links, extraLinks, boldLead := extractParagraphContent(n, baseURL)
				if txt == "" {
					return
				}
				// If a short standalone bold paragraph (like a pseudo-subheading)
				if boldLead != "" && boldLead == txt && len(txt) <= 80 && !strings.HasSuffix(txt, ".") {
					blocks = append(blocks, rawBlock{kind: "heading", text: strings.TrimRight(txt, ":")})
					return
				}
				blocks = append(blocks, rawBlock{
					kind:       "paragraph",
					text:       txt,
					boldLeadIn: boldLead,
					links:      links,
					extraLinks: extraLinks,
				})
				return
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}

	walk(root)
	return blocks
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
			if n.Data == "script" || n.Data == "style" || n.Data == "img" || n.Data == "svg" {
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
	if len(blocks) > 0 {
		words := strings.Fields(blocks[0].text)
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
			text  string
			links []RabbitHole
		}

		var curText strings.Builder
		var curLinks []RabbitHole
		seenURLs := make(map[string]bool)

		addParagraph := func(b rawBlock) {
			offset := curText.Len()
			if offset > 0 {
				curText.WriteString(" ")
				offset++
			}
			curText.WriteString(b.text)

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
		}

		flushChunk := func() {
			if curText.Len() == 0 {
				return
			}
			subChunks = append(subChunks, struct {
				text  string
				links []RabbitHole
			}{
				text:  curText.String(),
				links: curLinks,
			})
			curText.Reset()
			curLinks = nil
			seenURLs = make(map[string]bool)
		}

		for _, b := range sec.blocks {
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
			checkpoints = append(checkpoints, Checkpoint{
				ID:          fmt.Sprintf("cp-%d", idx+1),
				Index:       idx,
				Title:       cpTitle,
				Section:     sec.title,
				Text:        chunk.text,
				WordCount:   wc,
				XPReward:    xp,
				RabbitHoles: rholes,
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
