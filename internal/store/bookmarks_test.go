package store

import (
	"os"
	"testing"

	"kaiboard/internal/scraper"
)

func TestStore_BookmarkCheckpointsRabbitHolesAndGamelogy(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "kaiboard-bm-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	s, err := NewStore(tempDir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	rootArticle := &scraper.ScrapedArticle{
		URL:   "https://sockpuppet.org/blog/2026/08/20/stop-making-tuis/",
		Host:  "sockpuppet.org",
		Title: "Stop Making TUIs",
		Checkpoints: []scraper.Checkpoint{
			{
				ID:        "cp-1",
				Index:     0,
				Title:     "Stop Making TUIs",
				Section:   "Stop Making TUIs",
				Text:      "This is MDV.app, a native markdown viewer.",
				WordCount: 7,
				XPReward:  30,
				RabbitHoles: []scraper.RabbitHole{
					{ID: "rh-mdv", Label: "MDV.app", URL: "https://github.com/tqbf/mdv", Host: "github.com", AnchorStart: 8, AnchorEnd: 15},
				},
			},
			{
				ID:        "cp-2",
				Index:     1,
				Title:     "But First, A Word About CLIs and TUIs",
				Section:   "But First, A Word About CLIs and TUIs",
				Text:      "Building a CLI is almost always a good idea.",
				WordCount: 9,
				XPReward:  30,
				RabbitHoles: []scraper.RabbitHole{},
			},
		},
		TotalWords: 16,
		TotalLinks: 1,
	}

	bm, _, _ := s.SaveBookmark(rootArticle, "", "", "")
	if bm.Depth != 0 {
		t.Errorf("expected root depth 0, got %d", bm.Depth)
	}
	if len(s.ListBookmarks()) != 1 {
		t.Fatalf("expected 1 stored bookmark, got %d", len(s.ListBookmarks()))
	}

	// Build a 12-key streak -> x2 combo multiplier
	for i := 0; i < 12; i++ {
		s.RecordKeystroke("e", true)
	}
	if st := s.GetState(); st.Gamelogy.ComboMultiplier != 2 {
		t.Errorf("expected x2 combo multiplier at streak 12, got x%d", st.Gamelogy.ComboMultiplier)
	}

	// Discover rabbit hole while typing
	_, stAfterDisc, newlyDisc, err := s.DiscoverRabbitHole(bm.ID, 0, "rh-mdv")
	if err != nil || !newlyDisc {
		t.Fatalf("DiscoverRabbitHole failed: err=%v newlyDisc=%v", err, newlyDisc)
	}
	if stAfterDisc.Gamelogy.XP != 15 || stAfterDisc.Gamelogy.RabbitHolesDiscovered != 1 {
		t.Errorf("expected +15 XP and 1 discovered rabbit hole, got %+v", stAfterDisc.Gamelogy)
	}

	// Complete checkpoint 0 with 99% accuracy and 62 WPM -> 3 stars + badges + x2 combo!
	summary, updatedBM, stAfterCP, err := s.CompleteCheckpoint(bm.ID, 0, 62.0, 99.0, 0, 12.0)
	if err != nil {
		t.Fatalf("CompleteCheckpoint failed: %v", err)
	}
	if summary.Stars != 3 {
		t.Errorf("expected 3 stars, got %d", summary.Stars)
	}
	if summary.ComboMultiplier != 2 {
		t.Errorf("expected x2 combo in summary, got x%d", summary.ComboMultiplier)
	}
	if updatedBM.ActiveCheckpoint != 1 {
		t.Errorf("expected auto-advance to checkpoint 1, got %d", updatedBM.ActiveCheckpoint)
	}
	if stAfterCP.Gamelogy.CheckpointsCleared != 1 {
		t.Errorf("expected 1 checkpoint cleared, got %d", stAfterCP.Gamelogy.CheckpointsCleared)
	}
	if len(summary.NewlyUnlockedBadges) < 2 {
		t.Errorf("expected first-bonfire + sharpshooter + speed-demon badges, got %+v", summary.NewlyUnlockedBadges)
	}

	// Dive into the Rabbit Hole (MDV.app) -> Depth 1 + breadcrumb trail + badge
	childArticle := &scraper.ScrapedArticle{
		URL:   "https://github.com/tqbf/mdv",
		Host:  "github.com",
		Title: "MDV.app",
		Checkpoints: []scraper.Checkpoint{
			{ID: "cp-1", Index: 0, Title: "MDV.app", Section: "MDV.app", Text: "A native macOS Markdown viewer.", WordCount: 5, XPReward: 25},
		},
		TotalWords: 5,
	}
	childBM, stAfterDive, diveBadges := s.SaveBookmark(childArticle, bm.ID, "MDV.app", "rh-mdv")
	if childBM.Depth != 1 {
		t.Errorf("expected rabbit hole depth 1, got %d", childBM.Depth)
	}
	if stAfterDive.Gamelogy.RabbitHolesDived != 1 {
		t.Errorf("expected RabbitHolesDived=1, got %d", stAfterDive.Gamelogy.RabbitHolesDived)
	}
	if len(diveBadges) == 0 {
		t.Errorf("expected down-the-rabbit-hole badge")
	}

	_, trail, ok := s.GetBookmark(childBM.ID)
	if !ok || len(trail) != 2 {
		t.Fatalf("expected breadcrumb trail of length 2, got %+v (ok=%v)", trail, ok)
	}
	if trail[0].Title != "Stop Making TUIs" || trail[1].Title != "MDV.app" {
		t.Errorf("unexpected breadcrumb trail: %+v", trail)
	}
}
