package store

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"time"

	"kaiboard/internal/scraper"
)

// Badge represents an unlocked gamelogy achievement.
type Badge struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	UnlockedAt  int64  `json:"unlockedAt"`
}

// GamelogyProfile holds XP, explorer rank, combo multiplier, and earned achievements.
type GamelogyProfile struct {
	XP                    int     `json:"xp"`
	Level                 int     `json:"level"`
	LevelXP               int     `json:"levelXp"`
	NextLevelXP           int     `json:"nextLevelXp"`
	LevelProgress         float64 `json:"levelProgress"`
	RankTitle             string  `json:"rankTitle"`
	ComboMultiplier       int     `json:"comboMultiplier"`
	CheckpointsCleared    int     `json:"checkpointsCleared"`
	RabbitHolesDiscovered int     `json:"rabbitHolesDiscovered"`
	RabbitHolesDived      int     `json:"rabbitHolesDived"`
	ImagesInspected       int     `json:"imagesInspected"`
	MaxDepthReached       int     `json:"maxDepthReached"`
	Badges                []Badge `json:"badges"`
}

// Bookmark represents a scraped web article, X post, or PDF transformed into a playable Checkpoint Quest.
type Bookmark struct {
	ID               string               `json:"id"`
	URL              string               `json:"url"`
	Host             string               `json:"host"`
	SourceType       string               `json:"sourceType"` // "web", "x", "pdf"
	Folder           string               `json:"folder"`
	OutputPath       string               `json:"outputPath"`
	Tags             []string             `json:"tags"`
	UselessTag       string               `json:"uselessTag"`
	Title            string               `json:"title"`
	Description      string               `json:"description"`
	CreatedAt        int64                `json:"createdAt"`
	Depth            int                  `json:"depth"`
	ParentID         string               `json:"parentId,omitempty"`
	ParentLabel      string               `json:"parentLabel,omitempty"`
	ActiveCheckpoint int                  `json:"activeCheckpoint"`
	Checkpoints      []scraper.Checkpoint `json:"checkpoints"`
	TotalWords       int                  `json:"totalWords"`
	TotalLinks       int                  `json:"totalLinks"`
	DiscoveredLinks  int                  `json:"discoveredLinks"`
	TotalImages      int                  `json:"totalImages"`
	InspectedImages  int                  `json:"inspectedImages"`
	CompletedCount   int                  `json:"completedCount"`
	ProgressPercent  int                  `json:"progressPercent"`
	TotalStars       int                  `json:"totalStars"`
	MaxStars         int                  `json:"maxStars"`
}

func recomputeBookmarkProgress(bm *Bookmark) {
	completed := 0
	totalStars := 0
	discovered := 0
	totalLinks := 0
	totalImages := 0
	inspectedImages := 0
	for _, cp := range bm.Checkpoints {
		if cp.Completed {
			completed++
		}
		totalStars += cp.Stars
		totalLinks += len(cp.RabbitHoles)
		for _, rh := range cp.RabbitHoles {
			if rh.Discovered {
				discovered++
			}
		}
		totalImages += len(cp.Images)
		for _, im := range cp.Images {
			if im.Inspected {
				inspectedImages++
			}
		}
	}
	bm.CompletedCount = completed
	bm.TotalStars = totalStars
	bm.MaxStars = len(bm.Checkpoints) * 3
	bm.TotalLinks = totalLinks
	bm.DiscoveredLinks = discovered
	bm.TotalImages = totalImages
	bm.InspectedImages = inspectedImages
	if len(bm.Checkpoints) > 0 {
		bm.ProgressPercent = int(math.Round(float64(completed) / float64(len(bm.Checkpoints)) * 100))
	} else {
		bm.ProgressPercent = 0
	}
}

// BreadcrumbNode traces the Rabbit Hole exploration path back to the root bookmark.
type BreadcrumbNode struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Depth int    `json:"depth"`
}

// CheckpointCompletionSummary is returned when a user clears a checkpoint stage.
type CheckpointCompletionSummary struct {
	BookmarkID             string  `json:"bookmarkId"`
	CheckpointID           string  `json:"checkpointId"`
	CheckpointTitle        string  `json:"checkpointTitle"`
	Stars                  int     `json:"stars"`
	XPEarned               int     `json:"xpEarned"`
	ComboMultiplier        int     `json:"comboMultiplier"`
	LeveledUp              bool    `json:"leveledUp"`
	NewLevel               int     `json:"newLevel"`
	NewRankTitle           string  `json:"newRankTitle"`
	NextCheckpointIndex    int     `json:"nextCheckpointIndex"`
	QuestCompleted         bool    `json:"questCompleted"`
	NewlyUnlockedBadges    []Badge `json:"newlyUnlockedBadges"`
	DiscoveredRabbitHoles  int     `json:"discoveredRabbitHoles"`
}

const xpPerLevel = 300

func defaultGamelogyProfile() GamelogyProfile {
	g := GamelogyProfile{
		XP:              0,
		Level:           1,
		LevelXP:         0,
		NextLevelXP:     xpPerLevel,
		LevelProgress:   0,
		RankTitle:       rankForLevel(1),
		ComboMultiplier: 1,
		Badges:          make([]Badge, 0),
	}
	return g
}

func comboForStreak(streak int) int {
	switch {
	case streak >= 50:
		return 4
	case streak >= 25:
		return 3
	case streak >= 10:
		return 2
	default:
		return 1
	}
}

func rankForLevel(level int) string {
	switch {
	case level <= 1:
		return "Novice Scribe"
	case level == 2:
		return "Key Walker"
	case level == 3:
		return "Checkpoint Runner"
	case level == 4:
		return "Lore Seeker"
	case level == 5:
		return "Rabbit Hole Diver"
	default:
		return "Keyboard Architect"
	}
}

func recalcGamelogyLocked(g *GamelogyProfile, streak int) bool {
	if g.Badges == nil {
		g.Badges = make([]Badge, 0)
	}
	prevLevel := g.Level
	if prevLevel < 1 {
		prevLevel = 1
	}
	g.Level = 1 + g.XP/xpPerLevel
	g.LevelXP = g.XP % xpPerLevel
	g.NextLevelXP = xpPerLevel
	g.LevelProgress = math.Round((float64(g.LevelXP)/float64(xpPerLevel))*1000) / 10
	g.RankTitle = rankForLevel(g.Level)
	g.ComboMultiplier = comboForStreak(streak)
	return g.Level > prevLevel
}

func grantBadgeLocked(g *GamelogyProfile, id, name, icon, desc string) *Badge {
	for _, b := range g.Badges {
		if b.ID == id {
			return nil
		}
	}
	badge := Badge{
		ID:          id,
		Name:        name,
		Icon:        icon,
		Description: desc,
		UnlockedAt:  time.Now().Unix(),
	}
	g.Badges = append(g.Badges, badge)
	return &badge
}

func bookmarkHash(rawURL string) string {
	sum := sha1.Sum([]byte(rawURL))
	return "bm-" + hex.EncodeToString(sum[:6])
}

// SaveBookmarkOptions configures how a newly scraped bookmark is stored.
type SaveBookmarkOptions struct {
	ParentID     string
	ParentLabel  string
	RabbitHoleID string
	Folder       string
	CustomTags   []string
	Activate     bool
}

// SaveBookmark stores a scraped article as a Bookmark Quest (or returns the existing one)
// and activates it immediately.
func (s *Store) SaveBookmark(article *scraper.ScrapedArticle, parentID, parentLabel, rabbitHoleID string) (*Bookmark, UserState, []Badge) {
	return s.SaveBookmarkWithOptions(article, SaveBookmarkOptions{
		ParentID:     parentID,
		ParentLabel:  parentLabel,
		RabbitHoleID: rabbitHoleID,
		Activate:     true,
	})
}

// SaveBookmarkWithOptions stores a scraped article as a Bookmark Quest with folder, tags, and queue control.
func (s *Store) SaveBookmarkWithOptions(article *scraper.ScrapedArticle, opts SaveBookmarkOptions) (*Bookmark, UserState, []Badge) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := bookmarkHash(article.URL)
	var newBadges []Badge

	sourceType := article.SourceType
	if sourceType == "" {
		sourceType = scraper.DetectSourceType(article.URL)
	}

	targetFolder := sanitizeFolderName(opts.Folder)
	depth := 0
	if opts.ParentID != "" {
		for i := range s.state.Bookmarks {
			if s.state.Bookmarks[i].ID == opts.ParentID {
				depth = s.state.Bookmarks[i].Depth + 1
				// Inherit parent folder when diving if no explicit folder was specified
				if opts.Folder == "" && s.state.Bookmarks[i].Folder != "" {
					targetFolder = s.state.Bookmarks[i].Folder
				}
				// Mark rabbit hole as visited on parent checkpoint
				for ci := range s.state.Bookmarks[i].Checkpoints {
					for ri := range s.state.Bookmarks[i].Checkpoints[ci].RabbitHoles {
						rh := &s.state.Bookmarks[i].Checkpoints[ci].RabbitHoles[ri]
						if (opts.RabbitHoleID != "" && rh.ID == opts.RabbitHoleID) || rh.URL == article.URL {
							rh.Discovered = true
							rh.Visited = true
						}
					}
				}
				recomputeBookmarkProgress(&s.state.Bookmarks[i])
				_ = s.syncBookmarkOutputFileLocked(&s.state.Bookmarks[i])
				break
			}
		}

		// Explorer XP reward for diving into a Rabbit Hole
		s.state.Gamelogy.XP += 50
		s.state.Gamelogy.RabbitHolesDived++
		if depth > s.state.Gamelogy.MaxDepthReached {
			s.state.Gamelogy.MaxDepthReached = depth
		}
		if b := grantBadgeLocked(&s.state.Gamelogy, "down-the-rabbit-hole", "Down the Rabbit Hole", "🐇", "Dived into your first linked source"); b != nil {
			newBadges = append(newBadges, *b)
		}
		if depth >= 2 {
			if b := grantBadgeLocked(&s.state.Gamelogy, "deep-explorer", "Deep Explorer", "🧭", "Reached Rabbit Hole Depth 2"); b != nil {
				newBadges = append(newBadges, *b)
			}
		}
		recalcGamelogyLocked(&s.state.Gamelogy, s.state.AccuracyStreak)
	}

	s.ensureFolderExistsLocked(targetFolder)

	// If bookmark already exists, preserve progress and optionally activate
	for i := range s.state.Bookmarks {
		if s.state.Bookmarks[i].ID == id {
			bm := &s.state.Bookmarks[i]
			if opts.ParentID != "" && bm.ParentID == "" {
				bm.ParentID = opts.ParentID
				bm.ParentLabel = opts.ParentLabel
				bm.Depth = depth
			}
			if opts.Folder != "" && bm.Folder != targetFolder {
				bm.Folder = targetFolder
			}
			if len(opts.CustomTags) > 0 {
				bm.Tags = composeBookmarkTags(bm.SourceType, bm.UselessTag, append(bm.Tags, opts.CustomTags...))
			}
			recomputeBookmarkProgress(bm)
			_ = s.syncBookmarkOutputFileLocked(bm)
			if opts.Activate || s.state.ActiveBookmarkID == "" {
				s.state.ActiveBookmarkID = id
			}
			_ = s.saveLocked()
			cp := *bm
			return &cp, s.cloneStateLocked(), newBadges
		}
	}

	uselessTag := pickUselessTag(article.URL, 0)
	tags := composeBookmarkTags(sourceType, uselessTag, opts.CustomTags)

	bm := Bookmark{
		ID:               id,
		URL:              article.URL,
		Host:             article.Host,
		SourceType:       sourceType,
		Folder:           targetFolder,
		Tags:             tags,
		UselessTag:       uselessTag,
		Title:            article.Title,
		Description:      article.Description,
		CreatedAt:        time.Now().Unix(),
		Depth:            depth,
		ParentID:         opts.ParentID,
		ParentLabel:      opts.ParentLabel,
		ActiveCheckpoint: 0,
		Checkpoints:      article.Checkpoints,
		TotalWords:       article.TotalWords,
		TotalLinks:       article.TotalLinks,
	}
	recomputeBookmarkProgress(&bm)
	_ = s.syncBookmarkOutputFileLocked(&bm)

	// Prepend newest bookmark so it appears at top
	s.state.Bookmarks = append([]Bookmark{bm}, s.state.Bookmarks...)
	if opts.Activate || s.state.ActiveBookmarkID == "" {
		s.state.ActiveBookmarkID = id
	}
	_ = s.saveLocked()

	return &bm, s.cloneStateLocked(), newBadges
}

// ListBookmarks returns all stored Bookmark Quests.
func (s *Store) ListBookmarks() []Bookmark {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Bookmark, len(s.state.Bookmarks))
	copy(out, s.state.Bookmarks)
	return out
}

// GetBookmark retrieves a bookmark by ID along with its Rabbit Hole breadcrumb trail.
func (s *Store) GetBookmark(id string) (*Bookmark, []BreadcrumbNode, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var target *Bookmark
	byID := make(map[string]Bookmark, len(s.state.Bookmarks))
	for _, b := range s.state.Bookmarks {
		byID[b.ID] = b
		if b.ID == id {
			cp := b
			target = &cp
		}
	}
	if target == nil {
		return nil, nil, false
	}

	// Build breadcrumb trail from root down to target
	var trail []BreadcrumbNode
	seen := make(map[string]bool)
	cur := *target
	for !seen[cur.ID] {
		seen[cur.ID] = true
		trail = append([]BreadcrumbNode{{ID: cur.ID, Title: cur.Title, Depth: cur.Depth}}, trail...)
		if cur.ParentID == "" {
			break
		}
		parent, ok := byID[cur.ParentID]
		if !ok {
			break
		}
		cur = parent
	}

	return target, trail, true
}

// DeleteBookmark removes a bookmark by ID.
func (s *Store) DeleteBookmark(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, b := range s.state.Bookmarks {
		if b.ID == id {
			s.removeBookmarkOutputFileLocked(b.OutputPath)
			s.state.Bookmarks = append(s.state.Bookmarks[:i], s.state.Bookmarks[i+1:]...)
			if s.state.ActiveBookmarkID == id {
				s.state.ActiveBookmarkID = ""
				if len(s.state.Bookmarks) > 0 {
					s.state.ActiveBookmarkID = s.state.Bookmarks[0].ID
				}
			}
			_ = s.saveLocked()
			return true
		}
	}
	return false
}

// SelectCheckpoint sets the active checkpoint stage for a bookmark.
func (s *Store) SelectCheckpoint(bookmarkID string, index int) (*Bookmark, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.state.Bookmarks {
		if s.state.Bookmarks[i].ID == bookmarkID {
			if index < 0 || index >= len(s.state.Bookmarks[i].Checkpoints) {
				return nil, fmt.Errorf("checkpoint index %d out of range", index)
			}
			s.state.Bookmarks[i].ActiveCheckpoint = index
			s.state.ActiveBookmarkID = bookmarkID
			_ = s.saveLocked()
			cp := s.state.Bookmarks[i]
			return &cp, nil
		}
	}
	return nil, errors.New("bookmark not found")
}

// DiscoverRabbitHole marks an inline rabbit hole as discovered when the typing cursor crosses its anchor.
func (s *Store) DiscoverRabbitHole(bookmarkID string, checkpointIdx int, rabbitHoleID string) (*Bookmark, UserState, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.state.Bookmarks {
		bm := &s.state.Bookmarks[i]
		if bm.ID != bookmarkID {
			continue
		}
		if checkpointIdx < 0 || checkpointIdx >= len(bm.Checkpoints) {
			return nil, s.cloneStateLocked(), false, fmt.Errorf("checkpoint index %d out of range", checkpointIdx)
		}
		cp := &bm.Checkpoints[checkpointIdx]
		for ri := range cp.RabbitHoles {
			if cp.RabbitHoles[ri].ID == rabbitHoleID {
				if cp.RabbitHoles[ri].Discovered {
					copyBM := *bm
					return &copyBM, s.cloneStateLocked(), false, nil
				}
				cp.RabbitHoles[ri].Discovered = true
				recomputeBookmarkProgress(bm)
				s.state.Gamelogy.XP += 15
				s.state.Gamelogy.RabbitHolesDiscovered++
				recalcGamelogyLocked(&s.state.Gamelogy, s.state.AccuracyStreak)
				_ = s.syncBookmarkOutputFileLocked(bm)
				_ = s.saveLocked()
				copyBM := *bm
				return &copyBM, s.cloneStateLocked(), true, nil
			}
		}
		return nil, s.cloneStateLocked(), false, errors.New("rabbit hole not found")
	}
	return nil, s.cloneStateLocked(), false, errors.New("bookmark not found")
}

// CompleteCheckpoint awards gamelogy stars, XP, badges, and advances the active checkpoint.
func (s *Store) CompleteCheckpoint(bookmarkID string, checkpointIdx int, speedWPM, accuracy float64, errorsCount int, durationSecs float64) (*CheckpointCompletionSummary, *Bookmark, UserState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.state.Bookmarks {
		bm := &s.state.Bookmarks[i]
		if bm.ID != bookmarkID {
			continue
		}
		if checkpointIdx < 0 || checkpointIdx >= len(bm.Checkpoints) {
			return nil, nil, s.cloneStateLocked(), fmt.Errorf("checkpoint index %d out of range", checkpointIdx)
		}

		cp := &bm.Checkpoints[checkpointIdx]
		wasCompleted := cp.Completed

		// Gamelogy 1..3 Star rating
		stars := 1
		if (accuracy >= 96.0 && speedWPM >= 35.0) || errorsCount == 0 {
			stars = 3
		} else if accuracy >= 90.0 {
			stars = 2
		}

		cp.Completed = true
		if speedWPM > cp.BestWPM {
			cp.BestWPM = speedWPM
		}
		if accuracy > cp.BestAcc {
			cp.BestAcc = accuracy
		}
		if stars > cp.Stars {
			cp.Stars = stars
		}

		// Discover any remaining rabbit holes in this checkpoint upon clearing it
		newlyDiscovered := 0
		for ri := range cp.RabbitHoles {
			if !cp.RabbitHoles[ri].Discovered {
				cp.RabbitHoles[ri].Discovered = true
				newlyDiscovered++
				s.state.Gamelogy.RabbitHolesDiscovered++
			}
		}

		// Recompute bookmark totals & progress percentage
		recomputeBookmarkProgress(bm)

		// Calculate XP with combo multiplier and star bonus
		combo := s.state.Gamelogy.ComboMultiplier
		if combo < 1 {
			combo = 1
		}
		xpEarned := cp.XPReward*combo + stars*20 + newlyDiscovered*15
		if wasCompleted {
			// Replay awards 50% XP to encourage progression while still rewarding mastery
			xpEarned = xpEarned / 2
		}
		s.state.Gamelogy.XP += xpEarned
		if !wasCompleted {
			s.state.Gamelogy.CheckpointsCleared++
		}

		var newBadges []Badge
		if b := grantBadgeLocked(&s.state.Gamelogy, "first-bonfire", "First Bonfire Lit", "🔥", "Cleared your first article checkpoint"); b != nil {
			newBadges = append(newBadges, *b)
		}
		if accuracy >= 98.0 {
			if b := grantBadgeLocked(&s.state.Gamelogy, "sharpshooter", "Sharpshooter", "🎯", "Cleared a checkpoint with 98%+ accuracy"); b != nil {
				newBadges = append(newBadges, *b)
			}
		}
		if speedWPM >= 60.0 {
			if b := grantBadgeLocked(&s.state.Gamelogy, "speed-demon", "Velocity Surge", "⚡", "Reached 60+ WPM on a checkpoint"); b != nil {
				newBadges = append(newBadges, *b)
			}
		}
		questCompleted := bm.CompletedCount == len(bm.Checkpoints)
		if questCompleted {
			if b := grantBadgeLocked(&s.state.Gamelogy, "quest-complete", "Lore Master", "🏆", "Cleared every checkpoint in an article"); b != nil {
				newBadges = append(newBadges, *b)
			}
		}

		leveledUp := recalcGamelogyLocked(&s.state.Gamelogy, s.state.AccuracyStreak)

		// Advance active checkpoint to next stage if not at the end
		nextIdx := checkpointIdx
		if checkpointIdx+1 < len(bm.Checkpoints) {
			nextIdx = checkpointIdx + 1
			bm.ActiveCheckpoint = nextIdx
		}

		// Update shared Keybr typing metrics & daily goal
		score := int(math.Max(0, math.Round(speedWPM*(accuracy/100)*8)))
		s.state.LastSpeed = speedWPM
		s.state.LastAccuracy = accuracy
		s.state.LastScore = score
		s.state.DailyPracticedSeconds += int(math.Max(1, math.Round(durationSecs)))
		if s.state.DailyGoalMinutes > 0 {
			totalGoalSecs := s.state.DailyGoalMinutes * 60
			s.state.DailyGoalProgress = math.Min(100, float64(s.state.DailyPracticedSeconds)/float64(totalGoalSecs)*100)
		}
		s.recalculateDeltasLocked()

		_ = s.syncBookmarkOutputFileLocked(bm)
		_ = s.saveLocked()

		summary := &CheckpointCompletionSummary{
			BookmarkID:            bm.ID,
			CheckpointID:          cp.ID,
			CheckpointTitle:       cp.Title,
			Stars:                 stars,
			XPEarned:              xpEarned,
			ComboMultiplier:       combo,
			LeveledUp:             leveledUp,
			NewLevel:              s.state.Gamelogy.Level,
			NewRankTitle:          s.state.Gamelogy.RankTitle,
			NextCheckpointIndex:   nextIdx,
			QuestCompleted:        questCompleted,
			NewlyUnlockedBadges:   newBadges,
			DiscoveredRabbitHoles: newlyDiscovered,
		}
		copyBM := *bm
		return summary, &copyBM, s.cloneStateLocked(), nil
	}

	return nil, nil, s.cloneStateLocked(), errors.New("bookmark not found")
}
