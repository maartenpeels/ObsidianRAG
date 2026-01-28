package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/maartenpeels/obsidian-rag-backend/internal/rag"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

type chatRequest struct {
	Message      string     `json:"message"`
	SystemPrompt string     `json:"system_prompt,omitempty"`
	Model        string     `json:"model,omitempty"`
	History      []chatTurn `json:"history,omitempty"`
}

type chatTurn struct {
	Role    string `json:"role"`    // "system" | "user" | "assistant"
	Content string `json:"content"` // plain text for now
}

// newChatHandler returns an HTTP handler that streams responses from LM Studio,
// augmented with context retrieved from the Obsidian vault via the RAG store.
func newChatHandler(generationModel, defaultSystemPrompt string, apiBaseURL string, store *rag.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(req.Message) == "" {
			http.Error(w, "message is required", http.StatusBadRequest)
			return
		}

		modelName := generationModel
		if strings.TrimSpace(req.Model) != "" {
			modelName = req.Model
		}

		systemPrompt := defaultSystemPrompt
		if strings.TrimSpace(req.SystemPrompt) != "" {
			systemPrompt = req.SystemPrompt
		}

		// Retrieve relevant notes from the RAG store and append them as
		// [CONTEXT] blocks that match the expected input structure from the
		// system prompt.
		const topK = 15
		var contextPrefix string
		if store != nil {
			similar, err := store.QuerySimilar(ctx, req.Message, topK)
			if err != nil {
				log.Printf("RAG query failed: %v", err)
			} else if len(similar) > 0 {
				var b strings.Builder
				for _, doc := range similar {
					filename := doc.Metadata["path"]
					if filename == "" {
						filename = doc.ID
					}
					b.WriteString("[CONTEXT]\n")
					b.WriteString(fmt.Sprintf("Note: \"%s\"\n", filename))
					b.WriteString("Content: ")
					b.WriteString(doc.Content)
					b.WriteString("\n[END CONTEXT]\n\n")
				}
				contextPrefix = b.String()
			}
		}

		opts := []openai.Option{
			openai.WithModel(modelName),
			openai.WithBaseURL(apiBaseURL),
			openai.WithToken("bullshit-key"),
		}

		llm, err := openai.New(opts...)
		if err != nil {
			log.Printf("failed to create LLM client: %v", err)
			http.Error(w, "failed to initialize LLM client", http.StatusInternalServerError)
			return
		}

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming not supported", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")

		// Build history from frontend (multi-turn) + current message.
		var history []llms.MessageContent

		// System prompt goes at the top (explicit or default).
		if systemPrompt != "" {
			combined := systemPrompt
			if contextPrefix != "" {
				combined = combined + "\n\n" + contextPrefix
			}
			history = append(history, llms.TextParts(llms.ChatMessageTypeSystem, combined))
		}

		// Replay previous turns, if any.
		for _, turn := range req.History {
			role := strings.ToLower(strings.TrimSpace(turn.Role))
			content := strings.TrimSpace(turn.Content)
			if content == "" {
				continue
			}

			switch role {
			case "system":
				history = append(history, llms.TextParts(llms.ChatMessageTypeSystem, content))
			case "assistant":
				history = append(history, llms.TextParts(llms.ChatMessageTypeAI, content))
			default: // treat anything else as user
				history = append(history, llms.TextParts(llms.ChatMessageTypeHuman, content))
			}
		}

		// Append the new user message.
		history = append(history, llms.TextParts(llms.ChatMessageTypeHuman, req.Message))

		_, err = llm.GenerateContent(ctx, history,
			llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
				if _, wErr := w.Write(chunk); wErr != nil {
					return wErr
				}
				flusher.Flush()
				return nil
			}),
		)
		if err != nil {
			log.Printf("LLM generation failed: %v", err)
			_, _ = w.Write([]byte("\n[error: LLM generation failed]\n"))
			flusher.Flush()
			return
		}
	}
}

func serveHTTP(ctx context.Context, addr string, generationModel, defaultSystemPrompt, apiBaseURL string, store *rag.Store) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(&w)
		if r.Method == http.MethodOptions {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/chat", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(&w)
		if r.Method == http.MethodOptions {
			return
		}
		newChatHandler(generationModel, defaultSystemPrompt, apiBaseURL, store)(w, r)
	})

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP server shutdown error: %v", err)
		}
	}()

	log.Printf("Starting HTTP server on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}
	return nil
}

func enableCORS(w *http.ResponseWriter) {
	headers := (*w).Header()
	headers.Set("Access-Control-Allow-Origin", "*")
	headers.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	headers.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	headers.Set("Access-Control-Max-Age", "86400")
}
