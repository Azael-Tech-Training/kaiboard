package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"kaiboard/internal/api"
	"kaiboard/internal/llm"
	"kaiboard/internal/store"
)

func isAbs(p string) bool { return filepath.IsAbs(p) }

func main() {
	_ = godotenv.Load()
	_ = godotenv.Load("backend/.env")

	// Postgres (Railway managed, auto-deploy per ticket 09)
	ctx := context.Background()
	pool, err := store.NewPool(ctx)
	if err != nil {
		log.Printf("pg pool: %v (running without DB for tracer)", err)
	} else {
		if err := store.Migrate(ctx, pool); err != nil {
			log.Printf("migrate: %v", err)
		} else {
			log.Println("migrated")
		}
		defer pool.Close()
	}

	contentDir := os.Getenv("CONTENT_DIR")
	if contentDir == "" {
		// resolve repo-root content whether running from backend/ (go run) or root (docker /data/content)
		for _, cand := range []string{"content", "../content", "./content", "backend/content"} {
			if st, err := os.Stat(cand); err == nil && st.IsDir() {
				contentDir = cand
				break
			}
		}
		if contentDir == "" {
			contentDir = "content"
		}
	}
	// normalize to absolute for logging
	if !isAbs(contentDir) {
		if wd, err := os.Getwd(); err == nil {
			contentDir = wd + "/" + contentDir
		}
	}
	fs := store.NewFileStore(contentDir)
	llmClient := llm.New()

	r := gin.Default()
	// CORS for Vite dev
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	h := api.New(pool, fs, llmClient)
	h.Register(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("kaiboard listening on :%s (content=%s)", port, contentDir)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
