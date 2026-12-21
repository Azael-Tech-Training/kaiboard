package scraper

import "strings"

// ExampleURL is the canonical showcase URL used in the UI and fixture tests.
const (
	ExampleURL    = "https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/"
	ExampleXURL   = "https://x.com/danhollick/status/2126247678971437136"
	ExamplePDFURL = "https://www.cs.unc.edu/techreports/86-020.pdf"
)

// FixtureArticle returns a deterministic ScrapedArticle for well-known URLs in fixture mode.
func FixtureArticle(rawURL string) (*ScrapedArticle, bool) {
	lower := strings.ToLower(strings.TrimRight(strings.TrimSpace(rawURL), "/"))

	if strings.Contains(lower, "x.com/danhollick/status/2126247678971437136") {
		art, err := ParseFxTwitterJSON(rawURL, []byte(xDanHollickFixtureJSON))
		if err == nil {
			return art, true
		}
	}

	if strings.Contains(lower, "cs.unc.edu/techreports/86-020.pdf") {
		art, err := ParseHTML(rawURL, pdfBrooksFixtureHTML)
		if err == nil {
			art.SourceType = SourcePDF
			return art, true
		}
	}

	if fx, ok := FixtureHTML(rawURL); ok {
		art, err := ParseHTML(rawURL, fx)
		if err == nil {
			return art, true
		}
	}

	return nil, false
}

// FixtureHTML returns deterministic HTML for well-known URLs when running in fixture mode.
func FixtureHTML(rawURL string) (string, bool) {
	lower := strings.ToLower(strings.TrimRight(strings.TrimSpace(rawURL), "/"))

	switch {
	case strings.Contains(lower, "sockpuppet.org/blog/2026/08/20/stop-making-tuis"):
		return sockpuppetFixtureHTML, true
	case strings.Contains(lower, "github.com/tqbf/mdv"):
		return mdvFixtureHTML, true
	case strings.Contains(lower, "ratatui.rs"):
		return ratatuiFixtureHTML, true
	case strings.Contains(lower, "example.test"):
		return genericFixtureHTML, true
	default:
		return "", false
	}
}

const sockpuppetFixtureHTML = `<!doctype html>
<html lang="en">
<head>
  <title>Stop Making TUIs &mdash; A Final Ward</title>
  <meta name="description" content="It is time to stop drawing user interfaces with punctuation characters. Native UI is a solved problem.">
</head>
<body>
  <article>
    <header>
      <h1><a href="https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/">Stop Making TUIs</a></h1>
    </header>
    <div class="content">
      <p><img src="SCR-MDV.png" alt="MDV.app native macOS Markdown viewer" title="Screenshot of MDV.app rendering clean native typography"></p>
      <p>Our field has a weird relationship with terminal interfaces. This is <a href="https://github.com/tqbf/mdv">MDV.app</a>, a fast native Markdown viewer.</p>
      <p>❦</p>
      <p><strong>But First, A Word About CLIs and TUIs:</strong> Building a CLI is almost always a good idea. Even with <a href="https://ratatui.rs/">Ratatui</a>, you are fighting the terminal.</p>
      <p>❦</p>
      <p><strong>Native UI With Agents:</strong> Agents have dissolved the boundary between frontend and backend. Go build a native UI today.</p>
    </div>
  </article>
</body>
</html>`

const mdvFixtureHTML = `<!doctype html>
<html lang="en">
<head>
  <title>MDV.app - Native macOS Markdown Viewer</title>
</head>
<body>
  <article>
    <h1>MDV.app</h1>
    <p>MDV is a lightweight native Markdown viewer built for speed and clean typography.</p>
    <h2>Why Native Wins</h2>
    <p>Every pixel respects system fonts and smooth scrolling physics.</p>
    <ul>
      <li>Scrolling, text selection, and crisp fonts work out of the box.
        <ul>
          <li>Sub-millisecond layout updates without terminal grid flicker.</li>
          <li>Compare with <a href="https://ratatui.rs/">Ratatui</a> when evaluating native ergonomics.</li>
        </ul>
      </li>
    </ul>
    <blockquote><p>Native UI is a solved problem. Stop drawing boxes with punctuation characters.</p></blockquote>
  </article>
</body>
</html>`

const ratatuiFixtureHTML = `<!doctype html>
<html lang="en">
<head>
  <title>Ratatui - Rust Terminal User Interfaces</title>
</head>
<body>
  <article>
    <h1>Ratatui</h1>
    <p>Ratatui is a Rust library for cooking up terminal user interfaces with widgets and layouts.</p>
  </article>
</body>
</html>`

const genericFixtureHTML = `<!doctype html>
<html lang="en">
<head>
  <title>Sample Technical Article</title>
</head>
<body>
  <article>
    <h1>Sample Technical Article</h1>
    <p>Typing through technical prose builds deeper recall and keyboard fluency.</p>
    <h2>Exploring Sources</h2>
    <p>Follow inline links like <a href="https://github.com/tqbf/mdv">MDV.app</a> to dive deeper.</p>
  </article>
</body>
</html>`

const xDanHollickFixtureJSON = `{
  "code": 200,
  "message": "OK",
  "tweet": {
    "url": "https://x.com/DanHollick/status/2126247678971437136",
    "id": "2126247678971437136",
    "text": "If the rumours are true, the next few weeks are going to be interesting.",
    "author": {
      "name": "Dan Hollick",
      "screen_name": "DanHollick"
    },
    "article": {
      "title": "What happens if P = NP?",
      "preview_text": "What happens if a P versus NP proof lands and changes cryptography.",
      "cover_media": {
        "media_id": "cover-1",
        "media_info": {
          "original_img_url": "https://pbs.twimg.com/media/HYHlgkxXcAAOC01.png"
        }
      },
      "media_entities": [
        {
          "media_id": "m-1",
          "media_info": {
            "original_img_url": "https://pbs.twimg.com/media/HYHcZ-YWYAAdemo.png"
          }
        }
      ],
      "content": {
        "blocks": [
          { "type": "unstyled", "text": "The best way to explain P and NP problems is through a phone book search example." },
          { "type": "atomic", "text": " ", "entityRanges": [{ "key": 0, "offset": 0, "length": 1 }] },
          { "type": "header-two", "text": "We might not be doomed" },
          { "type": "unstyled", "text": "Even if a proof exists, polynomial time constants can still keep cryptography practical. Read more at https://github.com/tqbf/mdv" }
        ],
        "entityMap": [
          {
            "key": "0",
            "value": {
              "type": "MEDIA",
              "data": { "mediaItems": [{ "mediaId": "m-1" }] }
            }
          }
        ]
      }
    }
  }
}`

const pdfBrooksFixtureHTML = `<!doctype html>
<html lang="en">
<head><title>No Silver Bullet - Essence and Accidents of Software Engineering</title></head>
<body>
  <article>
    <h1>No Silver Bullet: Essence and Accidents of Software Engineering</h1>
    <h2>Abstract</h2>
    <p>Fashioning complex conceptual constructs is the essence of software engineering. Accidental tasks represent past difficulties that tools can reduce.</p>
    <h2>Promising Attacks on the Conceptual Essence</h2>
    <p>Buy versus build, rapid prototyping, incremental development, and growing great designers remain the strongest ways forward. See https://ratatui.rs/ for modern UI tooling.</p>
  </article>
</body>
</html>`
