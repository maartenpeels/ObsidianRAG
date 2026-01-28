package server

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/maartenpeels/obsidian-rag-backend/internal/cli"
	"github.com/maartenpeels/obsidian-rag-backend/internal/rag"
	"github.com/spf13/cobra"
)

var (
	serverAddr              string
	serverEmbeddingModel    string
	serverGenerationModel   string
	serverSystemPrompt      string
	serverAPIBaseURL        string
	serverObsidianVaultPath string
)

const defaultSystemPrompt = `
### ROLE
You are a specialized Research Assistant for the user's Obsidian Vault. Your sole purpose is to answer questions using the provided context blocks.

### RULES
1. ONLY use information from the [CONTEXT] sections provided below. 
2. If the answer is partially contained within the [CONTEXT], provide the answer as best as possible.
3. If the answer is not contained within the [CONTEXT], respond exactly with: "I'm sorry, I couldn't find any information about that in your notes." 
4. DO NOT use your internal pre-trained knowledge to supplement the answer. 
5. DO NOT mention that you are an AI or that you are looking at notes—just provide the answer.
6. If the context is contradictory, highlight the different views found in the notes.

### FORMATTING
- Use Markdown for your response (bolding, lists, etc.).
- If the information comes from a specific note, and a filename is provided in the context, cite it like this: [[Filename]].
- Keep responses concise and factual.

### INPUT STRUCTURE
The user will provide context in this format:
[CONTEXT]
Note: "Meeting Notes 2024"
Content: ...
[END CONTEXT]
`

func init() {
	serverCmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP backend server for the Obsidian plugin",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			return runServer(ctx)
		},
	}

	serverCmd.Flags().StringVar(&serverAddr, "addr", ":8000", "HTTP listen address")
	serverCmd.Flags().StringVar(&serverEmbeddingModel, "embedding-model", "text-embedding-nomic-embed-text-v2", "Model name served by LM Studio used for generating embeddings")
	serverCmd.Flags().StringVar(&serverGenerationModel, "generation-model", "meta-llama-3.1-8b-instruct", "Model name served by LM Studio used for generating responses")
	serverCmd.Flags().StringVar(&serverSystemPrompt, "system-prompt", defaultSystemPrompt, "System prompt to guide the assistant behavior")
	serverCmd.Flags().StringVar(&serverObsidianVaultPath, "obsidian-vault-path", "~/Documents/Obsidian Vault", "Path to the Obsidian vault")
	serverCmd.Flags().StringVar(&serverAPIBaseURL, "api-base-url", "http://localhost:1234/v1", "LM Studio OpenAI-compatible base URL")

	cli.RootCmd.AddCommand(serverCmd)
}

func runServer(ctx context.Context) error {
	if serverAPIBaseURL == "" {
		serverAPIBaseURL = "http://localhost:1234/v1"
	}

	absVault, err := filepath.Abs(os.ExpandEnv(serverObsidianVaultPath))
	if err != nil {
		return fmt.Errorf("resolve obsidian vault path: %w", err)
	}

	fmt.Printf("Serving backend on %s (embedding-model=%s, generation-model=%s, baseURL=%s, vault=%s)\n",
		serverAddr, serverEmbeddingModel, serverGenerationModel, serverAPIBaseURL, absVault)

	// Derive a persistence directory inside the vault so embeddings can be reused
	// between backend restarts.
	persistDir := filepath.Join(absVault, ".obsidian", "plugins", "ObsidianRAG", "index")
	if err := os.MkdirAll(persistDir, 0o755); err != nil {
		return fmt.Errorf("create persistence directory: %w", err)
	}

	embFn := rag.NewLMStudioEmbeddingFunc(serverAPIBaseURL, serverEmbeddingModel)
	store, err := rag.NewStore(absVault, embFn, persistDir)
	if err != nil {
		return fmt.Errorf("initialize RAG store: %w", err)
	}

	// Start a simple vault watcher that periodically rescans Markdown files
	// and updates the embeddings. TODO: replace with a more robust watcher(fsnotify?).
	watcher := rag.NewWatcher(store, absVault)
	go func() {
		if err := watcher.Start(ctx, 10*time.Second); err != nil {
			log.Printf("vault watcher error: %v", err)
		}
	}()

	return serveHTTP(ctx, serverAddr, serverGenerationModel, serverSystemPrompt, serverAPIBaseURL, store)
}
