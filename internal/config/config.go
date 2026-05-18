package config

import (
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL    string
	HTTPAddr       string
	OpenAIAPIKey   string
	EmbeddingModel string
	ChatModel      string
	ChunkWords     int
	ChunkOverlap   int
	TopK           int
}

func FromEnv() Config {
	return Config{
		DatabaseURL:    env("DATABASE_URL", "postgres://rag:rag@localhost:5432/rag?sslmode=disable"),
		HTTPAddr:       env("HTTP_ADDR", ":8080"),
		OpenAIAPIKey:   os.Getenv("OPENAI_API_KEY"),
		EmbeddingModel: env("OPENAI_EMBEDDING_MODEL", "text-embedding-3-small"),
		ChatModel:      env("OPENAI_CHAT_MODEL", "gpt-4.1-mini"),
		ChunkWords:     envInt("RAG_CHUNK_WORDS", 180),
		ChunkOverlap:   envInt("RAG_CHUNK_OVERLAP", 30),
		TopK:           envInt("RAG_TOP_K", 4),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
