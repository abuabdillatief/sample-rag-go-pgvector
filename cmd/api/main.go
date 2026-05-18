package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/abuabdillatief/sample-rag-go-pgvector/internal/config"
	"github.com/abuabdillatief/sample-rag-go-pgvector/internal/httpapi"
	"github.com/abuabdillatief/sample-rag-go-pgvector/internal/openai"
	"github.com/abuabdillatief/sample-rag-go-pgvector/internal/rag"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg := config.FromEnv()
	if cfg.OpenAIAPIKey == "" {
		log.Fatal("OPENAI_API_KEY is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	store := rag.NewStore(pool)
	if err := store.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure schema: %v", err)
	}

	openAIClient := openai.NewClient(cfg.OpenAIAPIKey, cfg.EmbeddingModel, cfg.ChatModel)
	handler := httpapi.NewHandler(store, openAIClient, cfg.ChunkWords, cfg.ChunkOverlap, cfg.TopK)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("sample RAG API listening on %s", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
