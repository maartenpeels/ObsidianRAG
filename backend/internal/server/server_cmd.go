package server

import (
	"context"
	"fmt"

	"github.com/maartenpeels/obsidian-rag-backend/internal/cli"
	"github.com/spf13/cobra"
)

var (
	serverAddr         string
	serverModel        string
	serverSystemPrompt string
	serverAPIBaseURL   string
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
	serverCmd.Flags().StringVar(&serverModel, "model", "lmstudio", "Model name served by LM Studio")
	serverCmd.Flags().StringVar(&serverSystemPrompt, "system-prompt", "You are a helpful assistant for Obsidian notes.", "System prompt to guide the assistant behavior")
	serverCmd.Flags().StringVar(&serverAPIBaseURL, "api-base-url", "http://localhost:1234/v1", "LM Studio OpenAI-compatible base URL")

	cli.RootCmd.AddCommand(serverCmd)
}

func runServer(ctx context.Context) error {
	if serverAPIBaseURL == "" {
		serverAPIBaseURL = "http://localhost:1234/v1"
	}

	fmt.Printf("Serving backend on %s (model=%s, baseURL=%s)\n", serverAddr, serverModel, serverAPIBaseURL)
	return serveHTTP(ctx, serverAddr, serverModel, serverSystemPrompt, serverAPIBaseURL)
}
