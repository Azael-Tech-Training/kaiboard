package scraper

import "strings"

// ExampleURL is the canonical showcase URL used in the UI and fixture tests.
const ExampleURL = "https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/"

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
    <p>Scrolling, text selection, and crisp fonts work out of the box. Compare with <a href="https://ratatui.rs/">Ratatui</a>.</p>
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
