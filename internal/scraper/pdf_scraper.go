package scraper

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode"

	"github.com/dslipak/pdf"
)

var (
	pdfHyphenWrapRegex   = regexp.MustCompile(`([A-Za-z])-\s*\n\s*([a-z])`)
	pdfSectionHeadRegex  = regexp.MustCompile(`^(?:[IVXLC]+\.|[0-9]+(?:\.[0-9]+)*\.?)\s+[A-Z][A-Za-z0-9 ,:\-]{2,65}$`)
	pdfPageNumberRegex   = regexp.MustCompile(`^(?:page\s*)?\d{1,4}$`)
)

// IsPDFURL reports whether the URL path ends with .pdf.
func IsPDFURL(u *url.URL) bool {
	if u == nil {
		return false
	}
	return strings.HasSuffix(strings.ToLower(u.Path), ".pdf")
}

// ParsePDF extracts readable text, subtitle/page checkpoints, and reference URLs from raw PDF bytes.
func ParsePDF(rawURL string, pdfBytes []byte) (article *ScrapedArticle, retErr error) {
	defer func() {
		if r := recover(); r != nil {
			retErr = fmt.Errorf("pdf parser recovered from panic: %v", r)
		}
	}()

	baseURL, err := normalizeInputURL(rawURL)
	if err != nil {
		return nil, err
	}

	reader, err := pdf.NewReader(bytes.NewReader(pdfBytes), int64(len(pdfBytes)))
	if err != nil {
		return nil, fmt.Errorf("open pdf: %w", err)
	}

	numPages := reader.NumPage()
	if numPages == 0 {
		return nil, errors.New("pdf has no pages")
	}

	// Cap very large PDFs at 40 pages to keep checkpoints snappy
	maxPages := numPages
	if maxPages > 40 {
		maxPages = 40
	}

	var blocks []rawBlock
	title := ""
	description := ""

	for pageNum := 1; pageNum <= maxPages; pageNum++ {
		page := reader.Page(pageNum)
		if page.V.IsNull() {
			continue
		}
		pageText := extractPDFPageText(page)
		if pageText == "" {
			continue
		}

		// Fix soft hyphen wraps across line breaks
		pageText = pdfHyphenWrapRegex.ReplaceAllString(pageText, "$1$2")
		lines := strings.Split(pageText, "\n")

		// Emit page heading when no explicit subtitle heading is detected on this page
		pageAddedHeading := false
		var paraBuf strings.Builder

		flushPara := func() {
			txt := NormalizeTypable(paraBuf.String())
			paraBuf.Reset()
			if len(txt) < 12 {
				return
			}
			if !pageAddedHeading {
				blocks = append(blocks, rawBlock{
					kind: "heading",
					text: fmt.Sprintf("Page %d", pageNum),
				})
				pageAddedHeading = true
			}
			if description == "" {
				description = txt
				if len(description) > 180 {
					description = description[:177] + "..."
				}
			}
			links := extractInlineURLRabbitHoles(txt, baseURL)
			blocks = append(blocks, rawBlock{
				kind:  "paragraph",
				text:  txt,
				links: links,
			})
		}

		for _, rawLine := range lines {
			line := NormalizeTypable(rawLine)
			if line == "" {
				flushPara()
				continue
			}
			if pdfPageNumberRegex.MatchString(strings.ToLower(line)) {
				continue
			}

			// Capture document title from first substantive line on page 1
			if pageNum == 1 && title == "" && len(line) >= 5 && len(line) <= 95 {
				title = line
				continue
			}

			if isPDFHeadingLine(line) {
				flushPara()
				blocks = append(blocks, rawBlock{kind: "heading", text: line})
				pageAddedHeading = true
				continue
			}

			if paraBuf.Len() > 0 {
				paraBuf.WriteByte(' ')
			}
			paraBuf.WriteString(line)

			// Break long running text into clean paragraph chunks around sentence ends
			if paraBuf.Len() >= 420 && (strings.HasSuffix(line, ".") || strings.HasSuffix(line, "?") || strings.HasSuffix(line, "!")) {
				flushPara()
			}
		}
		flushPara()
	}

	if title == "" {
		base := strings.TrimSuffix(path.Base(baseURL.Path), path.Ext(baseURL.Path))
		title = NormalizeTypable(strings.ReplaceAll(base, "-", " "))
		if title == "" {
			title = "PDF Document"
		}
	}

	sections := groupIntoSections(title, blocks)
	checkpoints := buildCheckpoints(sections, 560)
	if len(checkpoints) == 0 {
		return nil, errors.New("no extractable text found in PDF (it may be a scanned image PDF)")
	}

	totalWords, totalLinks, totalImages := 0, 0, 0
	for _, cp := range checkpoints {
		totalWords += cp.WordCount
		totalLinks += len(cp.RabbitHoles)
		totalImages += len(cp.Images)
	}

	return &ScrapedArticle{
		URL:         baseURL.String(),
		Host:        baseURL.Host,
		SourceType:  SourcePDF,
		Title:       title,
		Description: description,
		Checkpoints: checkpoints,
		TotalWords:  totalWords,
		TotalLinks:  totalLinks,
		TotalImages: totalImages,
	}, nil
}

func extractPDFPageText(p pdf.Page) string {
	rows, err := p.GetTextByRow()
	if err == nil && len(rows) > 0 {
		var sb strings.Builder
		for _, row := range rows {
			var line strings.Builder
			for i, word := range row.Content {
				s := word.S
				if s == "" {
					continue
				}
				if i > 0 && line.Len() > 0 {
					prev := row.Content[i-1]
					// Insert space when horizontal gap is wider than normal kerning
					if word.X-(prev.X+prev.W) > 1.2 && !strings.HasSuffix(line.String(), " ") && !strings.HasPrefix(s, " ") {
						line.WriteByte(' ')
					}
				}
				line.WriteString(s)
			}
			trimmed := strings.TrimSpace(line.String())
			if trimmed != "" {
				sb.WriteString(trimmed)
				sb.WriteByte('\n')
			}
		}
		if sb.Len() > 0 {
			return sb.String()
		}
	}

	txt, err := p.GetPlainText(nil)
	if err != nil {
		return ""
	}
	return txt
}

func isPDFHeadingLine(line string) bool {
	if len(line) < 4 || len(line) > 72 {
		return false
	}
	if strings.HasSuffix(line, ".") || strings.HasSuffix(line, ",") || strings.HasSuffix(line, ";") {
		return false
	}
	if pdfSectionHeadRegex.MatchString(line) {
		return true
	}
	// Check well-known academic paper section headers or short ALL-CAPS titles
	lower := strings.ToLower(line)
	switch lower {
	case "abstract", "introduction", "background", "conclusion", "conclusions", "references", "summary", "discussion":
		return true
	}
	letters := 0
	uppers := 0
	for _, r := range line {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsUpper(r) {
				uppers++
			}
		}
	}
	return letters >= 5 && letters <= 45 && uppers == letters
}
