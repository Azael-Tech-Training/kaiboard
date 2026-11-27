package store

import (
	"os"
	"strings"
	"testing"

	"kaiboard/internal/scraper"
)

func TestStore_FoldersTagsImagesAndOutputFiles(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "kaiboard-folders-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	s, err := NewStore(tempDir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	// 1. Create custom folder
	folders, createdName, err := s.CreateFolder("Systems Papers")
	if err != nil {
		t.Fatalf("CreateFolder failed: %v", err)
	}
	if createdName != "Systems Papers" || len(folders) != 2 {
		t.Fatalf("expected 2 folders including 'Systems Papers', got %v", folders)
	}

	// 2. Save bookmark with image artifact and custom tag into folder
	art := &scraper.ScrapedArticle{
		URL:        "https://x.com/danhollick/status/2126247678971437136",
		Host:       "x.com",
		SourceType: scraper.SourceX,
		Title:      "What happens if P = NP?",
		Checkpoints: []scraper.Checkpoint{
			{
				ID:        "cp-1",
				Index:     0,
				Title:     "What happens if P = NP?",
				Section:   "What happens if P = NP?",
				Text:      "A phone book search illustrates P versus NP.",
				WordCount: 8,
				XPReward:  25,
				Images: []scraper.ImageArtifact{
					{ID: "img-1", URL: "https://pbs.twimg.com/media/cover.png", Alt: "Cover Diagram"},
				},
			},
		},
		TotalWords:  8,
		TotalImages: 1,
	}

	bm, _, _ := s.SaveBookmarkWithOptions(art, SaveBookmarkOptions{
		Folder:     "Systems Papers",
		CustomTags: []string{"complexity"},
		Activate:   true,
	})

	if bm.Folder != "Systems Papers" {
		t.Errorf("expected folder 'Systems Papers', got %q", bm.Folder)
	}
	if bm.SourceType != "x" {
		t.Errorf("expected sourceType 'x', got %q", bm.SourceType)
	}
	if bm.UselessTag == "" {
		t.Errorf("expected non-empty useless tag")
	}
	if len(bm.Tags) != 3 || bm.Tags[0] != "x" || bm.Tags[1] != bm.UselessTag || bm.Tags[2] != "complexity" {
		t.Errorf("unexpected tags: %v", bm.Tags)
	}

	// 3. Inspect image artifact (+25 XP + badge + written to Markdown)
	updatedBM, stAfterImg, badges, newlyInspected, err := s.InspectImageArtifact(bm.ID, 0, "img-1", "Clear diagram of polynomial vs exponential growth")
	if err != nil || !newlyInspected {
		t.Fatalf("InspectImageArtifact failed: err=%v newly=%v", err, newlyInspected)
	}
	if updatedBM.InspectedImages != 1 || stAfterImg.Gamelogy.XP != 25 || len(badges) != 1 {
		t.Errorf("expected 1 inspected image, 25 XP, 1 badge; got imgs=%d xp=%d badges=%v", updatedBM.InspectedImages, stAfterImg.Gamelogy.XP, badges)
	}

	// 4. Reroll useless tag
	prevUseless := updatedBM.UselessTag
	rerolledBM, _, err := s.UpdateBookmarkTags(bm.ID, "math", "", true)
	if err != nil {
		t.Fatalf("UpdateBookmarkTags failed: %v", err)
	}
	if rerolledBM.UselessTag == prevUseless {
		t.Errorf("expected useless tag to change on reroll, stayed %q", prevUseless)
	}

	// 5. Verify VS Code file tree & written Markdown output file
	tree := s.GetFileTree()
	if len(tree) != 2 || len(tree[1].Files) != 1 {
		t.Fatalf("expected file inside 'Systems Papers' tree node, got %+v", tree)
	}
	outPath, content, err := s.ReadOutputFile(bm.ID)
	if err != nil {
		t.Fatalf("ReadOutputFile failed: %v", err)
	}
	if !strings.HasPrefix(outPath, "library/Systems Papers/") || !strings.HasSuffix(outPath, ".md") {
		t.Errorf("unexpected output path: %q", outPath)
	}
	if !strings.Contains(content, "source: x") || !strings.Contains(content, "Clear diagram of polynomial") {
		t.Errorf("expected frontmatter & image note in Markdown output, got:\n%s", content)
	}

	// 6. Delete folder -> bookmark and its file move back to Inbox
	_, stAfterDel, err := s.DeleteFolder("Systems Papers")
	if err != nil {
		t.Fatalf("DeleteFolder failed: %v", err)
	}
	if stAfterDel.Bookmarks[0].Folder != DefaultFolder {
		t.Errorf("expected bookmark moved to Inbox after folder delete, got %q", stAfterDel.Bookmarks[0].Folder)
	}
}
