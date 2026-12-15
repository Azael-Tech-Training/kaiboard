package store

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// DefaultFolder is the built-in root folder for newly scraped bookmarks.
const DefaultFolder = "Inbox"

// UselessTagPool provides playful gamelogy tags automatically paired with each bookmark's source tag.
var UselessTagPool = []string{
	"scroll-goblin",
	"certified-banger",
	"pure-lore",
	"vibe-certified",
	"touch-grass-later",
	"keyboard-fuel",
	"rabbit-certified",
	"zero-silver-bullets",
	"brain-snacks",
	"certified-yapping",
	"caffeinated-prose",
	"tab-hoarder-approved",
}

// FileTreeNode represents a single written output Markdown file in the VS Code-style explorer.
type FileTreeNode struct {
	BookmarkID      string `json:"bookmarkId"`
	Name            string `json:"name"`
	Path            string `json:"path"`
	Title           string `json:"title"`
	SourceType      string `json:"sourceType"`
	ProgressPercent int    `json:"progressPercent"`
	SizeBytes       int64  `json:"sizeBytes"`
	UpdatedAt       int64  `json:"updatedAt"`
}

// FolderTreeNode represents a bookmark folder and its written output files.
type FolderTreeNode struct {
	Name  string         `json:"name"`
	Files []FileTreeNode `json:"files"`
}

var (
	nonSlugRegex     = regexp.MustCompile(`[^a-z0-9]+`)
	folderCleanRegex = regexp.MustCompile(`[^A-Za-z0-9 _\-]+`)
)

func sanitizeFolderName(raw string) string {
	cleaned := strings.TrimSpace(folderCleanRegex.ReplaceAllString(raw, ""))
	cleaned = strings.Join(strings.Fields(cleaned), " ")
	if cleaned == "" {
		return DefaultFolder
	}
	if len(cleaned) > 40 {
		cleaned = strings.TrimSpace(cleaned[:40])
	}
	return cleaned
}

func slugifyFilename(title, id string) string {
	lower := strings.ToLower(title)
	slug := strings.Trim(nonSlugRegex.ReplaceAllString(lower, "-"), "-")
	if slug == "" {
		slug = id
	}
	if len(slug) > 48 {
		slug = strings.TrimRight(slug[:48], "-")
	}
	return slug + ".md"
}

func pickUselessTag(seed string, offset int) string {
	sum := sha1.Sum([]byte(seed))
	idx := (int(sum[0]) + int(sum[1]) + offset) % len(UselessTagPool)
	if idx < 0 {
		idx = -idx
	}
	return UselessTagPool[idx]
}

func normalizeTag(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	lower = strings.TrimPrefix(lower, "#")
	lower = strings.Trim(nonSlugRegex.ReplaceAllString(lower, "-"), "-")
	if len(lower) > 32 {
		lower = strings.TrimRight(lower[:32], "-")
	}
	return lower
}

// composeBookmarkTags guarantees every bookmark starts with its source tag (web/x/pdf)
// followed by its playful useless tag and any deduplicated custom tags.
func composeBookmarkTags(sourceType, uselessTag string, existing []string) []string {
	out := make([]string, 0, len(existing)+2)
	seen := make(map[string]bool)

	add := func(t string) {
		n := normalizeTag(t)
		if n == "" || seen[n] {
			return
		}
		seen[n] = true
		out = append(out, n)
	}

	if sourceType != "" {
		add(sourceType)
	}
	if uselessTag != "" {
		add(uselessTag)
	}
	for _, t := range existing {
		// Skip stale source tags if any
		n := normalizeTag(t)
		if n == "web" || n == "x" || n == "pdf" {
			continue
		}
		add(n)
	}
	return out
}

func (s *Store) ensureFolderExistsLocked(name string) {
	if len(s.state.Folders) == 0 {
		s.state.Folders = []string{DefaultFolder}
	}
	for _, f := range s.state.Folders {
		if strings.EqualFold(f, name) {
			return
		}
	}
	s.state.Folders = append(s.state.Folders, name)
}

// ListFolders returns all configured bookmark folders.
func (s *Store) ListFolders() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.state.Folders) == 0 {
		return []string{DefaultFolder}
	}
	out := make([]string, len(s.state.Folders))
	copy(out, s.state.Folders)
	return out
}

// CreateFolder creates a new bookmark folder and creates its directory under library/.
func (s *Store) CreateFolder(rawName string) ([]string, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name := sanitizeFolderName(rawName)
	if strings.TrimSpace(rawName) == "" {
		return nil, "", errors.New("folder name is required")
	}

	for _, existing := range s.state.Folders {
		if strings.EqualFold(existing, name) {
			out := make([]string, len(s.state.Folders))
			copy(out, s.state.Folders)
			return out, existing, nil
		}
	}

	s.state.Folders = append(s.state.Folders, name)
	_ = os.MkdirAll(filepath.Join(s.dataDir, "library", name), 0755)
	_ = s.saveLocked()

	out := make([]string, len(s.state.Folders))
	copy(out, s.state.Folders)
	return out, name, nil
}

// DeleteFolder removes a custom folder and moves any bookmarks inside it back to Inbox.
func (s *Store) DeleteFolder(name string) ([]string, UserState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if strings.EqualFold(strings.TrimSpace(name), DefaultFolder) {
		return nil, s.cloneStateLocked(), errors.New("cannot delete default Inbox folder")
	}

	foundIdx := -1
	var matchedName string
	for i, f := range s.state.Folders {
		if strings.EqualFold(f, name) {
			foundIdx = i
			matchedName = f
			break
		}
	}
	if foundIdx < 0 {
		return nil, s.cloneStateLocked(), errors.New("folder not found")
	}

	s.state.Folders = append(s.state.Folders[:foundIdx], s.state.Folders[foundIdx+1:]...)
	for i := range s.state.Bookmarks {
		if strings.EqualFold(s.state.Bookmarks[i].Folder, matchedName) {
			s.state.Bookmarks[i].Folder = DefaultFolder
			_ = s.syncBookmarkOutputFileLocked(&s.state.Bookmarks[i])
		}
	}
	_ = os.Remove(filepath.Join(s.dataDir, "library", matchedName))
	_ = s.saveLocked()

	out := make([]string, len(s.state.Folders))
	copy(out, s.state.Folders)
	return out, s.cloneStateLocked(), nil
}

// MoveBookmarkToFolder reassigns a bookmark to a folder and relocates its Markdown output file.
func (s *Store) MoveBookmarkToFolder(bookmarkID, rawFolder string) (*Bookmark, UserState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	targetFolder := sanitizeFolderName(rawFolder)
	s.ensureFolderExistsLocked(targetFolder)

	for i := range s.state.Bookmarks {
		bm := &s.state.Bookmarks[i]
		if bm.ID == bookmarkID {
			bm.Folder = targetFolder
			_ = s.syncBookmarkOutputFileLocked(bm)
			_ = s.saveLocked()
			cp := *bm
			return &cp, s.cloneStateLocked(), nil
		}
	}
	return nil, s.cloneStateLocked(), errors.New("bookmark not found")
}

// UpdateBookmarkTags adds/replaces custom user tags or re-rolls the playful useless tag.
func (s *Store) UpdateBookmarkTags(bookmarkID string, addTag, removeTag string, rerollUseless bool) (*Bookmark, UserState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.state.Bookmarks {
		bm := &s.state.Bookmarks[i]
		if bm.ID != bookmarkID {
			continue
		}

		if rerollUseless {
			// Pick the next useless tag in the pool
			nextIdx := 0
			for idx, t := range UselessTagPool {
				if t == bm.UselessTag {
					nextIdx = (idx + 1) % len(UselessTagPool)
					break
				}
			}
			oldUseless := bm.UselessTag
			bm.UselessTag = UselessTagPool[nextIdx]
			var kept []string
			for _, t := range bm.Tags {
				if t != oldUseless {
					kept = append(kept, t)
				}
			}
			bm.Tags = composeBookmarkTags(bm.SourceType, bm.UselessTag, kept)
		}

		if addTag != "" {
			bm.Tags = composeBookmarkTags(bm.SourceType, bm.UselessTag, append(bm.Tags, addTag))
		}

		if removeTag != "" {
			rem := normalizeTag(removeTag)
			// Source tag and current useless tag stay protected; custom tags can be removed
			if rem != bm.SourceType && rem != bm.UselessTag {
				var kept []string
				for _, t := range bm.Tags {
					if t != rem {
						kept = append(kept, t)
					}
				}
				bm.Tags = composeBookmarkTags(bm.SourceType, bm.UselessTag, kept)
			}
		}

		_ = s.syncBookmarkOutputFileLocked(bm)
		_ = s.saveLocked()
		cp := *bm
		return &cp, s.cloneStateLocked(), nil
	}
	return nil, s.cloneStateLocked(), errors.New("bookmark not found")
}

// InspectImageArtifact marks an image inside a checkpoint as visually inspected,
// stores an optional observation note, awards +25 XP, unlocks visual badges, and updates the output file.
func (s *Store) InspectImageArtifact(bookmarkID string, checkpointIdx int, imageID, note string) (*Bookmark, UserState, []Badge, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.state.Bookmarks {
		bm := &s.state.Bookmarks[i]
		if bm.ID != bookmarkID {
			continue
		}
		if checkpointIdx < 0 || checkpointIdx >= len(bm.Checkpoints) {
			return nil, s.cloneStateLocked(), nil, false, fmt.Errorf("checkpoint index %d out of range", checkpointIdx)
		}
		cp := &bm.Checkpoints[checkpointIdx]
		for ii := range cp.Images {
			img := &cp.Images[ii]
			if img.ID != imageID {
				continue
			}

			wasInspected := img.Inspected
			img.Inspected = true
			if trimmed := strings.TrimSpace(note); trimmed != "" {
				img.Note = trimmed
			}
			recomputeBookmarkProgress(bm)

			var newBadges []Badge
			if !wasInspected {
				s.state.Gamelogy.XP += 25
				s.state.Gamelogy.ImagesInspected++
				if b := grantBadgeLocked(&s.state.Gamelogy, "visual-archivist", "Visual Archivist", "🖼️", "Inspected and claimed your first image artifact"); b != nil {
					newBadges = append(newBadges, *b)
				}
				if s.state.Gamelogy.ImagesInspected >= 3 {
					if b := grantBadgeLocked(&s.state.Gamelogy, "eagle-eye", "Eagle Eye", "👁️", "Inspected 3+ visual artifacts across posts"); b != nil {
						newBadges = append(newBadges, *b)
					}
				}
				recalcGamelogyLocked(&s.state.Gamelogy, s.state.AccuracyStreak)
			}

			_ = s.syncBookmarkOutputFileLocked(bm)
			_ = s.saveLocked()
			copyBM := *bm
			return &copyBM, s.cloneStateLocked(), newBadges, !wasInspected, nil
		}
		return nil, s.cloneStateLocked(), nil, false, errors.New("image artifact not found")
	}
	return nil, s.cloneStateLocked(), nil, false, errors.New("bookmark not found")
}

// GetFileTree builds a VS Code-style folder -> written Markdown file tree.
func (s *Store) GetFileTree() []FolderTreeNode {
	s.mu.RLock()
	defer s.mu.RUnlock()

	folders := s.state.Folders
	if len(folders) == 0 {
		folders = []string{DefaultFolder}
	}

	byFolder := make(map[string][]FileTreeNode, len(folders))
	for _, f := range folders {
		byFolder[f] = make([]FileTreeNode, 0)
	}

	for _, bm := range s.state.Bookmarks {
		folder := bm.Folder
		if folder == "" {
			folder = DefaultFolder
		}
		relPath := bm.OutputPath
		if relPath == "" {
			relPath = filepath.ToSlash(filepath.Join(folder, slugifyFilename(bm.Title, bm.ID)))
		}
		fullPath := filepath.Join(s.dataDir, "library", filepath.FromSlash(relPath))
		var size int64
		var modTime int64 = bm.CreatedAt
		if info, err := os.Stat(fullPath); err == nil {
			size = info.Size()
			modTime = info.ModTime().Unix()
		}

		byFolder[folder] = append(byFolder[folder], FileTreeNode{
			BookmarkID:      bm.ID,
			Name:            filepath.Base(relPath),
			Path:            "library/" + relPath,
			Title:           bm.Title,
			SourceType:      bm.SourceType,
			ProgressPercent: bm.ProgressPercent,
			SizeBytes:       size,
			UpdatedAt:       modTime,
		})
	}

	tree := make([]FolderTreeNode, 0, len(folders))
	seen := make(map[string]bool)
	for _, f := range folders {
		seen[f] = true
		tree = append(tree, FolderTreeNode{Name: f, Files: byFolder[f]})
	}
	// Include any orphan folder names referenced by bookmarks
	for f, files := range byFolder {
		if !seen[f] {
			tree = append(tree, FolderTreeNode{Name: f, Files: files})
		}
	}
	return tree
}

// ReadOutputFile returns the written Markdown output file content for a bookmark.
func (s *Store) ReadOutputFile(bookmarkID string) (string, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.state.Bookmarks {
		bm := &s.state.Bookmarks[i]
		if bm.ID != bookmarkID {
			continue
		}
		if err := s.syncBookmarkOutputFileLocked(bm); err != nil {
			return "", "", err
		}
		fullPath := filepath.Join(s.dataDir, "library", filepath.FromSlash(bm.OutputPath))
		raw, err := os.ReadFile(fullPath)
		if err != nil {
			return "", "", err
		}
		return "library/" + bm.OutputPath, string(raw), nil
	}
	return "", "", errors.New("bookmark not found")
}

func (s *Store) syncBookmarkOutputFileLocked(bm *Bookmark) error {
	if s.dataDir == "" {
		return nil
	}
	folder := sanitizeFolderName(bm.Folder)
	bm.Folder = folder
	fileName := slugifyFilename(bm.Title, bm.ID)
	relPath := filepath.ToSlash(filepath.Join(folder, fileName))

	// If moved from another folder/name, clean up the old output file
	if bm.OutputPath != "" && bm.OutputPath != relPath {
		s.removeBookmarkOutputFileLocked(bm.OutputPath)
	}
	bm.OutputPath = relPath

	fullPath := filepath.Join(s.dataDir, "library", filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return err
	}

	content := renderBookmarkMarkdown(bm)
	return writeFileAtomic(fullPath, []byte(content), 0644)
}

func (s *Store) removeBookmarkOutputFileLocked(relPath string) {
	if s.dataDir == "" || relPath == "" {
		return
	}
	fullPath := filepath.Join(s.dataDir, "library", filepath.FromSlash(relPath))
	_ = os.Remove(fullPath)
}

func renderBookmarkMarkdown(bm *Bookmark) string {
	var sb strings.Builder
	sb.WriteString("---\n")
	sb.WriteString(fmt.Sprintf("title: %q\n", bm.Title))
	sb.WriteString(fmt.Sprintf("url: %q\n", bm.URL))
	sb.WriteString(fmt.Sprintf("source: %s\n", bm.SourceType))
	sb.WriteString(fmt.Sprintf("folder: %q\n", bm.Folder))
	sb.WriteString(fmt.Sprintf("tags: [%s]\n", strings.Join(bm.Tags, ", ")))
	sb.WriteString(fmt.Sprintf("useless_tag: %s\n", bm.UselessTag))
	sb.WriteString(fmt.Sprintf("depth: %d\n", bm.Depth))
	sb.WriteString(fmt.Sprintf("progress: %d%%\n", bm.ProgressPercent))
	sb.WriteString(fmt.Sprintf("checkpoints: %d/%d\n", bm.CompletedCount, len(bm.Checkpoints)))
	sb.WriteString(fmt.Sprintf("stars: %d/%d\n", bm.TotalStars, bm.MaxStars))
	sb.WriteString(fmt.Sprintf("images_inspected: %d/%d\n", bm.InspectedImages, bm.TotalImages))
	sb.WriteString(fmt.Sprintf("updated_at: %s\n", time.Now().UTC().Format(time.RFC3339)))
	sb.WriteString("---\n\n")

	sb.WriteString(fmt.Sprintf("# %s\n\n", bm.Title))
	sb.WriteString(fmt.Sprintf("> Source: %s (`%s`) | Folder: `%s` | Tags: `%s`\n\n", bm.URL, bm.SourceType, bm.Folder, strings.Join(bm.Tags, "`, `")))

	for _, cp := range bm.Checkpoints {
		mark := " "
		if cp.Completed {
			mark = "x"
		}
		stars := ""
		if cp.Stars > 0 {
			stars = " " + strings.Repeat("★", cp.Stars)
		}
		perf := ""
		if cp.BestWPM > 0 {
			perf = fmt.Sprintf(" (%.1f WPM · %.0f%%)", cp.BestWPM, cp.BestAcc)
		}
		sb.WriteString(fmt.Sprintf("## [%s] %s%s%s\n\n", mark, cp.Title, stars, perf))
		sb.WriteString(cp.Text)
		sb.WriteString("\n\n")

		if len(cp.Images) > 0 {
			sb.WriteString("### Visual Artifacts\n\n")
			for _, im := range cp.Images {
				imMark := " "
				if im.Inspected {
					imMark = "x"
				}
				line := fmt.Sprintf("- [%s] ![%s](%s)", imMark, im.Alt, im.URL)
				if im.Note != "" {
					line += fmt.Sprintf(" — Note: %s", im.Note)
				}
				sb.WriteString(line + "\n")
			}
			sb.WriteString("\n")
		}

		if len(cp.RabbitHoles) > 0 {
			sb.WriteString("### Rabbit Holes\n\n")
			for _, rh := range cp.RabbitHoles {
				rhMark := " "
				if rh.Visited {
					rhMark = "x"
				} else if rh.Discovered {
					rhMark = "~"
				}
				sb.WriteString(fmt.Sprintf("- [%s] [%s](%s)\n", rhMark, rh.Label, rh.URL))
			}
			sb.WriteString("\n")
		}
	}

	return sb.String()
}
