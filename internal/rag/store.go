package rag

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

type EmbeddedChunk struct {
	Index     int
	Content   string
	Embedding []float32
}

type RetrievedChunk struct {
	ID           string  `json:"id"`
	DocumentID   string  `json:"document_id"`
	DocumentName string  `json:"document_name"`
	ChunkIndex   int     `json:"chunk_index"`
	Content      string  `json:"content"`
	Distance     float64 `json:"distance"`
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS documents (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS document_chunks (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  document_id UUID NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
  chunk_index INT NOT NULL,
  content TEXT NOT NULL,
  embedding vector(1536) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE(document_id, chunk_index)
);

CREATE INDEX IF NOT EXISTS document_chunks_document_id_idx
  ON document_chunks(document_id);

CREATE INDEX IF NOT EXISTS document_chunks_embedding_hnsw_idx
  ON document_chunks USING hnsw (embedding vector_cosine_ops);
`)
	return err
}

func (s *Store) CreateDocument(ctx context.Context, name string, chunks []EmbeddedChunk) (string, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var documentID string
	if err := tx.QueryRow(ctx, `INSERT INTO documents(name) VALUES($1) RETURNING id`, name).Scan(&documentID); err != nil {
		return "", err
	}

	for _, chunk := range chunks {
		_, err := tx.Exec(
			ctx,
			`INSERT INTO document_chunks(document_id, chunk_index, content, embedding)
			 VALUES($1, $2, $3, $4::vector)`,
			documentID,
			chunk.Index,
			chunk.Content,
			VectorLiteral(chunk.Embedding),
		)
		if err != nil {
			return "", err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return documentID, nil
}

func (s *Store) Search(ctx context.Context, embedding []float32, limit int) ([]RetrievedChunk, error) {
	if limit <= 0 {
		limit = 4
	}

	rows, err := s.pool.Query(ctx, `
SELECT
  dc.id,
  dc.document_id,
  d.name,
  dc.chunk_index,
  dc.content,
  dc.embedding <=> $1::vector AS distance
FROM document_chunks dc
JOIN documents d ON d.id = dc.document_id
ORDER BY dc.embedding <=> $1::vector
LIMIT $2
`, VectorLiteral(embedding), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chunks []RetrievedChunk
	for rows.Next() {
		var chunk RetrievedChunk
		if err := rows.Scan(
			&chunk.ID,
			&chunk.DocumentID,
			&chunk.DocumentName,
			&chunk.ChunkIndex,
			&chunk.Content,
			&chunk.Distance,
		); err != nil {
			return nil, err
		}
		chunks = append(chunks, chunk)
	}
	return chunks, rows.Err()
}

func FormatContext(chunks []RetrievedChunk) string {
	var builder strings.Builder
	for index, chunk := range chunks {
		builder.WriteString(fmt.Sprintf(
			"Source %d: %s chunk %d, distance %.4f\n%s\n\n",
			index+1,
			chunk.DocumentName,
			chunk.ChunkIndex,
			chunk.Distance,
			chunk.Content,
		))
	}
	return strings.TrimSpace(builder.String())
}

func VectorLiteral(values []float32) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.FormatFloat(float64(value), 'f', -1, 32)
	}
	return "[" + strings.Join(parts, ",") + "]"
}
