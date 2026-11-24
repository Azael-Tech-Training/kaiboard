package generator

import (
	"strings"
	"testing"
)

func TestGenerator_GenerateLesson(t *testing.T) {
	gen := New()
	unlocked := []string{"E", "N", "I", "A", "R", "L"}
	target := "E"

	lesson := gen.GenerateLesson(unlocked, target, 25)
	if lesson == "" {
		t.Fatalf("expected non-empty lesson text")
	}

	words := strings.Fields(lesson)
	if len(words) != 25 {
		t.Errorf("expected 25 words, got %d", len(words))
	}

	allowed := make(map[rune]bool)
	for _, u := range unlocked {
		allowed[rune(strings.ToLower(u)[0])] = true
	}

	// Verify words contain only allowed characters
	for _, w := range words {
		for _, ch := range w {
			if !allowed[ch] {
				t.Errorf("word %q contains unauthorized char %q (unlocked: %v)", w, ch, unlocked)
			}
		}
	}
}
