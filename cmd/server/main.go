package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"kaiboard/internal/generator"
	"kaiboard/internal/hub"
	"kaiboard/internal/store"
)

func main() {
	port := flag.Int("port", 8080, "HTTP server port")
	dataDir := flag.String("dir", "./data", "Directory for user data and state persistence")
	flag.Parse()

	// 1. Initialize Core Services
	dataStore, err := store.NewStore(*dataDir)
	if err != nil {
		log.Fatalf("Failed to initialize user data store: %v", err)
	}

	eventHub := hub.New()
	textGen := generator.New()

	// 2. Build HTTP ServeMux
	mux := buildMux(dataStore, eventHub, textGen)

	addr := fmt.Sprintf(":%d", *port)
	printStartupBanner(*port, *dataDir)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func buildMux(s *store.Store, h *hub.Hub, gen *generator.Generator) *http.ServeMux {
	mux := http.NewServeMux()

	// 1. Static Web UI files
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		path := r.URL.Path
		if path == "/" || path == "/index.html" {
			http.ServeFile(w, r, "web/index.html")
			return
		}
		cleanPath := filepath.Clean("web" + path)
		if _, err := os.Stat(cleanPath); err == nil {
			http.ServeFile(w, r, cleanPath)
			return
		}
		http.ServeFile(w, r, "web/index.html")
	})

	// 2. Real-Time SSE Hub for Browser UI
	mux.Handle("GET /events", h)

	// Health check endpoint
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Test isolation reset endpoint (for E2E tests)
	mux.HandleFunc("POST /api/test/reset", func(w http.ResponseWriter, r *http.Request) {
		resetState := s.ResetAll()
		h.Broadcast("lesson:reset", resetState)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "reset",
			"state":  resetState,
		})
	})

	// 3. REST API Endpoints
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s.GetState())
	})

	mux.HandleFunc("GET /api/lesson", func(w http.ResponseWriter, r *http.Request) {
		st := s.GetState()
		text := gen.GenerateLesson(st.UnlockedKeys, st.CurrentKey, 28)
		resp := map[string]any{
			"text":         text,
			"targetKey":    st.CurrentKey,
			"unlockedKeys": st.UnlockedKeys,
			"allKeys":      generator.KeyUnlockOrder,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})

	mux.HandleFunc("POST /api/keystroke", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Key string `json:"key"`
			Hit bool   `json:"hit"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		updatedState := s.RecordKeystroke(req.Key, req.Hit)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"accuracyStreak": updatedState.AccuracyStreak,
			"bestStreak":     updatedState.BestStreak,
		})
	})

	mux.HandleFunc("POST /api/lesson/complete", func(w http.ResponseWriter, r *http.Request) {
		var req store.LessonResult
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		st := s.GetState()
		req.TargetKey = st.CurrentKey

		updatedState, unlockedNew := s.CompleteLesson(req)

		// Broadcast update over SSE
		h.Broadcast("lesson:completed", map[string]any{
			"result":         req,
			"state":          updatedState,
			"unlockedNewKey": unlockedNew,
		})

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"state":          updatedState,
			"unlockedNewKey": unlockedNew,
		})
	})

	mux.HandleFunc("POST /api/lesson/reset", func(w http.ResponseWriter, r *http.Request) {
		updatedState := s.ResetCurrentLesson()
		h.Broadcast("lesson:reset", updatedState)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(updatedState)
	})

	return mux
}

func printStartupBanner(port int, dataDir string) {
	banner := `
╔═══════════════════════════════════════════════════════════════╗
║   KAIBOARD — Keybr-Reverse-Engineered Touch Typing Engine    ║
║   Real-time Touch Typing Platform · Go + SSE Web Canvas      ║
╚═══════════════════════════════════════════════════════════════╝`
	fmt.Println(banner)
	fmt.Printf(" ▸ Web UI:      http://localhost:%d\n", port)
	fmt.Printf(" ▸ SSE Events:  http://localhost:%d/events\n", port)
	fmt.Printf(" ▸ Data Dir:    %s\n", dataDir)
	fmt.Println("─────────────────────────────────────────────────────────────")
}
