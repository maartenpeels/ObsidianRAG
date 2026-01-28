package server

import (
	"context"
	"fmt"

	"github.com/maartenpeels/obsidian-rag-backend/internal/cli"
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
	serverCmd.Flags().StringVar(&serverEmbeddingModel, "embedding-model", "lmstudio", "Model name served by LM Studio used for generating embeddings")
	serverCmd.Flags().StringVar(&serverGenerationModel, "generation-model", "lmstudio", "Model name served by LM Studio used for generating responses")
	serverCmd.Flags().StringVar(&serverSystemPrompt, "system-prompt", "You are a helpful assistant for Obsidian notes.", "System prompt to guide the assistant behavior")
	serverCmd.Flags().StringVar(&serverObsidianVaultPath, "obsidian-vault-path", "~/Documents/Obsidian Vault", "Path to the Obsidian vault")
	serverCmd.Flags().StringVar(&serverAPIBaseURL, "api-base-url", "http://localhost:1234/v1", "LM Studio OpenAI-compatible base URL")

	cli.RootCmd.AddCommand(serverCmd)
}

func runServer(ctx context.Context) error {
	if serverAPIBaseURL == "" {
		serverAPIBaseURL = "http://localhost:1234/v1"
	}

	fmt.Printf("Serving backend on %s (embedding-model=%s, generation-model=%s, baseURL=%s)\n", serverAddr, serverEmbeddingModel, serverGenerationModel, serverAPIBaseURL)

	// TODO: Load / Update / Save embeddings. Watch the obsidian vault for changes.

	return serveHTTP(ctx, serverAddr, serverGenerationModel, serverSystemPrompt, serverAPIBaseURL)
}
