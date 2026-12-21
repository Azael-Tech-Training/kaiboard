package scraper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var xStatusPathRegex = regexp.MustCompile(`^/([^/]+)/status/(\d+)`)
var inlineURLRegex = regexp.MustCompile(`https?://[^\s<>")]+`)

// IsXURL reports whether the URL points to an X (Twitter) post or article.
func IsXURL(u *url.URL) bool {
	if u == nil {
		return false
	}
	host := strings.ToLower(strings.TrimPrefix(u.Host, "www."))
	switch host {
	case "x.com", "twitter.com", "mobile.twitter.com", "mobile.x.com", "fxtwitter.com", "vxtwitter.com":
		return xStatusPathRegex.MatchString(u.Path)
	default:
		return false
	}
}

func extractXStatusRef(u *url.URL) (string, string, bool) {
	m := xStatusPathRegex.FindStringSubmatch(u.Path)
	if len(m) != 3 {
		return "", "", false
	}
	return m[1], m[2], true
}

func (s *Scraper) fetchAndParseX(ctx context.Context, parsedURL *url.URL) (*ScrapedArticle, error) {
	user, statusID, ok := extractXStatusRef(parsedURL)
	if !ok {
		return nil, fmt.Errorf("invalid X status URL: %s", parsedURL.String())
	}

	apiURL := fmt.Sprintf("https://api.fxtwitter.com/%s/status/%s", url.PathEscape(user), statusID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create fxtwitter request: %w", err)
	}
	req.Header.Set("User-Agent", "Kaiboard/1.0 (+https://github.com/historietoon-corp/kaiboard)")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch X post: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("X scraper upstream returned HTTP %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read X response: %w", err)
	}

	return ParseFxTwitterJSON(parsedURL.String(), bodyBytes)
}

// fxTwitterResponse models the relevant subset of api.fxtwitter.com responses.
type fxTwitterResponse struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Tweet   *fxTweet `json:"tweet"`
}

type fxTweet struct {
	URL     string     `json:"url"`
	ID      string     `json:"id"`
	Text    string     `json:"text"`
	RawText *fxRawText `json:"raw_text"`
	Author  struct {
		Name       string `json:"name"`
		ScreenName string `json:"screen_name"`
	} `json:"author"`
	Media   *fxMedia   `json:"media"`
	Article *fxArticle `json:"article"`
	Quote   *fxTweet   `json:"quote"`
}

type fxRawText struct {
	Text   string `json:"text"`
	Facets []struct {
		Type        string `json:"type"`
		Original    string `json:"original"`
		Replacement string `json:"replacement"`
		Display     string `json:"display"`
	} `json:"facets"`
}

type fxMedia struct {
	Photos []struct {
		URL     string `json:"url"`
		AltText string `json:"altText"`
	} `json:"photos"`
	Videos []struct {
		ThumbnailURL string `json:"thumbnail_url"`
	} `json:"videos"`
}

type fxArticle struct {
	Title         string          `json:"title"`
	PreviewText   string          `json:"preview_text"`
	CoverMedia    *fxMediaEntity  `json:"cover_media"`
	MediaEntities []fxMediaEntity `json:"media_entities"`
	Content       *struct {
		Blocks    []fxDraftBlock  `json:"blocks"`
		EntityMap json.RawMessage `json:"entityMap"`
	} `json:"content"`
}

type fxMediaEntity struct {
	MediaID   string `json:"media_id"`
	MediaInfo struct {
		OriginalImgURL string `json:"original_img_url"`
	} `json:"media_info"`
}

type fxDraftBlock struct {
	Type         string `json:"type"`
	Text         string `json:"text"`
	EntityRanges []struct {
		Key    int `json:"key"`
		Offset int `json:"offset"`
		Length int `json:"length"`
	} `json:"entityRanges"`
}

type fxEntityValue struct {
	Type string `json:"type"`
	Data struct {
		URL        string `json:"url"`
		MediaItems []struct {
			MediaID string `json:"mediaId"`
		} `json:"mediaItems"`
	} `json:"data"`
}

// ParseFxTwitterJSON parses an api.fxtwitter.com JSON payload into a ScrapedArticle.
func ParseFxTwitterJSON(rawURL string, data []byte) (*ScrapedArticle, error) {
	var resp fxTwitterResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("decode X post JSON: %w", err)
	}
	if resp.Tweet == nil {
		return nil, errors.New("X post not found or unavailable")
	}

	tweet := resp.Tweet
	canonicalURL := rawURL
	if tweet.URL != "" {
		canonicalURL = tweet.URL
	}
	baseURL, err := normalizeInputURL(canonicalURL)
	if err != nil {
		baseURL, _ = normalizeInputURL("https://x.com/")
	}

	var blocks []rawBlock
	title := ""
	description := ""

	if tweet.Article != nil && tweet.Article.Content != nil && len(tweet.Article.Content.Blocks) > 0 {
		art := tweet.Article
		title = NormalizeTypable(art.Title)
		description = NormalizeTypable(art.PreviewText)
		if title == "" {
			title = fmt.Sprintf("X Article by @%s", tweet.Author.ScreenName)
		}

		// Map media_id -> image URL
		mediaByID := make(map[string]string, len(art.MediaEntities)+1)
		for _, me := range art.MediaEntities {
			if me.MediaID != "" && me.MediaInfo.OriginalImgURL != "" {
				mediaByID[me.MediaID] = me.MediaInfo.OriginalImgURL
			}
		}

		// Include cover media on the opening section
		if art.CoverMedia != nil && art.CoverMedia.MediaInfo.OriginalImgURL != "" {
			blocks = append(blocks, rawBlock{
				kind: "image",
				images: []rawImage{{
					url:     art.CoverMedia.MediaInfo.OriginalImgURL,
					alt:     title + " (Cover)",
					caption: fmt.Sprintf("Cover visual by @%s", tweet.Author.ScreenName),
				}},
			})
		}

		entityMap := parseDraftEntityMap(art.Content.EntityMap)
		imgCounter := 0

		for _, blk := range art.Content.Blocks {
			switch blk.Type {
			case "header-one", "header-two", "header-three":
				heading := NormalizeTypable(blk.Text)
				if heading != "" {
					blocks = append(blocks, rawBlock{kind: "heading", text: heading})
				}
			case "atomic":
				for _, er := range blk.EntityRanges {
					ev, ok := entityMap[strconv.Itoa(er.Key)]
					if !ok {
						continue
					}
					for _, mi := range ev.Data.MediaItems {
						if imgURL, found := mediaByID[mi.MediaID]; found {
							imgCounter++
							blocks = append(blocks, rawBlock{
								kind: "image",
								images: []rawImage{{
									url:     imgURL,
									alt:     fmt.Sprintf("Figure %d (%s)", imgCounter, title),
									caption: fmt.Sprintf("Inline X Article visual #%d by @%s", imgCounter, tweet.Author.ScreenName),
								}},
							})
						}
					}
				}
			default:
				cleanText := NormalizeTypable(blk.Text)
				if cleanText == "" {
					continue
				}
				links := extractInlineURLRabbitHoles(cleanText, baseURL)
				// Also extract Draft.js LINK entities
				for _, er := range blk.EntityRanges {
					if ev, ok := entityMap[strconv.Itoa(er.Key)]; ok && ev.Data.URL != "" {
						if resolved, host, valid := resolveRabbitHoleURL(baseURL, ev.Data.URL); valid {
							label := sliceRunes(blk.Text, er.Offset, er.Offset+er.Length)
							label = NormalizeTypable(label)
							if label == "" {
								label = host
							}
							start := strings.Index(cleanText, label)
							end := start + len(label)
							if start < 0 {
								start, end = 0, len(cleanText)
							}
							links = append(links, rawLink{
								label: label,
								url:   resolved,
								host:  host,
								start: start,
								end:   end,
							})
						}
					}
				}
				bType := "paragraph"
				depth := 0
				order := 0
				switch blk.Type {
				case "unordered-list-item":
					bType = "list-item"
					depth = 1
				case "ordered-list-item":
					bType = "ordered-item"
					depth = 1
					order = 1
				case "blockquote":
					bType = "blockquote"
				}
				blocks = append(blocks, rawBlock{
					kind:      "paragraph",
					blockType: bType,
					depth:     depth,
					order:     order,
					text:      cleanText,
					links:     links,
				})
			}
		}
	} else {
		// Regular tweet or Note Tweet
		authorTag := tweet.Author.Name
		if authorTag == "" {
			authorTag = "@" + tweet.Author.ScreenName
		}
		cleanTweet, tweetLinks := buildTweetParagraph(tweet, baseURL)
		title = fmt.Sprintf("%s (@%s)", authorTag, tweet.Author.ScreenName)
		description = cleanTweet

		var imgs []rawImage
		if tweet.Media != nil {
			for i, p := range tweet.Media.Photos {
				if p.URL == "" {
					continue
				}
				alt := NormalizeTypable(p.AltText)
				if alt == "" {
					alt = fmt.Sprintf("Post Photo %d by @%s", i+1, tweet.Author.ScreenName)
				}
				imgs = append(imgs, rawImage{url: p.URL, alt: alt})
			}
		}

		if cleanTweet != "" {
			blocks = append(blocks, rawBlock{
				kind:   "paragraph",
				text:   cleanTweet,
				links:  tweetLinks,
				images: imgs,
			})
		}

		if tweet.Quote != nil {
			qText, qLinks := buildTweetParagraph(tweet.Quote, baseURL)
			if qText != "" {
				blocks = append(blocks, rawBlock{
					kind: "heading",
					text: fmt.Sprintf("Quoted: @%s", tweet.Quote.Author.ScreenName),
				})
				blocks = append(blocks, rawBlock{
					kind:  "paragraph",
					text:  qText,
					links: qLinks,
				})
			}
		}
	}

	sections := groupIntoSections(title, blocks)
	checkpoints := buildCheckpoints(sections, 560)
	if len(checkpoints) == 0 {
		return nil, errors.New("no typable text found in X post")
	}

	totalWords, totalLinks, totalImages := 0, 0, 0
	for _, cp := range checkpoints {
		totalWords += cp.WordCount
		totalLinks += len(cp.RabbitHoles)
		totalImages += len(cp.Images)
	}

	return &ScrapedArticle{
		URL:         baseURL.String(),
		Host:        "x.com",
		SourceType:  SourceX,
		Title:       title,
		Description: description,
		Checkpoints: checkpoints,
		TotalWords:  totalWords,
		TotalLinks:  totalLinks,
		TotalImages: totalImages,
	}, nil
}

func buildTweetParagraph(tweet *fxTweet, baseURL *url.URL) (string, []rawLink) {
	text := tweet.Text
	var links []rawLink
	seen := make(map[string]bool)

	if tweet.RawText != nil {
		for _, f := range tweet.RawText.Facets {
			if f.Type == "url" && f.Replacement != "" {
				if resolved, host, ok := resolveRabbitHoleURL(baseURL, f.Replacement); ok && !seen[resolved] {
					seen[resolved] = true
					label := NormalizeTypable(f.Display)
					if label == "" {
						label = host
					}
					// Replace raw URL in tweet prose with cleaner display text so it's pleasant to type
					text = strings.ReplaceAll(text, f.Replacement, label)
					if f.Original != "" {
						text = strings.ReplaceAll(text, f.Original, label)
					}
					links = append(links, rawLink{label: label, url: resolved, host: host})
				}
			}
		}
	}

	clean := NormalizeTypable(text)
	for i := range links {
		start := strings.Index(clean, links[i].label)
		if start >= 0 {
			links[i].start = start
			links[i].end = start + len(links[i].label)
		} else {
			links[i].start = 0
			links[i].end = len(clean)
		}
	}

	for _, l := range extractInlineURLRabbitHoles(clean, baseURL) {
		if !seen[l.url] {
			seen[l.url] = true
			links = append(links, l)
		}
	}

	return clean, links
}

func parseDraftEntityMap(raw json.RawMessage) map[string]fxEntityValue {
	out := make(map[string]fxEntityValue)
	if len(raw) == 0 {
		return out
	}

	// Format 1: Array of { "key": "0", "value": { ... } } (fxtwitter format)
	var arr []struct {
		Key   string        `json:"key"`
		Value fxEntityValue `json:"value"`
	}
	if err := json.Unmarshal(raw, &arr); err == nil && len(arr) > 0 {
		for _, item := range arr {
			out[item.Key] = item.Value
		}
		return out
	}

	// Format 2: Map { "0": { ... } }
	var obj map[string]fxEntityValue
	if err := json.Unmarshal(raw, &obj); err == nil {
		return obj
	}
	return out
}

func sliceRunes(s string, start, end int) string {
	r := []rune(s)
	if start < 0 {
		start = 0
	}
	if end > len(r) {
		end = len(r)
	}
	if start >= end {
		return ""
	}
	return string(r[start:end])
}

func extractInlineURLRabbitHoles(cleanText string, baseURL *url.URL) []rawLink {
	matches := inlineURLRegex.FindAllStringIndex(cleanText, -1)
	var links []rawLink
	seen := make(map[string]bool)
	for _, m := range matches {
		raw := strings.TrimRight(cleanText[m[0]:m[1]], ".,;:!?)")
		resolved, host, ok := resolveRabbitHoleURL(baseURL, raw)
		if !ok || seen[resolved] {
			continue
		}
		seen[resolved] = true
		links = append(links, rawLink{
			label: raw,
			url:   resolved,
			host:  host,
			start: m[0],
			end:   m[0] + len(raw),
		})
	}
	return links
}
