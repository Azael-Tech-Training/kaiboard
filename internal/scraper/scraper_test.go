package scraper

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestParseHTML_SockpuppetStyleCheckpointsAndRabbitHoles(t *testing.T) {
	sampleHTML := `<!doctype html>
<html lang="en">
<head>
  <title>Stop Making TUIs &mdash; A Final Ward</title>
  <meta name="description" content="It&#39;s time to stop drawing user interfaces with punctuation characters.">
</head>
<body>
  <header><div class="navi"><a href="/about">Meta</a></div></header>
  <article>
    <header>
      <h1><a href="https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/">Stop Making TUIs</a></h1>
    </header>
    <div class="content">
      <p><strong>Our field has a weird relationship with terminal interfaces.</strong></p>
      <p>This is <a href="https://github.com/tqbf/mdv">MDV.app</a>, the greatest Markdown viewer. I’ve already <a href="/blog/2026/05/12/emacsification/">written a bunch about MDV</a>.</p>
      <p>❦</p>
      <p><strong>But First, A Word About CLIs and TUIs:</strong> command-line interfaces — and terminal user interfaces — are products of the 1970s. Even with <a href="https://ratatui.rs/">Ratatui</a> or <a href="https://github.com/charmbracelet/bubbletea">Bubbletea</a>, you’re fighting the terminal.</p>
      <p>❦</p>
      <p><span class="sidenote sn-lead">(or whatever’s been <a href="https://signal.org/download/">passing for native</a>)</span>Agents have dissolved the boundary between frontend and backend.</p>
    </div>
  </article>
  <footer>Copyright Thomas Ptacek</footer>
</body>
</html>`

	article, err := ParseHTML("https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/", sampleHTML)
	if err != nil {
		t.Fatalf("ParseHTML failed: %v", err)
	}

	if article.Title != "Stop Making TUIs" {
		t.Errorf("expected title 'Stop Making TUIs', got %q", article.Title)
	}

	if len(article.Checkpoints) != 3 {
		t.Fatalf("expected 3 checkpoints split by fleurons, got %d: %+v", len(article.Checkpoints), article.Checkpoints)
	}

	// Verify checkpoint 1
	cp1 := article.Checkpoints[0]
	if cp1.Section != "Stop Making TUIs" {
		t.Errorf("expected cp1 section 'Stop Making TUIs', got %q", cp1.Section)
	}
	if len(cp1.RabbitHoles) != 2 {
		t.Fatalf("expected 2 rabbit holes in cp1, got %d", len(cp1.RabbitHoles))
	}
	if cp1.RabbitHoles[0].Label != "MDV.app" || cp1.RabbitHoles[0].URL != "https://github.com/tqbf/mdv" {
		t.Errorf("unexpected first rabbit hole: %+v", cp1.RabbitHoles[0])
	}
	// Verify relative link resolution
	if cp1.RabbitHoles[1].URL != "https://sockpuppet.org/blog/2026/05/12/emacsification/" {
		t.Errorf("expected resolved relative URL, got %q", cp1.RabbitHoles[1].URL)
	}
	// Verify exact anchor offsets match substring
	rh0 := cp1.RabbitHoles[0]
	gotSlice := cp1.Text[rh0.AnchorStart:rh0.AnchorEnd]
	if gotSlice != "MDV.app" {
		t.Errorf("expected anchor slice 'MDV.app', got %q (offsets %d..%d in %q)", gotSlice, rh0.AnchorStart, rh0.AnchorEnd, cp1.Text)
	}

	// Verify checkpoint 2 derived bold lead-in as subtitle
	cp2 := article.Checkpoints[1]
	if cp2.Section != "But First, A Word About CLIs and TUIs" {
		t.Errorf("expected cp2 subtitle from bold lead-in, got %q", cp2.Section)
	}
	if len(cp2.RabbitHoles) != 2 {
		t.Errorf("expected 2 rabbit holes in cp2 (Ratatui, Bubbletea), got %d", len(cp2.RabbitHoles))
	}

	// Verify checkpoint 3 stripped sidenote text from prose but kept its link as a rabbit hole!
	cp3 := article.Checkpoints[2]
	if strings.Contains(cp3.Text, "passing for native") {
		t.Errorf("expected sidenote text excluded from typable prose, got %q", cp3.Text)
	}
	if len(cp3.RabbitHoles) != 1 || cp3.RabbitHoles[0].URL != "https://signal.org/download/" {
		t.Errorf("expected sidenote link preserved as rabbit hole, got %+v", cp3.RabbitHoles)
	}

	// Verify 100% ASCII typability across all checkpoints
	for _, cp := range article.Checkpoints {
		for i, r := range cp.Text {
			if r < 0x20 || r > 0x7e {
				t.Errorf("checkpoint %q contains non-typable rune %U at index %d", cp.Title, r, i)
			}
		}
	}
}

func TestParseHTML_StandardSubtitles(t *testing.T) {
	htmlDoc := `<html><body><main>
		<h1>Understanding Go Channels</h1>
		<p>Channels connect concurrent goroutines safely.</p>
		<h2>Buffered Channels</h2>
		<p>A buffered channel holds elements up to its capacity. See <a href="https://go.dev/doc/effective_go">Effective Go</a>.</p>
		<h3>Closing Channels</h3>
		<p>Only the sender should close a channel, never the receiver.</p>
	</main></body></html>`

	article, err := ParseHTML("https://example.org/channels", htmlDoc)
	if err != nil {
		t.Fatalf("ParseHTML failed: %v", err)
	}

	if len(article.Checkpoints) != 3 {
		t.Fatalf("expected 3 subtitle checkpoints, got %d", len(article.Checkpoints))
	}

	wantTitles := []string{"Understanding Go Channels", "Buffered Channels", "Closing Channels"}
	for i, want := range wantTitles {
		if article.Checkpoints[i].Title != want {
			t.Errorf("checkpoint %d: expected title %q, got %q", i, want, article.Checkpoints[i].Title)
		}
	}
}

func TestLiveFetch_Sockpuppet(t *testing.T) {
	if os.Getenv("KAIBOARD_LIVE_TEST") != "1" {
		t.Skip("set KAIBOARD_LIVE_TEST=1 to run live scrape check")
	}

	s := New()
	art, err := s.FetchAndParse(context.Background(), "https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/")
	if err != nil {
		t.Fatalf("live FetchAndParse failed: %v", err)
	}
	if art.Title != "Stop Making TUIs" {
		t.Errorf("expected title 'Stop Making TUIs', got %q", art.Title)
	}
	if len(art.Checkpoints) < 4 {
		t.Errorf("expected >= 4 checkpoints, got %d", len(art.Checkpoints))
	}
	if art.TotalLinks < 10 {
		t.Errorf("expected >= 10 rabbit holes, got %d", art.TotalLinks)
	}
	t.Logf("Scraped %q: %d checkpoints, %d words, %d rabbit holes", art.Title, len(art.Checkpoints), art.TotalWords, art.TotalLinks)
	for _, cp := range art.Checkpoints {
		t.Logf("  [%s] %s (%dw, %d XP, %d links)", cp.ID, cp.Title, cp.WordCount, cp.XPReward, len(cp.RabbitHoles))
	}
}
