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

func TestParseHTML_ExtractsImageArtifacts(t *testing.T) {
	art, ok := FixtureArticle(ExampleURL)
	if !ok {
		t.Fatalf("expected fixture article for %s", ExampleURL)
	}
	if art.SourceType != SourceWeb {
		t.Errorf("expected sourceType 'web', got %q", art.SourceType)
	}
	if art.TotalImages != 1 {
		t.Fatalf("expected 1 image artifact, got %d", art.TotalImages)
	}
	img := art.Checkpoints[0].Images[0]
	if img.URL != "https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/SCR-MDV.png" {
		t.Errorf("expected resolved relative image URL, got %q", img.URL)
	}
	if img.Alt != "MDV.app native macOS Markdown viewer" {
		t.Errorf("unexpected image alt: %q", img.Alt)
	}
}

func TestParseFxTwitterJSON_XArticleWithImagesAndHeadings(t *testing.T) {
	art, ok := FixtureArticle(ExampleXURL)
	if !ok {
		t.Fatalf("expected X fixture article")
	}
	if art.SourceType != SourceX {
		t.Errorf("expected sourceType 'x', got %q", art.SourceType)
	}
	if art.Title != "What happens if P = NP?" {
		t.Errorf("expected title 'What happens if P = NP?', got %q", art.Title)
	}
	if len(art.Checkpoints) != 2 {
		t.Fatalf("expected 2 checkpoints, got %d", len(art.Checkpoints))
	}
	if art.Checkpoints[1].Title != "We might not be doomed" {
		t.Errorf("expected header-two subtitle checkpoint, got %q", art.Checkpoints[1].Title)
	}
	if art.TotalImages != 2 {
		t.Errorf("expected 2 images (cover + inline figure), got %d", art.TotalImages)
	}
	if art.TotalLinks != 1 {
		t.Errorf("expected 1 extracted inline URL rabbit hole, got %d", art.TotalLinks)
	}
}

func TestParseHTML_PreservesFormattedBlocksAndNestedLists(t *testing.T) {
	htmlDoc := `<!doctype html><html><body><article>
		<h1>Structured Article</h1>
		<p>Lead paragraph before the list.</p>
		<ul>
			<li>First level item.
				<ul>
					<li>Nested second level item with <a href="https://ratatui.rs/">Ratatui</a>.</li>
				</ul>
			</li>
		</ul>
		<ol>
			<li>Ordered step one.</li>
			<li>Ordered step two.</li>
		</ol>
		<blockquote><p>Quoted insight worth typing carefully.</p></blockquote>
	</article></body></html>`

	art, err := ParseHTML("https://example.org/structured", htmlDoc)
	if err != nil {
		t.Fatalf("ParseHTML failed: %v", err)
	}
	if len(art.Checkpoints) != 1 {
		t.Fatalf("expected 1 checkpoint, got %d", len(art.Checkpoints))
	}
	cp := art.Checkpoints[0]
	if len(cp.Blocks) != 6 {
		t.Fatalf("expected 6 formatted blocks, got %d: %+v", len(cp.Blocks), cp.Blocks)
	}

	want := []struct {
		typ   string
		depth int
		order int
	}{
		{"paragraph", 0, 0},
		{"list-item", 1, 0},
		{"list-item", 2, 0},
		{"ordered-item", 1, 1},
		{"ordered-item", 1, 2},
		{"blockquote", 0, 0},
	}
	for i, w := range want {
		b := cp.Blocks[i]
		if b.Type != w.typ || b.Depth != w.depth || b.Order != w.order {
			t.Errorf("block %d: got (%s, depth=%d, order=%d), want (%s, depth=%d, order=%d)",
				i, b.Type, b.Depth, b.Order, w.typ, w.depth, w.order)
		}
		if cp.Text[b.Start:b.End] != b.Text {
			t.Errorf("block %d slice mismatch: cp.Text[%d:%d]=%q, want %q", i, b.Start, b.End, cp.Text[b.Start:b.End], b.Text)
		}
	}

	if len(cp.RabbitHoles) != 1 {
		t.Fatalf("expected 1 rabbit hole inside nested list item, got %d", len(cp.RabbitHoles))
	}
	rh := cp.RabbitHoles[0]
	if cp.Text[rh.AnchorStart:rh.AnchorEnd] != "Ratatui" {
		t.Errorf("expected rabbit hole slice 'Ratatui', got %q", cp.Text[rh.AnchorStart:rh.AnchorEnd])
	}
}

func TestLiveFetch_XAndPDF(t *testing.T) {
	if os.Getenv("KAIBOARD_LIVE_TEST") != "1" {
		t.Skip("set KAIBOARD_LIVE_TEST=1 to run live X and PDF scrape tests")
	}

	s := New()

	// 1. Live X Article: Dan Hollick P=NP
	xArt, err := s.FetchAndParse(context.Background(), "https://x.com/danhollick/status/2126247678971437136?a=MiGcR-BrsSk3vLPnOvU&s=46")
	if err != nil {
		t.Fatalf("live X fetch failed: %v", err)
	}
	if xArt.SourceType != SourceX {
		t.Errorf("expected sourceType 'x', got %q", xArt.SourceType)
	}
	if len(xArt.Checkpoints) < 2 || xArt.TotalImages < 5 {
		t.Errorf("expected multi-checkpoint X article with images, got cp=%d imgs=%d", len(xArt.Checkpoints), xArt.TotalImages)
	}
	t.Logf("Live X scraped %q: %d checkpoints, %d words, %d images", xArt.Title, len(xArt.Checkpoints), xArt.TotalWords, xArt.TotalImages)

	// 2. Live PDF: Fred Brooks 86-020.pdf
	pdfArt, err := s.FetchAndParse(context.Background(), "https://www.cs.unc.edu/techreports/86-020.pdf")
	if err != nil {
		t.Fatalf("live PDF fetch failed: %v", err)
	}
	if pdfArt.SourceType != SourcePDF {
		t.Errorf("expected sourceType 'pdf', got %q", pdfArt.SourceType)
	}
	if len(pdfArt.Checkpoints) < 2 || pdfArt.TotalWords < 200 {
		t.Errorf("expected substantial PDF extraction, got cp=%d words=%d", len(pdfArt.Checkpoints), pdfArt.TotalWords)
	}
	t.Logf("Live PDF scraped %q: %d checkpoints, %d words", pdfArt.Title, len(pdfArt.Checkpoints), pdfArt.TotalWords)
	t.Logf("  First checkpoint sample: %q", pdfArt.Checkpoints[0].Text[:min(140, len(pdfArt.Checkpoints[0].Text))])
}

func TestParseHTML_IgnoresTrailingEmptyArticleSkeletons(t *testing.T) {
	// Regression test modeled on blog.cloudflare.com/code-mode/ which renders
	// empty <article class="animate-pulse"> related-post placeholders after the real post.
	htmlDoc := `<!doctype html>
<html>
<head>
  <title>Code Mode: The better way to use MCP</title>
  <meta property="og:title" content="Code Mode: The better way to use MCP">
</head>
<body>
  <main>
    <article class="mx-auto max-w-page">
      <div class="post-content">
        <header><h1>Code Mode: The better way to use MCP</h1></header>
        <div class="article-content">
          <p>It turns out we&#39;ve all been using MCP wrong. Most agents expose tools directly to the <a href="https://www.cloudflare.com/learning/ai/what-is-large-language-model/">LLM</a>.</p>
          <h2>What&#39;s MCP?</h2>
          <p>Model Context Protocol gives AI agents access to external tools cleanly and uniformly.</p>
        </div>
      </div>
    </article>
    <section aria-label="Loading related posts">
      <article class="animate-pulse"><div class="h-3"></div></article>
      <article class="animate-pulse"><div class="h-3"></div></article>
    </section>
  </main>
</body>
</html>`

	art, err := ParseHTML("https://blog.cloudflare.com/code-mode/", htmlDoc)
	if err != nil {
		t.Fatalf("ParseHTML failed: %v", err)
	}
	if art.Title != "Code Mode: The better way to use MCP" {
		t.Errorf("expected title 'Code Mode: The better way to use MCP', got %q", art.Title)
	}
	if len(art.Checkpoints) != 2 {
		t.Fatalf("expected 2 checkpoints, got %d", len(art.Checkpoints))
	}
	if art.Checkpoints[1].Title != "What's MCP?" {
		t.Errorf("expected subtitle checkpoint 'What's MCP?', got %q", art.Checkpoints[1].Title)
	}
	if art.TotalLinks != 1 {
		t.Errorf("expected 1 rabbit hole, got %d", art.TotalLinks)
	}
}
