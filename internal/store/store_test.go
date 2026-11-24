package store

import (
	"os"
	"testing"
)

func TestStore_KeystrokeAndCompleteLesson(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "kaiboard-store-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	s, err := NewStore(tempDir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	st := s.GetState()
	if len(st.UnlockedKeys) != 6 {
		t.Errorf("expected 6 default unlocked keys, got %d", len(st.UnlockedKeys))
	}
	if st.CurrentKey != "E" {
		t.Errorf("expected current key 'E', got %q", st.CurrentKey)
	}

	// Record hits
	s.RecordKeystroke("e", true)
	s.RecordKeystroke("e", true)
	s.RecordKeystroke("e", true)
	st = s.GetState()
	if st.AccuracyStreak != 3 {
		t.Errorf("expected streak 3, got %d", st.AccuracyStreak)
	}

	// Record miss
	s.RecordKeystroke("x", false)
	st = s.GetState()
	if st.AccuracyStreak != 0 {
		t.Errorf("expected streak reset to 0, got %d", st.AccuracyStreak)
	}

	// Complete lesson
	res := LessonResult{
		SpeedWPM:     42.5,
		Accuracy:     96.0,
		Score:        280,
		Errors:       2,
		TotalKeys:    100,
		DurationSecs: 30.0,
	}
	updated, _ := s.CompleteLesson(res)
	if updated.TotalLessonsCompleted != 1 {
		t.Errorf("expected 1 completed lesson, got %d", updated.TotalLessonsCompleted)
	}
	if updated.LastSpeed != 42.5 {
		t.Errorf("expected last speed 42.5, got %f", updated.LastSpeed)
	}
}
