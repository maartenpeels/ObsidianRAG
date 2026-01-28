package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	chromem "github.com/philippgille/chromem-go"
)

// embeddingRequest models the OpenAI-compatible embeddings request body.
type embeddingRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

// embeddingResponse models the subset of the OpenAI-compatible embeddings
// response we care about.
type embeddingResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

// NewLMStudioEmbeddingFunc returns a chromem-go EmbeddingFunc that calls an
// OpenAI-compatible embeddings endpoint (e.g. LM Studio) using the provided
// base URL and model name.
//
// It expects the server to implement the standard OpenAI embeddings API:
//
//	POST {baseURL}/embeddings
//	{ "model": "<modelName>", "input": ["text"] }
func NewLMStudioEmbeddingFunc(baseURL, modelName string) chromem.EmbeddingFunc {
	httpClient := &http.Client{
		Timeout: 60 * time.Second,
	}

	return func(ctx context.Context, text string) ([]float32, error) {
		reqBody := embeddingRequest{
			Model: modelName,
			Input: []string{text},
		}

		var buf bytes.Buffer
		if err := json.NewEncoder(&buf).Encode(&reqBody); err != nil {
			return nil, fmt.Errorf("encode embeddings request: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/embeddings", &buf)
		if err != nil {
			return nil, fmt.Errorf("create embeddings request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("call embeddings endpoint: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("embeddings endpoint returned status %d", resp.StatusCode)
		}

		var parsed embeddingResponse
		if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
			return nil, fmt.Errorf("decode embeddings response: %w", err)
		}

		if len(parsed.Data) == 0 {
			return nil, fmt.Errorf("embeddings response contained no data")
		}

		return parsed.Data[0].Embedding, nil
	}
}
