package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"kaiboard/internal/generator"
	"kaiboard/internal/scraper"
)

// KeyMetric tracks performance for an individual character.
type KeyMetric struct {
	Key         string  `json:"key"`
	Hits        int     `json:"hits"`
	Misses      int     `json:"misses"`
	TotalTimeMs int64   `json:"totalTimeMs"`
	AvgSpeedWPM float64 `json:"avgSpeedWpm"`
	Calibrated  bool    `json:"calibrated"`
}

// LessonResult records the summary of a single practice session.
type LessonResult struct {
	Timestamp      int64              `json:"timestamp"`
	SpeedWPM       float64            `json:"speedWpm"`
	Accuracy       float64            `json:"accuracy"`
	Score          int                `json:"score"`
	Errors         int                `json:"errors"`
	TotalKeys      int                `json:"totalKeys"`
	DurationSecs   float64            `json:"durationSecs"`
	TargetKey      string             `json:"targetKey"`
	KeyBreakdown   map[string]int     `json:"keyBreakdown,omitempty"`
}

// UserState encapsulates all progress, unlocks, and live metrics.
type UserState struct {
	UnlockedKeys          []string              `json:"unlockedKeys"`
	CurrentKey            string                `json:"currentKey"`
	CurrentKeyCalibrated  bool                  `json:"currentKeyCalibrated"`
	CalibrationMessage    string                `json:"calibrationMessage"`
	LastSpeed             float64               `json:"lastSpeed"`
	AvgSpeed              float64               `json:"avgSpeed"`
	SpeedDelta            float64               `json:"speedDelta"`
	LastAccuracy          float64               `json:"lastAccuracy"`
	AvgAccuracy           float64               `json:"avgAccuracy"`
	AccuracyDelta         float64               `json:"accuracyDelta"`
	LastScore             int                   `json:"lastScore"`
	AvgScore              int                   `json:"avgScore"`
	ScoreDelta            int                   `json:"scoreDelta"`
	AccuracyStreak        int                   `json:"accuracyStreak"`
	BestStreak            int                   `json:"bestStreak"`
	DailyGoalMinutes      int                   `json:"dailyGoalMinutes"`
	DailyPracticedSeconds int                   `json:"dailyPracticedSeconds"`
	DailyGoalProgress     float64               `json:"dailyGoalProgress"`
	TotalLessonsCompleted int                   `json:"totalLessonsCompleted"`
	KeyMetrics            map[string]*KeyMetric `json:"keyMetrics"`
	RecentLessons         []LessonResult        `json:"recentLessons"`
	Gamelogy              GamelogyProfile       `json:"gamelogy"`
	Folders               []string              `json:"folders"`
	Bookmarks             []Bookmark            `json:"bookmarks"`
	ActiveBookmarkID      string                `json:"activeBookmarkId"`
}

// Store provides thread-safe access to persistent user practice state.
type Store struct {
	mu       sync.RWMutex
	dataDir  string
	filePath string
	state    UserState
}

// NewStore initializes a new Store and loads state from disk.
func NewStore(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data dir: %w", err)
	}

	filePath := filepath.Join(dataDir, "state.json")
	s := &Store{
		dataDir:  dataDir,
		filePath: filePath,
		state:    defaultState(),
	}

	if _, err := snapshotState(dataDir, filePath, time.Now()); err != nil {
		return nil, fmt.Errorf("failed to snapshot existing state: %w", err)
	}

	if err := s.load(); err != nil && !os.IsNotExist(err) {
		// Never fall back to a default state here: the next save would overwrite the
		// user's real data. Refuse to start so the file can be inspected/restored.
		return nil, fmt.Errorf("failed to load %s (snapshot kept in %s/): %w", filePath, SnapshotsDir, err)
	}

	s.recalculateDeltasLocked()
	return s, nil
}

func defaultState() UserState {
	// Keybr default: starts with 6 keys: E, N, I, A, R, L
	initialUnlocked := []string{"E", "N", "I", "A", "R", "L"}
	metrics := make(map[string]*KeyMetric)

	for _, k := range generator.KeyUnlockOrder {
		metrics[k] = &KeyMetric{
			Key:        k,
			Calibrated: false,
		}
	}

	return UserState{
		UnlockedKeys:          initialUnlocked,
		CurrentKey:            "E",
		CurrentKeyCalibrated:  false,
		CalibrationMessage:    "Not calibrated, need more samples.",
		LastSpeed:             0.0,
		AvgSpeed:              0.0,
		SpeedDelta:            0.0,
		LastAccuracy:          0.0,
		AvgAccuracy:           0.0,
		AccuracyDelta:         0.0,
		LastScore:             0,
		AvgScore:              0,
		ScoreDelta:            0,
		AccuracyStreak:        0,
		BestStreak:            0,
		DailyGoalMinutes:      30,
		DailyPracticedSeconds: 0,
		DailyGoalProgress:     0.0,
		TotalLessonsCompleted: 0,
		KeyMetrics:            metrics,
		RecentLessons:         make([]LessonResult, 0),
		Gamelogy:              defaultGamelogyProfile(),
		Folders:               []string{DefaultFolder},
		Bookmarks:             make([]Bookmark, 0),
		ActiveBookmarkID:      "",
	}
}

// cloneStateLocked returns a thread-safe snapshot of s.state with deep-copied maps and slices
// so concurrent JSON marshaling (HTTP responses / SSE broadcasts) never races with mutations.
func (s *Store) cloneStateLocked() UserState {
	cp := s.state
	if s.state.UnlockedKeys != nil {
		cp.UnlockedKeys = append([]string(nil), s.state.UnlockedKeys...)
	}
	if s.state.KeyMetrics != nil {
		cp.KeyMetrics = make(map[string]*KeyMetric, len(s.state.KeyMetrics))
		for k, v := range s.state.KeyMetrics {
			if v != nil {
				km := *v
				cp.KeyMetrics[k] = &km
			}
		}
	}
	if s.state.RecentLessons != nil {
		cp.RecentLessons = append([]LessonResult(nil), s.state.RecentLessons...)
	}
	if s.state.Gamelogy.Badges != nil {
		cp.Gamelogy.Badges = append([]Badge(nil), s.state.Gamelogy.Badges...)
	}
	if s.state.Folders != nil {
		cp.Folders = append([]string(nil), s.state.Folders...)
	}
	if s.state.Bookmarks != nil {
		cp.Bookmarks = append([]Bookmark(nil), s.state.Bookmarks...)
	}
	return cp
}

// GetState returns a snapshot of the current user state.
func (s *Store) GetState() UserState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cloneStateLocked()
}

// RecordKeystroke updates real-time streak and key hits/misses.
func (s *Store) RecordKeystroke(key string, hit bool) UserState {
	s.mu.Lock()
	defer s.mu.Unlock()

	upperKey := strings.ToUpper(key)
	km, exists := s.state.KeyMetrics[upperKey]
	if !exists {
		km = &KeyMetric{Key: upperKey}
		s.state.KeyMetrics[upperKey] = km
	}

	if hit {
		km.Hits++
		s.state.AccuracyStreak++
		if s.state.AccuracyStreak > s.state.BestStreak {
			s.state.BestStreak = s.state.AccuracyStreak
		}
	} else {
		km.Misses++
		s.state.AccuracyStreak = 0
	}

	s.state.Gamelogy.ComboMultiplier = comboForStreak(s.state.AccuracyStreak)
	return s.cloneStateLocked()
}

// CompleteLesson processes a finished practice session.
func (s *Store) CompleteLesson(res LessonResult) (UserState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	res.Timestamp = time.Now().Unix()
	s.state.RecentLessons = append(s.state.RecentLessons, res)
	if len(s.state.RecentLessons) > 50 {
		s.state.RecentLessons = s.state.RecentLessons[len(s.state.RecentLessons)-50:]
	}

	s.state.TotalLessonsCompleted++
	s.state.LastSpeed = res.SpeedWPM
	s.state.LastAccuracy = res.Accuracy
	s.state.LastScore = res.Score
	s.state.DailyPracticedSeconds += int(res.DurationSecs)

	if s.state.DailyGoalMinutes > 0 {
		totalGoalSecs := s.state.DailyGoalMinutes * 60
		s.state.DailyGoalProgress = float64(s.state.DailyPracticedSeconds) / float64(totalGoalSecs) * 100
		if s.state.DailyGoalProgress > 100 {
			s.state.DailyGoalProgress = 100
		}
	}

	// Update running averages
	count := float64(len(s.state.RecentLessons))
	var sumSpeed, sumAcc float64
	var sumScore int
	for _, l := range s.state.RecentLessons {
		sumSpeed += l.SpeedWPM
		sumAcc += l.Accuracy
		sumScore += l.Score
	}
	s.state.AvgSpeed = sumSpeed / count
	s.state.AvgAccuracy = sumAcc / count
	s.state.AvgScore = int(float64(sumScore) / count)

	s.recalculateDeltasLocked()

	// Check calibration of current key
	currentKM := s.state.KeyMetrics[s.state.CurrentKey]
	unlockedNewKey := false
	if currentKM != nil {
		totalSamples := currentKM.Hits + currentKM.Misses
		accuracy := 0.0
		if totalSamples > 0 {
			accuracy = float64(currentKM.Hits) / float64(totalSamples) * 100
		}

		if totalSamples >= 25 && accuracy >= 90.0 && s.state.AvgSpeed >= 25.0 {
			currentKM.Calibrated = true
			s.state.CurrentKeyCalibrated = true
			s.state.CalibrationMessage = fmt.Sprintf("Calibrated: %.1fwpm, %.0f%% accuracy.", s.state.AvgSpeed, accuracy)

			// Check if we can unlock the next key in KeyUnlockOrder
			unlockedNewKey = s.tryUnlockNextKeyLocked()
		} else {
			s.state.CurrentKeyCalibrated = false
			s.state.CalibrationMessage = fmt.Sprintf("In training (%d/25 samples).", totalSamples)
		}
	}

	_ = s.saveLocked()
	return s.cloneStateLocked(), unlockedNewKey
}

func (s *Store) tryUnlockNextKeyLocked() bool {
	currentIdx := -1
	for i, k := range generator.KeyUnlockOrder {
		if k == s.state.CurrentKey {
			currentIdx = i
			break
		}
	}

	if currentIdx >= 0 && currentIdx+1 < len(generator.KeyUnlockOrder) {
		nextKey := generator.KeyUnlockOrder[currentIdx+1]
		// Check if already in UnlockedKeys
		alreadyUnlocked := false
		for _, u := range s.state.UnlockedKeys {
			if u == nextKey {
				alreadyUnlocked = true
				break
			}
		}
		if !alreadyUnlocked {
			s.state.UnlockedKeys = append(s.state.UnlockedKeys, nextKey)
			s.state.CurrentKey = nextKey
			s.state.CurrentKeyCalibrated = false
			s.state.CalibrationMessage = "Not calibrated, need more samples."
			return true
		}
	}
	return false
}

// ResetCurrentLesson resets the active lesson progress.
func (s *Store) ResetCurrentLesson() UserState {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.AccuracyStreak = 0
	s.state.Gamelogy.ComboMultiplier = 1
	return s.cloneStateLocked()
}

// ResetAll resets the full user state to default baseline (for E2E tests).
func (s *Store) ResetAll() UserState {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = defaultState()
	_ = os.RemoveAll(filepath.Join(s.dataDir, "library"))
	_ = s.saveLocked()
	return s.cloneStateLocked()
}

func (s *Store) recalculateDeltasLocked() {
	s.state.SpeedDelta = s.state.LastSpeed - s.state.AvgSpeed
	s.state.AccuracyDelta = s.state.LastAccuracy - s.state.AvgAccuracy
	s.state.ScoreDelta = s.state.LastScore - s.state.AvgScore
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &s.state); err != nil {
		return err
	}
	if len(s.state.Folders) == 0 {
		s.state.Folders = []string{DefaultFolder}
	}
	if s.state.Bookmarks == nil {
		s.state.Bookmarks = make([]Bookmark, 0)
	}
	for i := range s.state.Bookmarks {
		bm := &s.state.Bookmarks[i]
		if bm.Folder == "" {
			bm.Folder = DefaultFolder
		}
		if bm.SourceType == "" {
			bm.SourceType = scraper.DetectSourceType(bm.URL)
		}
		if bm.UselessTag == "" {
			bm.UselessTag = pickUselessTag(bm.URL, 0)
		}
		bm.Tags = composeBookmarkTags(bm.SourceType, bm.UselessTag, bm.Tags)
		recomputeBookmarkProgress(bm)
		_ = s.syncBookmarkOutputFileLocked(bm)
	}
	if s.state.Gamelogy.Level == 0 {
		s.state.Gamelogy = defaultGamelogyProfile()
	} else {
		recalcGamelogyLocked(&s.state.Gamelogy, s.state.AccuracyStreak)
	}
	return nil
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(s.filePath, data, 0644)
}
