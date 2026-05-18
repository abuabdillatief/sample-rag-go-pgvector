package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.openai.com/v1"

type Client struct {
	apiKey         string
	baseURL        string
	embeddingModel string
	chatModel      string
	httpClient     *http.Client
}

func NewClient(apiKey, embeddingModel, chatModel string) *Client {
	return &Client{
		apiKey:         apiKey,
		baseURL:        defaultBaseURL,
		embeddingModel: embeddingModel,
		chatModel:      chatModel,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (c *Client) Embed(ctx context.Context, text string) ([]float32, error) {
	payload := map[string]any{
		"model": c.embeddingModel,
		"input": text,
	}

	var result embeddingsResponse
	if err := c.post(ctx, "/embeddings", payload, &result); err != nil {
		return nil, err
	}
	if len(result.Data) == 0 {
		return nil, errors.New("embedding response contains no vectors")
	}

	vector := make([]float32, len(result.Data[0].Embedding))
	for i, value := range result.Data[0].Embedding {
		vector[i] = float32(value)
	}
	return vector, nil
}

func (c *Client) Answer(ctx context.Context, question, contextText string) (string, error) {
	input := []map[string]string{
		{
			"role":    "system",
			"content": "You answer questions using only the provided context. If the context is not enough, say that the context does not contain the answer.",
		},
		{
			"role":    "user",
			"content": fmt.Sprintf("Question:\n%s\n\nContext:\n%s", question, contextText),
		},
	}
	payload := map[string]any{
		"model": c.chatModel,
		"input": input,
	}

	var result responsesResponse
	if err := c.post(ctx, "/responses", payload, &result); err != nil {
		return "", err
	}

	answer := strings.TrimSpace(result.Text())
	if answer == "" {
		return "", errors.New("response contains no text output")
	}
	return answer, nil
}

func (c *Client) post(ctx context.Context, path string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("openai request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

type embeddingsResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
}

type responsesResponse struct {
	Output []struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"output"`
}

func (r responsesResponse) Text() string {
	var parts []string
	for _, output := range r.Output {
		for _, content := range output.Content {
			if content.Type == "output_text" && content.Text != "" {
				parts = append(parts, content.Text)
			}
		}
	}
	return strings.Join(parts, "\n")
}
