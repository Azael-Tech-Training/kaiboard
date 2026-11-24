package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"kaiboard/internal/generator"
	"kaiboard/internal/hub"
	"kaiboard/internal/store"
)

func TestServer_APIEndpoints(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "kaiboard-server-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	s, _ := store.NewStore(tempDir)
	h := hub.New()
	gen := generator.New()
	mux := buildMux(s, h, gen)

	// 1. GET /api/state
	reqState := httptest.NewRequest("GET", "/api/state", nil)
	wState := httptest.NewRecorder()
	mux.ServeHTTP(wState, reqState)

	if wState.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", wState.Code)
	}

	var stateResp store.UserState
	if err := json.NewDecoder(wState.Body).Decode(&stateResp); err != nil {
		t.Fatalf("failed to decode state response: %v", err)
	}
	if stateResp.CurrentKey != "E" {
		t.Errorf("expected currentKey 'E', got %q", stateResp.CurrentKey)
	}

	// 2. GET /api/lesson
	reqLesson := httptest.NewRequest("GET", "/api/lesson", nil)
	wLesson := httptest.NewRecorder()
	mux.ServeHTTP(wLesson, reqLesson)

	if wLesson.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", wLesson.Code)
	}
	var lessonResp struct {
		Text      string `json:"text"`
		TargetKey string `json:"targetKey"`
	}
	if err := json.NewDecoder(wLesson.Body).Decode(&lessonResp); err != nil {
		t.Fatalf("failed to decode lesson response: %v", err)
	}
	if lessonResp.Text == "" {
		t.Errorf("expected non-empty lesson text")
	}

	// 3. POST /api/keystroke
	body := strings.NewReader(`{"key":"e","hit":true}`)
	reqKey := httptest.NewRequest("POST", "/api/keystroke", body)
	wKey := httptest.NewRecorder()
	mux.ServeHTTP(wKey, reqKey)
	if wKey.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", wKey.Code)
	}
}
