package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/abuabdillatief/sample-rag-go-pgvector/internal/openai"
	"github.com/abuabdillatief/sample-rag-go-pgvector/internal/rag"
)

type Handler struct {
	store        *rag.Store
	openAI       *openai.Client
	chunkWords   int
	chunkOverlap int
	topK         int
}

func NewHandler(store *rag.Store, openAI *openai.Client, chunkWords, chunkOverlap, topK int) *Handler {
	return &Handler{
		store:        store,
		openAI:       openAI,
		chunkWords:   chunkWords,
		chunkOverlap: chunkOverlap,
		topK:         topK,
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /documents", h.createDocument)
	mux.HandleFunc("POST /query", h.query)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createDocument(w http.ResponseWriter, r *http.Request) {
	var req createDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Name == "" {
		req.Name = "untitled"
	}
	if req.Text == "" {
		writeError(w, http.StatusBadRequest, "text is required")
		return
	}

	chunks := rag.ChunkText(req.Text, h.chunkWords, h.chunkOverlap)
	embeddedChunks := make([]rag.EmbeddedChunk, 0, len(chunks))
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()

	for index, chunk := range chunks {
		embedding, err := h.openAI.Embed(ctx, chunk)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		embeddedChunks = append(embeddedChunks, rag.EmbeddedChunk{
			Index:     index,
			Content:   chunk,
			Embedding: embedding,
		})
	}

	documentID, err := h.store.CreateDocument(ctx, req.Name, embeddedChunks)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, createDocumentResponse{
		DocumentID: documentID,
		Chunks:     len(embeddedChunks),
	})
}

func (h *Handler) query(w http.ResponseWriter, r *http.Request) {
	var req queryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Question == "" {
		writeError(w, http.StatusBadRequest, "question is required")
		return
	}
	if req.TopK <= 0 {
		req.TopK = h.topK
	}

	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()

	questionEmbedding, err := h.openAI.Embed(ctx, req.Question)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	chunks, err := h.store.Search(ctx, questionEmbedding, req.TopK)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if len(chunks) == 0 {
		writeError(w, http.StatusNotFound, "no document chunks found")
		return
	}

	contextText := rag.FormatContext(chunks)
	answer, err := h.openAI.Answer(ctx, req.Question, contextText)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, queryResponse{
		Answer:  answer,
		Sources: chunks,
	})
}

type createDocumentRequest struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

type createDocumentResponse struct {
	DocumentID string `json:"document_id"`
	Chunks     int    `json:"chunks"`
}

type queryRequest struct {
	Question string `json:"question"`
	TopK     int    `json:"top_k"`
}

type queryResponse struct {
	Answer  string               `json:"answer"`
	Sources []rag.RetrievedChunk `json:"sources"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
